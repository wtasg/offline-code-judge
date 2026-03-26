package judge

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"sync"

	"offline-code-judge/executor"
	"offline-code-judge/model"
	"offline-code-judge/repository"
	"offline-code-judge/wrapper"
)

// MaxConcurrentTests controls how many test cases run in parallel per submission.
var MaxConcurrentTests = 4

type Judge struct {
	problemRepo    *repository.ProblemRepo
	submissionRepo *repository.SubmissionRepo
	executor       executor.Executor
}

func New(pr *repository.ProblemRepo, sr *repository.SubmissionRepo, exec executor.Executor) *Judge {
	return &Judge{
		problemRepo:    pr,
		submissionRepo: sr,
		executor:       exec,
	}
}

type testResult struct {
	index    int
	tcID     int
	status   string
	timeMs   int
	memoryKb int
	stdout   string
	stderr   string
	err      error
}

func (j *Judge) ProcessSubmission(ctx context.Context, submissionID int) {
	sub, err := j.submissionRepo.GetByID(ctx, submissionID)
	if err != nil {
		log.Printf("Judge: failed to get submission %d: %v", submissionID, err)
		return
	}

	if err := j.submissionRepo.UpdateStatus(ctx, submissionID, "running", nil, nil); err != nil {
		log.Printf("Judge: failed to update status: %v", err)
		return
	}

	problem, err := j.problemRepo.GetByID(ctx, sub.ProblemID)
	if err != nil {
		log.Printf("Judge: failed to get problem %d: %v", sub.ProblemID, err)
		j.fail(ctx, submissionID, "runtime_error")
		return
	}

	var limits model.Limits
	if err := json.Unmarshal(problem.LimitsJSON, &limits); err != nil {
		limits = model.Limits{TimeMs: 1000, MemoryMb: 128}
	}

	testCases, err := j.problemRepo.GetTestCases(ctx, sub.ProblemID, true)
	if err != nil {
		log.Printf("Judge: failed to get test cases: %v", err)
		j.fail(ctx, submissionID, "runtime_error")
		return
	}

	if len(testCases) == 0 {
		log.Printf("Judge: no test cases for problem %d", sub.ProblemID)
		j.fail(ctx, submissionID, "runtime_error")
		return
	}

	// Run test cases concurrently with a semaphore
	results := make([]testResult, len(testCases))
	sem := make(chan struct{}, MaxConcurrentTests)
	var wg sync.WaitGroup

	for i, tc := range testCases {
		wg.Add(1)
		go func(idx int, tc model.TestCase) {
			defer wg.Done()
			sem <- struct{}{}        // acquire
			defer func() { <-sem }() // release

			execCode := sub.Code
			if wc, err := wrapper.Generate(sub.Language, sub.Code, problem.InterfaceJSON); err == nil {
				execCode = wc
			}

			result, err := j.executor.Execute(sub.Language, execCode, tc.Input, limits)
			if err != nil {
				results[idx] = testResult{index: idx, tcID: tc.ID, err: err}
				return
			}

			status := j.evaluateResult(result, tc.Output, limits)
			results[idx] = testResult{
				index:    idx,
				tcID:     tc.ID,
				status:   status,
				timeMs:   result.TimeMs,
				memoryKb: result.MemoryKb,
				stdout:   result.Stdout,
				stderr:   result.Stderr,
			}
		}(i, tc)
	}
	wg.Wait()

	// Store results in order and compute final status
	finalStatus := "accepted"
	var maxTime, maxMemory int

	for _, tr := range results {
		if tr.err != nil {
			log.Printf("Judge: execution error: %v", tr.err)
			j.fail(ctx, submissionID, "runtime_error")
			return
		}

		sr := &model.SubmissionResult{
			SubmissionID: submissionID,
			TestCaseID:   tr.tcID,
			Status:       tr.status,
			TimeMs:       &tr.timeMs,
			MemoryKb:     &tr.memoryKb,
			Stdout:       tr.stdout,
			Stderr:       tr.stderr,
		}

		if err := j.submissionRepo.CreateResult(ctx, sr); err != nil {
			log.Printf("Judge: failed to store result: %v", err)
		}

		if tr.timeMs > maxTime {
			maxTime = tr.timeMs
		}
		if tr.memoryKb > maxMemory {
			maxMemory = tr.memoryKb
		}

		if tr.status != "accepted" && finalStatus == "accepted" {
			finalStatus = tr.status
		}
	}

	if err := j.submissionRepo.UpdateStatus(ctx, submissionID, finalStatus, &maxTime, &maxMemory); err != nil {
		log.Printf("Judge: failed to update final status: %v", err)
	}
}

func (j *Judge) evaluateResult(result *model.ExecResult, expected string, limits model.Limits) string {
	if result.ExitCode == -1 || result.TimeMs > limits.TimeMs {
		return "time_limit"
	}
	if result.ExitCode != 0 {
		if strings.Contains(result.Stderr, "compile error") {
			return "compile_error"
		}
		return "runtime_error"
	}
	if normalizeOutput(result.Stdout) != normalizeOutput(expected) {
		return "wrong_answer"
	}
	return "accepted"
}

func normalizeOutput(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t\r")
		result = append(result, trimmed)
	}
	return strings.Join(result, "\n")
}

func (j *Judge) fail(ctx context.Context, submissionID int, status string) {
	if err := j.submissionRepo.UpdateStatus(ctx, submissionID, status, nil, nil); err != nil {
		log.Printf("Judge: failed to update failure status: %v", err)
	}
}
