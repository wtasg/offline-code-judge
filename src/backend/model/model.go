package model

import (
	"encoding/json"
	"time"
)

type Problem struct {
	ID              int             `json:"id"`
	Title           string          `json:"title"`
	Description     string          `json:"description"`
	Difficulty      string          `json:"difficulty"`
	ConstraintsJSON json.RawMessage `json:"constraints_json"`
	LimitsJSON      json.RawMessage `json:"limits_json"`
	InterfaceJSON   json.RawMessage `json:"interface_json"`
	CreatedAt       time.Time       `json:"created_at"`
}

type TestCase struct {
	ID        int    `json:"id"`
	ProblemID int    `json:"problem_id"`
	Input     string `json:"input"`
	Output    string `json:"output"`
	IsHidden  bool   `json:"is_hidden"`
}

type Submission struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	ProblemID int       `json:"problem_id"`
	Language  string    `json:"language"`
	Code      string    `json:"code"`
	Status    string    `json:"status"`
	TimeMs    *int      `json:"time_ms"`
	MemoryKb  *int      `json:"memory_kb"`
	CreatedAt time.Time `json:"created_at"`
}

type SubmissionResult struct {
	ID           int    `json:"id"`
	SubmissionID int    `json:"submission_id"`
	TestCaseID   int    `json:"test_case_id"`
	Status       string `json:"status"`
	TimeMs       *int   `json:"time_ms"`
	MemoryKb     *int   `json:"memory_kb"`
	Stdout       string `json:"stdout"`
	Stderr       string `json:"stderr"`
	IsHidden     bool   `json:"is_hidden"`
}

type Path struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	Nodes       []PathNode `json:"nodes,omitempty"`
}

type PathNode struct {
	ID         int      `json:"id"`
	PathID     int      `json:"path_id"`
	ProblemID  int      `json:"problem_id"`
	OrderIndex int      `json:"order_index"`
	Problem    *Problem `json:"problem,omitempty"`
	Solved     bool     `json:"solved"`
}

type ProblemTemplate struct {
	ID           int       `json:"id"`
	ProblemID    int       `json:"problem_id"`
	Language     string    `json:"language"`
	TemplateCode string    `json:"template_code"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ExecResult struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
	TimeMs   int    `json:"time_ms"`
	MemoryKb int    `json:"memory_kb"`
}

type Limits struct {
	TimeMs   int `json:"time_ms"`
	MemoryMb int `json:"memory_mb"`
}
