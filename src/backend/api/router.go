package api

import (
	"encoding/json"
	"net/http"

	"offline-code-judge/queue"
	"offline-code-judge/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(
	problemRepo *repository.ProblemRepo,
	submissionRepo *repository.SubmissionRepo,
	pathRepo *repository.PathRepo,
	analyticsRepo *repository.AnalyticsRepo,
	auditRepo *repository.AuditRepo,
	q *queue.Queue,
	pool *pgxpool.Pool,
) *http.ServeMux {
	mux := http.NewServeMux()

	ph := &problemHandler{repo: problemRepo}
	sh := &submissionHandler{repo: submissionRepo, queue: q}
	pth := &pathHandler{repo: pathRepo}
	prh := &progressHandler{repo: submissionRepo}
	ah := &analyticsHandler{repo: analyticsRepo}
	audh := &auditHandler{repo: auditRepo}

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		health := map[string]any{
			"status":      "ok",
			"queue_depth": q.Depth(),
		}
		if err := pool.Ping(r.Context()); err != nil {
			health["status"] = "degraded"
			health["db"] = "unreachable"
		} else {
			health["db"] = "ok"
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(health)
	})

	mux.HandleFunc("GET /api/problems", ph.list)
	mux.HandleFunc("POST /api/problems", ph.create)
	mux.HandleFunc("GET /api/problems/{id}", ph.getByID)
	mux.HandleFunc("PUT /api/problems/{id}", ph.update)
	mux.HandleFunc("DELETE /api/problems/{id}", ph.delete)
	mux.HandleFunc("GET /api/problems/{id}/test-cases", ph.getTestCases)
	mux.HandleFunc("POST /api/problems/{id}/test-cases", ph.createTestCase)
	mux.HandleFunc("GET /api/problems/{id}/templates", ph.getTemplates)
	mux.HandleFunc("PUT /api/problems/{id}/templates/{language}", ph.upsertTemplate)
	mux.HandleFunc("DELETE /api/problems/{id}/templates/{language}", ph.deleteTemplate)

	mux.HandleFunc("POST /api/submissions", sh.create)
	mux.HandleFunc("GET /api/submissions/{id}", sh.getByID)
	mux.HandleFunc("GET /api/problems/{id}/submissions", sh.listByProblem)

	mux.HandleFunc("GET /api/paths", pth.list)
	mux.HandleFunc("POST /api/paths", pth.create)
	mux.HandleFunc("GET /api/paths/{id}", pth.getByID)

	mux.HandleFunc("GET /api/progress", prh.getProgress)

	// Analytics
	mux.HandleFunc("GET /api/analytics/overview", ah.overview)
	mux.HandleFunc("GET /api/analytics/activity", ah.activity)
	mux.HandleFunc("GET /api/analytics/languages", ah.languages)
	mux.HandleFunc("GET /api/analytics/difficulty", ah.difficulty)
	mux.HandleFunc("GET /api/analytics/problems/{id}/stats", ah.problemStats)

	// Admin: audit logs
	mux.HandleFunc("GET /api/admin/audit-logs", audh.list)
	mux.HandleFunc("GET /api/admin/audit-logs/stats", audh.stats)

	return mux
}
