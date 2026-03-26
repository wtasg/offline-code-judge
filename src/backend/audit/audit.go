package audit

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	UserID     int
	Action     string
	EntityType string
	EntityID   int
	Detail     map[string]any
	IPAddress  string
	UserAgent  string
	Method     string
	Path       string
	StatusCode int
	DurationMs int
}

type Logger struct {
	pool   *pgxpool.Pool
	events chan Event
	done   chan struct{}
}

func NewLogger(pool *pgxpool.Pool, bufferSize int) *Logger {
	l := &Logger{
		pool:   pool,
		events: make(chan Event, bufferSize),
		done:   make(chan struct{}),
	}
	go l.processLoop()
	return l
}

func (l *Logger) Log(e Event) {
	select {
	case l.events <- e:
	default:
		log.Printf("Audit: buffer full, dropping event: %s %s", e.Action, e.Path)
	}
}

func (l *Logger) Stop() {
	close(l.events)
	<-l.done
}

func (l *Logger) processLoop() {
	defer close(l.done)
	batch := make([]Event, 0, 50)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case e, ok := <-l.events:
			if !ok {
				if len(batch) > 0 {
					l.flush(batch)
				}
				return
			}
			batch = append(batch, e)
			if len(batch) >= 50 {
				l.flush(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				l.flush(batch)
				batch = batch[:0]
			}
		}
	}
}

func (l *Logger) flush(batch []Event) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, e := range batch {
		detail, _ := json.Marshal(e.Detail)
		_, err := l.pool.Exec(ctx,
			`INSERT INTO audit_logs (user_id, action, entity_type, entity_id, detail, ip_address, user_agent, method, path, status_code, duration_ms)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
			e.UserID, e.Action, e.EntityType, nilIfZero(e.EntityID), detail,
			e.IPAddress, e.UserAgent, e.Method, e.Path, e.StatusCode, e.DurationMs)
		if err != nil {
			log.Printf("Audit: failed to insert: %v", err)
		}
	}
}

func nilIfZero(v int) *int {
	if v == 0 {
		return nil
	}
	return &v
}

func ActionFromRequest(method, path string) (action, entityType string) {
	switch {
	case method == "POST" && path == "/api/submissions":
		return "submit_code", "submission"
	case method == "GET" && strings.HasPrefix(path, "/api/submissions/"):
		return "view_submission", "submission"
	case method == "GET" && path == "/api/problems":
		return "view_problem_list", "problem"
	case method == "GET" && strings.HasPrefix(path, "/api/problems/") && strings.HasSuffix(path, "/submissions"):
		return "view_problem_submissions", "problem"
	case method == "GET" && strings.HasPrefix(path, "/api/problems/") && strings.HasSuffix(path, "/test-cases"):
		return "view_test_cases", "problem"
	case method == "POST" && strings.HasPrefix(path, "/api/problems/") && strings.HasSuffix(path, "/test-cases"):
		return "create_test_case", "problem"
	case method == "GET" && strings.HasPrefix(path, "/api/problems/"):
		return "view_problem", "problem"
	case method == "POST" && path == "/api/problems":
		return "create_problem", "problem"
	case method == "PUT" && strings.HasPrefix(path, "/api/problems/"):
		return "update_problem", "problem"
	case method == "DELETE" && strings.HasPrefix(path, "/api/problems/"):
		return "delete_problem", "problem"
	case method == "GET" && path == "/api/paths":
		return "view_paths", "path"
	case method == "GET" && strings.HasPrefix(path, "/api/paths/"):
		return "view_path", "path"
	case method == "POST" && path == "/api/paths":
		return "create_path", "path"
	case method == "GET" && path == "/api/progress":
		return "view_progress", "dashboard"
	case method == "GET" && strings.HasPrefix(path, "/api/analytics/"):
		return "view_analytics", "analytics"
	case method == "GET" && strings.HasPrefix(path, "/api/admin/audit-logs"):
		return "view_audit_logs", "audit"
	case method == "GET" && path == "/api/health":
		return "health_check", "system"
	default:
		return "api_request", ""
	}
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.statusCode = code
	sr.ResponseWriter.WriteHeader(code)
}

func AuditMiddleware(logger *Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, statusCode: 200}

			next.ServeHTTP(rec, r)

			action, entityType := ActionFromRequest(r.Method, r.URL.Path)
			if action == "health_check" {
				return
			}

			logger.Log(Event{
				UserID:     1,
				Action:     action,
				EntityType: entityType,
				Detail: map[string]any{
					"query": r.URL.RawQuery,
				},
				IPAddress:  r.RemoteAddr,
				UserAgent:  r.UserAgent(),
				Method:     r.Method,
				Path:       r.URL.Path,
				StatusCode: rec.statusCode,
				DurationMs: int(time.Since(start).Milliseconds()),
			})
		})
	}
}
