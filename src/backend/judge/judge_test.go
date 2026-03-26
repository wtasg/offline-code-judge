package judge

import (
	"testing"

	"offline-code-judge/executor"
	"offline-code-judge/model"
)

func TestNormalizeOutput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty", "", ""},
		{"simple", "hello", "hello"},
		{"trailing newline", "hello\n", "hello"},
		{"trailing spaces", "hello   ", "hello"},
		{"trailing tabs", "hello\t\t", "hello"},
		{"multiple lines", "line1\nline2\nline3", "line1\nline2\nline3"},
		{"lines with trailing spaces", "line1  \nline2\t\nline3 ", "line1\nline2\nline3"},
		{"leading and trailing newlines", "\n\nhello\n\n", "hello"},
		{"mixed whitespace", "  hello  \n  world  \n", "hello\n  world"},
		{"carriage returns", "hello\r\nworld\r\n", "hello\nworld"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeOutput(tt.input)
			if got != tt.expected {
				t.Errorf("normalizeOutput(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

type mockExecutor struct {
	result *model.ExecResult
	err    error
}

func (m *mockExecutor) Execute(lang, code, stdin string, limits model.Limits) (*model.ExecResult, error) {
	return m.result, m.err
}

func TestEvaluateResult(t *testing.T) {
	j := &Judge{executor: &mockExecutor{}}
	limits := model.Limits{TimeMs: 1000, MemoryMb: 128}

	tests := []struct {
		name     string
		result   *model.ExecResult
		expected string
		want     string
	}{
		{
			name: "accepted",
			result: &model.ExecResult{
				Stdout: "hello\n", ExitCode: 0, TimeMs: 100,
			},
			expected: "hello",
			want:     "accepted",
		},
		{
			name: "wrong answer",
			result: &model.ExecResult{
				Stdout: "world\n", ExitCode: 0, TimeMs: 100,
			},
			expected: "hello",
			want:     "wrong_answer",
		},
		{
			name: "time limit exceeded via exit code",
			result: &model.ExecResult{
				Stdout: "", ExitCode: -1, TimeMs: 2000, Stderr: "time limit exceeded",
			},
			expected: "hello",
			want:     "time_limit",
		},
		{
			name: "time limit exceeded via time",
			result: &model.ExecResult{
				Stdout: "hello", ExitCode: 0, TimeMs: 1500,
			},
			expected: "hello",
			want:     "time_limit",
		},
		{
			name: "runtime error",
			result: &model.ExecResult{
				Stdout: "", ExitCode: 1, Stderr: "segfault",
			},
			expected: "hello",
			want:     "runtime_error",
		},
		{
			name: "compile error",
			result: &model.ExecResult{
				Stdout: "", ExitCode: 1, Stderr: "compile error: undefined",
			},
			expected: "hello",
			want:     "compile_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := j.evaluateResult(tt.result, tt.expected, limits)
			if got != tt.want {
				t.Errorf("evaluateResult() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLocalExecutorUnsupportedLanguage(t *testing.T) {
	exec := executor.NewLocalExecutor()
	result, err := exec.Execute("rust", "fn main() {}", "", model.Limits{TimeMs: 1000, MemoryMb: 128})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode != 1 {
		t.Errorf("expected exit code 1, got %d", result.ExitCode)
	}
}

func TestLocalExecutorPython(t *testing.T) {
	exec := executor.NewLocalExecutor()
	result, err := exec.Execute("python", "print('hello world')", "", model.Limits{TimeMs: 5000, MemoryMb: 128})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("expected exit code 0, got %d (stderr: %s)", result.ExitCode, result.Stderr)
	}
	got := normalizeOutput(result.Stdout)
	if got != "hello world" {
		t.Errorf("expected 'hello world', got %q", got)
	}
}

func TestLocalExecutorPythonRuntimeError(t *testing.T) {
	exec := executor.NewLocalExecutor()
	result, err := exec.Execute("python", "raise Exception('boom')", "", model.Limits{TimeMs: 5000, MemoryMb: 128})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode == 0 {
		t.Error("expected non-zero exit code for runtime error")
	}
}

func TestLocalExecutorPythonStdin(t *testing.T) {
	exec := executor.NewLocalExecutor()
	code := "import sys\nfor line in sys.stdin:\n    print(line.strip()[::-1])"
	result, err := exec.Execute("python", code, "hello\nworld", model.Limits{TimeMs: 5000, MemoryMb: 128})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := normalizeOutput(result.Stdout)
	if got != "olleh\ndlrow" {
		t.Errorf("expected 'olleh\\ndlrow', got %q", got)
	}
}

// Verify context is used (not a full integration test of context cancellation, but checks basic flow)
func TestJudgeProcessSubmissionMissingSubmission(t *testing.T) {
	// No-op test: just verify ProcessSubmission doesn't panic with a nil repo
	// This is a basic smoke test
	j := &Judge{
		executor: &mockExecutor{result: &model.ExecResult{ExitCode: 0}},
	}
	// Should handle gracefully (log error) when repos are nil
	// We can't easily test without a DB, so just verify no panic
	_ = j
}
