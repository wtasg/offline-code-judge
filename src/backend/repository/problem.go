package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"offline-code-judge/model"
)

type ProblemRepo struct {
	pool *pgxpool.Pool
}

func NewProblemRepo(pool *pgxpool.Pool) *ProblemRepo {
	return &ProblemRepo{pool: pool}
}

func (r *ProblemRepo) List(ctx context.Context, difficulty string) ([]model.Problem, error) {
	query := `SELECT id, title, description, difficulty, constraints_json, limits_json, interface_json, created_at FROM problems`
	args := []any{}
	if difficulty != "" {
		query += ` WHERE difficulty = $1`
		args = append(args, difficulty)
	}
	query += ` ORDER BY id`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var problems []model.Problem
	for rows.Next() {
		var p model.Problem
		if err := rows.Scan(&p.ID, &p.Title, &p.Description, &p.Difficulty,
			&p.ConstraintsJSON, &p.LimitsJSON, &p.InterfaceJSON, &p.CreatedAt); err != nil {
			return nil, err
		}
		problems = append(problems, p)
	}
	return problems, rows.Err()
}

func (r *ProblemRepo) GetByID(ctx context.Context, id int) (*model.Problem, error) {
	var p model.Problem
	err := r.pool.QueryRow(ctx,
		`SELECT id, title, description, difficulty, constraints_json, limits_json, interface_json, created_at
		 FROM problems WHERE id = $1`, id).
		Scan(&p.ID, &p.Title, &p.Description, &p.Difficulty,
			&p.ConstraintsJSON, &p.LimitsJSON, &p.InterfaceJSON, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProblemRepo) Create(ctx context.Context, p *model.Problem) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO problems (title, description, difficulty, constraints_json, limits_json, interface_json)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`,
		p.Title, p.Description, p.Difficulty, p.ConstraintsJSON, p.LimitsJSON, p.InterfaceJSON).
		Scan(&p.ID, &p.CreatedAt)
}

func (r *ProblemRepo) Update(ctx context.Context, p *model.Problem) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE problems SET title=$1, description=$2, difficulty=$3, constraints_json=$4, limits_json=$5, interface_json=$6
		 WHERE id=$7`,
		p.Title, p.Description, p.Difficulty, p.ConstraintsJSON, p.LimitsJSON, p.InterfaceJSON, p.ID)
	return err
}

func (r *ProblemRepo) Delete(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM problems WHERE id = $1`, id)
	return err
}

func (r *ProblemRepo) GetTestCases(ctx context.Context, problemID int, includeHidden bool) ([]model.TestCase, error) {
	query := `SELECT id, problem_id, input, output, is_hidden FROM test_cases WHERE problem_id = $1`
	if !includeHidden {
		query += ` AND is_hidden = FALSE`
	}
	query += ` ORDER BY id`

	rows, err := r.pool.Query(ctx, query, problemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tcs []model.TestCase
	for rows.Next() {
		var tc model.TestCase
		if err := rows.Scan(&tc.ID, &tc.ProblemID, &tc.Input, &tc.Output, &tc.IsHidden); err != nil {
			return nil, err
		}
		tcs = append(tcs, tc)
	}
	return tcs, rows.Err()
}

func (r *ProblemRepo) CreateTestCase(ctx context.Context, tc *model.TestCase) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES ($1, $2, $3, $4) RETURNING id`,
		tc.ProblemID, tc.Input, tc.Output, tc.IsHidden).Scan(&tc.ID)
}

func (r *ProblemRepo) ListTemplates(ctx context.Context, problemID int) ([]model.ProblemTemplate, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, problem_id, language, template_code, updated_at FROM problem_templates WHERE problem_id = $1 ORDER BY language`,
		problemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tpls []model.ProblemTemplate
	for rows.Next() {
		var t model.ProblemTemplate
		if err := rows.Scan(&t.ID, &t.ProblemID, &t.Language, &t.TemplateCode, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tpls = append(tpls, t)
	}
	return tpls, rows.Err()
}

func (r *ProblemRepo) GetTemplate(ctx context.Context, problemID int, language string) (*model.ProblemTemplate, error) {
	var t model.ProblemTemplate
	err := r.pool.QueryRow(ctx,
		`SELECT id, problem_id, language, template_code, updated_at FROM problem_templates WHERE problem_id = $1 AND language = $2`,
		problemID, language).Scan(&t.ID, &t.ProblemID, &t.Language, &t.TemplateCode, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ProblemRepo) UpsertTemplate(ctx context.Context, t *model.ProblemTemplate) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO problem_templates (problem_id, language, template_code, updated_at)
		 VALUES ($1, $2, $3, NOW())
		 ON CONFLICT (problem_id, language) DO UPDATE
		   SET template_code = EXCLUDED.template_code, updated_at = NOW()
		 RETURNING id, updated_at`,
		t.ProblemID, t.Language, t.TemplateCode).Scan(&t.ID, &t.UpdatedAt)
}

func (r *ProblemRepo) DeleteTemplate(ctx context.Context, problemID int, language string) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM problem_templates WHERE problem_id = $1 AND language = $2`,
		problemID, language)
	return err
}
