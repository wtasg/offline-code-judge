package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"offline-code-judge/model"
)

type PathRepo struct {
	pool *pgxpool.Pool
}

func NewPathRepo(pool *pgxpool.Pool) *PathRepo {
	return &PathRepo{pool: pool}
}

func (r *PathRepo) List(ctx context.Context) ([]model.Path, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, created_at FROM paths ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var paths []model.Path
	for rows.Next() {
		var p model.Path
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.CreatedAt); err != nil {
			return nil, err
		}
		paths = append(paths, p)
	}
	return paths, rows.Err()
}

func (r *PathRepo) GetByID(ctx context.Context, id int, userID int) (*model.Path, error) {
	var p model.Path
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, description, created_at FROM paths WHERE id = $1`, id).
		Scan(&p.ID, &p.Name, &p.Description, &p.CreatedAt)
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT pn.id, pn.path_id, pn.problem_id, pn.order_index,
		        pr.id, pr.title, pr.description, pr.difficulty, pr.constraints_json, pr.limits_json, pr.interface_json, pr.created_at,
		        CASE WHEN EXISTS (
		            SELECT 1 FROM submissions s WHERE s.problem_id = pn.problem_id AND s.user_id = $2 AND s.status = 'accepted'
		        ) THEN TRUE ELSE FALSE END as solved
		 FROM path_nodes pn
		 JOIN problems pr ON pr.id = pn.problem_id
		 WHERE pn.path_id = $1
		 ORDER BY pn.order_index`, id, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var n model.PathNode
		var prob model.Problem
		if err := rows.Scan(&n.ID, &n.PathID, &n.ProblemID, &n.OrderIndex,
			&prob.ID, &prob.Title, &prob.Description, &prob.Difficulty,
			&prob.ConstraintsJSON, &prob.LimitsJSON, &prob.InterfaceJSON, &prob.CreatedAt,
			&n.Solved); err != nil {
			return nil, err
		}
		n.Problem = &prob
		p.Nodes = append(p.Nodes, n)
	}
	return &p, rows.Err()
}

func (r *PathRepo) Create(ctx context.Context, p *model.Path) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO paths (name, description) VALUES ($1, $2) RETURNING id, created_at`,
		p.Name, p.Description).Scan(&p.ID, &p.CreatedAt)
}
