package executor

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"offline-code-judge/model"
)

type LocalExecutor struct{}

func NewLocalExecutor() *LocalExecutor {
	return &LocalExecutor{}
}

type langConfig struct {
	extension string
	compile   func(dir, file string) (string, error)
	runCmd    func(dir, file string) []string
}

var languages = map[string]langConfig{
	"python": {
		extension: ".py",
		compile:   nil,
		runCmd: func(dir, file string) []string {
			return []string{"python3", filepath.Join(dir, file)}
		},
	},
	"javascript": {
		extension: ".js",
		compile:   nil,
		runCmd: func(dir, file string) []string {
			return []string{"node", filepath.Join(dir, file)}
		},
	},
	"typescript_v6": {
		extension: ".ts",
		compile:   nil,
		runCmd: func(dir, file string) []string {
			return []string{"tsx", filepath.Join(dir, file)}
		},
	},
	"go": {
		extension: ".go",
		compile: func(dir, file string) (string, error) {
			binary := filepath.Join(dir, "solution")
			cmd := exec.Command("go", "build", "-o", binary, filepath.Join(dir, file))
			cmd.Env = append(os.Environ(), "GOCACHE="+filepath.Join(dir, ".cache"))
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				return "", fmt.Errorf("compile error: %s", stderr.String())
			}
			return binary, nil
		},
		runCmd: func(dir, _ string) []string {
			return []string{filepath.Join(dir, "solution")}
		},
	},
}

func (e *LocalExecutor) Execute(lang, code, stdin string, limits model.Limits) (*model.ExecResult, error) {
	cfg, ok := languages[lang]
	if !ok {
		return &model.ExecResult{
			Stderr:   fmt.Sprintf("unsupported language: %s", lang),
			ExitCode: 1,
		}, nil
	}

	dir, err := os.MkdirTemp("", "judge-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	srcFile := "solution" + cfg.extension
	if err := os.WriteFile(filepath.Join(dir, srcFile), []byte(code), 0644); err != nil {
		return nil, fmt.Errorf("write source: %w", err)
	}

	if cfg.compile != nil {
		if _, err := cfg.compile(dir, srcFile); err != nil {
			return &model.ExecResult{
				Stderr:   err.Error(),
				ExitCode: 1,
			}, nil
		}
	}

	timeLimit := time.Duration(limits.TimeMs) * time.Millisecond
	if timeLimit == 0 {
		timeLimit = 5 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeLimit+500*time.Millisecond)
	defer cancel()

	args := cfg.runCmd(dir, srcFile)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err = cmd.Run()
	elapsed := time.Since(start)

	result := &model.ExecResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		TimeMs:   int(elapsed.Milliseconds()),
		MemoryKb: 0,
	}

	if ctx.Err() == context.DeadlineExceeded {
		result.ExitCode = -1
		result.Stderr = "time limit exceeded"
		return result, nil
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = 1
		}
	}

	return result, nil
}
