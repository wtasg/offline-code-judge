package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"offline-code-judge/model"
	"offline-code-judge/queue"
	"offline-code-judge/repository"
)

func normalizeLanguage(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "python":
		return "python"
	case "javascript", "js":
		return "javascript"
	case "go", "golang":
		return "go"
	case "typescript_v6", "typescript-v6", "typescript v6", "typescript6", "ts6":
		return "typescript_v6"
	default:
		return ""
	}
}

type submissionHandler struct {
	repo  *repository.SubmissionRepo
	queue *queue.Queue
}

func (h *submissionHandler) create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProblemID int    `json:"problem_id"`
		Language  string `json:"language"`
		Code      string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.ProblemID == 0 || req.Language == "" || req.Code == "" {
		writeError(w, http.StatusBadRequest, "problem_id, language, and code are required")
		return
	}

	const maxCodeLen = 50 * 1024 // 50KB
	if len(req.Code) > maxCodeLen {
		writeError(w, http.StatusBadRequest, "code exceeds maximum length of 50KB")
		return
	}

	normalizedLang := normalizeLanguage(req.Language)
	if normalizedLang == "" {
		writeError(w, http.StatusBadRequest, "unsupported language")
		return
	}
	req.Language = normalizedLang

	sub := &model.Submission{
		UserID:    1,
		ProblemID: req.ProblemID,
		Language:  req.Language,
		Code:      req.Code,
		Status:    "pending",
	}

	if err := h.repo.Create(r.Context(), sub); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := h.queue.Enqueue(sub.ID); err != nil {
		writeError(w, http.StatusServiceUnavailable, "judge queue is full, try again later")
		return
	}

	writeJSON(w, http.StatusCreated, sub)
}

func (h *submissionHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	sub, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "submission not found")
		return
	}

	results, err := h.repo.GetResults(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if results == nil {
		results = []model.SubmissionResult{}
	}

	for i := range results {
		if results[i].IsHidden {
			results[i].Stdout = ""
			results[i].Stderr = ""
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"submission": sub,
		"results":    results,
	})
}

func (h *submissionHandler) listByProblem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	subs, err := h.repo.ListByProblem(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if subs == nil {
		subs = []model.Submission{}
	}
	writeJSON(w, http.StatusOK, subs)
}
