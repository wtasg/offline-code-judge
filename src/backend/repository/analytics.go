package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalyticsRepo struct {
	pool *pgxpool.Pool
}

func NewAnalyticsRepo(pool *pgxpool.Pool) *AnalyticsRepo {
	return &AnalyticsRepo{pool: pool}
}

type OverviewStats struct {
	TotalSolved      int `json:"total_solved"`
	TotalSubmissions int `json:"total_submissions"`
	StreakDays        int `json:"streak_days"`
	AvgSolveTimeMs   int `json:"avg_solve_time_ms"`
}

func (r *AnalyticsRepo) GetOverview(ctx context.Context, userID int) (*OverviewStats, error) {
	var stats OverviewStats

	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(DISTINCT problem_id) FROM submissions WHERE user_id = $1 AND status = 'accepted'`,
		userID).Scan(&stats.TotalSolved)
	if err != nil {
		return nil, err
	}

	err = r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM submissions WHERE user_id = $1`, userID).Scan(&stats.TotalSubmissions)
	if err != nil {
		return nil, err
	}

	// Average time of accepted submissions
	var avgTime *float64
	err = r.pool.QueryRow(ctx,
		`SELECT AVG(time_ms) FROM submissions WHERE user_id = $1 AND status = 'accepted' AND time_ms IS NOT NULL`,
		userID).Scan(&avgTime)
	if err != nil {
		return nil, err
	}
	if avgTime != nil {
		stats.AvgSolveTimeMs = int(*avgTime)
	}

	// Calculate streak
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT DATE(created_at) as day
		 FROM submissions WHERE user_id = $1
		 ORDER BY day DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var days []time.Time
	for rows.Next() {
		var day time.Time
		if err := rows.Scan(&day); err != nil {
			return nil, err
		}
		days = append(days, day)
	}

	stats.StreakDays = calculateStreak(days)
	return &stats, nil
}

func calculateStreak(days []time.Time) int {
	if len(days) == 0 {
		return 0
	}
	streak := 1
	for i := 1; i < len(days); i++ {
		diff := days[i-1].Sub(days[i]).Hours() / 24
		if diff <= 1.5 {
			streak++
		} else {
			break
		}
	}
	return streak
}

type DailyActivity struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

func (r *AnalyticsRepo) GetActivity(ctx context.Context, userID int, rangeDays int) ([]DailyActivity, error) {
	query := `SELECT DATE(created_at) as day, COUNT(*) as count
		 FROM submissions WHERE user_id = $1 AND created_at > NOW() - $2::interval
		 GROUP BY DATE(created_at) ORDER BY day`

	interval := fmt.Sprintf("%d days", rangeDays)
	rows, err := r.pool.Query(ctx, query, userID, interval)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activity []DailyActivity
	for rows.Next() {
		var a DailyActivity
		var day time.Time
		if err := rows.Scan(&day, &a.Count); err != nil {
			return nil, err
		}
		a.Day = day.Format("2006-01-02")
		activity = append(activity, a)
	}
	return activity, rows.Err()
}

type LanguageStat struct {
	Language string `json:"language"`
	Count    int    `json:"count"`
}

func (r *AnalyticsRepo) GetLanguageStats(ctx context.Context, userID int) ([]LanguageStat, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT language, COUNT(*) as count FROM submissions WHERE user_id = $1 GROUP BY language ORDER BY count DESC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []LanguageStat
	for rows.Next() {
		var s LanguageStat
		if err := rows.Scan(&s.Language, &s.Count); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

type DifficultyStat struct {
	Difficulty string `json:"difficulty"`
	Solved     int    `json:"solved"`
	Attempted  int    `json:"attempted"`
	Total      int    `json:"total"`
}

func (r *AnalyticsRepo) GetDifficultyStats(ctx context.Context, userID int) ([]DifficultyStat, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT p.difficulty,
		   COUNT(DISTINCT p.id) as total,
		   COUNT(DISTINCT CASE WHEN s.id IS NOT NULL THEN p.id END) as attempted,
		   COUNT(DISTINCT CASE WHEN s.status = 'accepted' THEN p.id END) as solved
		 FROM problems p
		 LEFT JOIN submissions s ON s.problem_id = p.id AND s.user_id = $1
		 GROUP BY p.difficulty
		 ORDER BY CASE p.difficulty WHEN 'easy' THEN 1 WHEN 'medium' THEN 2 WHEN 'hard' THEN 3 END`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []DifficultyStat
	for rows.Next() {
		var s DifficultyStat
		if err := rows.Scan(&s.Difficulty, &s.Total, &s.Attempted, &s.Solved); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}
