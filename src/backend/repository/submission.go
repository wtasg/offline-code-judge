package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"offline-code-judge/model"
)

type SubmissionRepo struct {
	pool *pgxpool.Pool
}

func NewSubmissionRepo(pool *pgxpool.Pool) *SubmissionRepo {
	return &SubmissionRepo{pool: pool}
}

func (r *SubmissionRepo) Create(ctx context.Context, s *model.Submission) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO submissions (user_id, problem_id, language, code, status)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`,
		s.UserID, s.ProblemID, s.Language, s.Code, s.Status).
		Scan(&s.ID, &s.CreatedAt)
}

func (r *SubmissionRepo) GetByID(ctx context.Context, id int) (*model.Submission, error) {
	var s model.Submission
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, problem_id, language, code, status, time_ms, memory_kb, created_at
		 FROM submissions WHERE id = $1`, id).
		Scan(&s.ID, &s.UserID, &s.ProblemID, &s.Language, &s.Code, &s.Status,
			&s.TimeMs, &s.MemoryKb, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SubmissionRepo) UpdateStatus(ctx context.Context, id int, status string, timeMs, memoryKb *int) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE submissions SET status=$1, time_ms=$2, memory_kb=$3 WHERE id=$4`,
		status, timeMs, memoryKb, id)
	return err
}

func (r *SubmissionRepo) ListByProblem(ctx context.Context, problemID int) ([]model.Submission, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, problem_id, language, code, status, time_ms, memory_kb, created_at
		 FROM submissions WHERE problem_id = $1 ORDER BY created_at DESC`, problemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []model.Submission
	for rows.Next() {
		var s model.Submission
		if err := rows.Scan(&s.ID, &s.UserID, &s.ProblemID, &s.Language, &s.Code, &s.Status,
			&s.TimeMs, &s.MemoryKb, &s.CreatedAt); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

func (r *SubmissionRepo) CreateResult(ctx context.Context, sr *model.SubmissionResult) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO submission_results (submission_id, test_case_id, status, time_ms, memory_kb, stdout, stderr)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		sr.SubmissionID, sr.TestCaseID, sr.Status, sr.TimeMs, sr.MemoryKb, sr.Stdout, sr.Stderr).
		Scan(&sr.ID)
}

func (r *SubmissionRepo) GetResults(ctx context.Context, submissionID int) ([]model.SubmissionResult, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT sr.id, sr.submission_id, sr.test_case_id, sr.status, sr.time_ms, sr.memory_kb, sr.stdout, sr.stderr, tc.is_hidden
		 FROM submission_results sr
		 JOIN test_cases tc ON tc.id = sr.test_case_id
		 WHERE sr.submission_id = $1 ORDER BY sr.id`, submissionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.SubmissionResult
	for rows.Next() {
		var r model.SubmissionResult
		if err := rows.Scan(&r.ID, &r.SubmissionID, &r.TestCaseID, &r.Status,
			&r.TimeMs, &r.MemoryKb, &r.Stdout, &r.Stderr, &r.IsHidden); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

func (r *SubmissionRepo) GetProgress(ctx context.Context, userID int) (map[string]any, error) {
	var solved, attempted int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(DISTINCT problem_id) FROM submissions WHERE user_id = $1 AND status = 'accepted'`, userID).
		Scan(&solved)
	if err != nil {
		return nil, err
	}
	err = r.pool.QueryRow(ctx,
		`SELECT COUNT(DISTINCT problem_id) FROM submissions WHERE user_id = $1`, userID).
		Scan(&attempted)
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT DATE(created_at) as day, COUNT(*) as count
		 FROM submissions WHERE user_id = $1 AND created_at > NOW() - INTERVAL '365 days'
		 GROUP BY DATE(created_at) ORDER BY day`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type dayCount struct {
		Day   string `json:"day"`
		Count int    `json:"count"`
	}
	var activity []dayCount
	for rows.Next() {
		var dc dayCount
		var day interface{}
		if err := rows.Scan(&day, &dc.Count); err != nil {
			return nil, err
		}
		dc.Day = fmt.Sprintf("%v", day)
		activity = append(activity, dc)
	}

	return map[string]any{
		"solved":    solved,
		"attempted": attempted,
		"activity":  activity,
	}, rows.Err()
}
