-- +goose Up
CREATE TABLE IF NOT EXISTS problem_templates (
    id SERIAL PRIMARY KEY,
    problem_id INTEGER NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    language VARCHAR(30) NOT NULL,
    template_code TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_problem_templates UNIQUE (problem_id, language)
);

CREATE INDEX IF NOT EXISTS idx_problem_templates_problem_id ON problem_templates(problem_id);

-- +goose Down
DROP TABLE IF EXISTS problem_templates;
