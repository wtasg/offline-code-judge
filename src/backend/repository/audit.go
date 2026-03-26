package repository

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepo struct {
	pool *pgxpool.Pool
}

func NewAuditRepo(pool *pgxpool.Pool) *AuditRepo {
	return &AuditRepo{pool: pool}
}

type AuditLog struct {
	ID         int64           `json:"id"`
	Timestamp  time.Time       `json:"timestamp"`
	UserID     *int            `json:"user_id"`
	Action     string          `json:"action"`
	EntityType *string         `json:"entity_type"`
	EntityID   *int            `json:"entity_id"`
	Detail     json.RawMessage `json:"detail"`
	IPAddress  *string         `json:"ip_address"`
	UserAgent  *string         `json:"user_agent"`
	Method     *string         `json:"method"`
	Path       *string         `json:"path"`
	StatusCode *int            `json:"status_code"`
	DurationMs *int            `json:"duration_ms"`
}

type AuditFilter struct {
	Action     string
	EntityType string
	StartDate  string
	EndDate    string
	Limit      int
	Offset     int
}

func (r *AuditRepo) List(ctx context.Context, f AuditFilter) ([]AuditLog, int, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}

	where := "WHERE 1=1"
	args := []any{}
	argN := 1

	if f.Action != "" {
		where += " AND action = $" + itoa(argN)
		args = append(args, f.Action)
		argN++
	}
	if f.EntityType != "" {
		where += " AND entity_type = $" + itoa(argN)
		args = append(args, f.EntityType)
		argN++
	}
	if f.StartDate != "" {
		where += " AND timestamp >= $" + itoa(argN) + "::timestamptz"
		args = append(args, f.StartDate)
		argN++
	}
	if f.EndDate != "" {
		where += " AND timestamp <= $" + itoa(argN) + "::timestamptz"
		args = append(args, f.EndDate)
		argN++
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM audit_logs " + where
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := "SELECT id, timestamp, user_id, action, entity_type, entity_id, detail, ip_address, user_agent, method, path, status_code, duration_ms FROM audit_logs " +
		where + " ORDER BY timestamp DESC LIMIT $" + itoa(argN) + " OFFSET $" + itoa(argN+1)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var l AuditLog
		if err := rows.Scan(&l.ID, &l.Timestamp, &l.UserID, &l.Action, &l.EntityType,
			&l.EntityID, &l.Detail, &l.IPAddress, &l.UserAgent, &l.Method, &l.Path,
			&l.StatusCode, &l.DurationMs); err != nil {
			return nil, 0, err
		}
		logs = append(logs, l)
	}
	return logs, total, rows.Err()
}

type ActionStat struct {
	Action string `json:"action"`
	Count  int    `json:"count"`
}

func (r *AuditRepo) Stats(ctx context.Context) ([]ActionStat, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT action, COUNT(*) as count FROM audit_logs GROUP BY action ORDER BY count DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []ActionStat
	for rows.Next() {
		var s ActionStat
		if err := rows.Scan(&s.Action, &s.Count); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
