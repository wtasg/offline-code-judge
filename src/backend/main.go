package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/cors"

	"offline-code-judge/api"
	"offline-code-judge/audit"
	"offline-code-judge/executor"
	"offline-code-judge/judge"
	"offline-code-judge/middleware"
	"offline-code-judge/queue"
	"offline-code-judge/repository"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "25101"
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://judge:judge@localhost:25102/code_judge?sslmode=disable"
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		log.Fatalf("Unable to parse database URL: %v", err)
	}
	poolConfig.MaxConns = 20
	poolConfig.MinConns = 2
	poolConfig.HealthCheckPeriod = 30 * time.Second
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	// Retry DB ping on startup (wait for DB to be ready)
	for attempt := 1; attempt <= 10; attempt++ {
		if err := pool.Ping(ctx); err != nil {
			log.Printf("DB ping attempt %d/10 failed: %v", attempt, err)
			time.Sleep(2 * time.Second)
			continue
		}
		break
	}
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Unable to ping database after retries: %v", err)
	}
	log.Println("Connected to database")

	auditLogger := audit.NewLogger(pool, 500)

	problemRepo := repository.NewProblemRepo(pool)
	submissionRepo := repository.NewSubmissionRepo(pool)
	pathRepo := repository.NewPathRepo(pool)
	analyticsRepo := repository.NewAnalyticsRepo(pool)
	auditRepo := repository.NewAuditRepo(pool)

	exec := executor.NewLocalExecutor()

	q := queue.New(10)
	j := judge.New(problemRepo, submissionRepo, exec)

	q.StartWorkers(ctx, 2, j.ProcessSubmission)

	mux := api.NewRouter(problemRepo, submissionRepo, pathRepo, analyticsRepo, auditRepo, q, pool)

	// Apply middleware chain: security headers → rate limiting → audit → CORS → mux
	rateLimiter := middleware.NewRateLimiter(50, 100) // 50 req/s, burst 100
	var handler http.Handler = mux
	handler = audit.AuditMiddleware(auditLogger)(handler)
	handler = middleware.RateLimit(rateLimiter)(handler)
	handler = middleware.SecurityHeaders(handler)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:25103"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: false,
	})
	handler = c.Handler(handler)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	auditLogger.Log(audit.Event{
		UserID: 1, Action: "app_start", EntityType: "system",
		Detail: map[string]any{"port": port},
	})

	go func() {
		log.Printf("Backend listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down...")

	auditLogger.Log(audit.Event{
		UserID: 1, Action: "app_shutdown", EntityType: "system",
	})

	cancel()
	q.Stop()
	auditLogger.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server stopped")
}
