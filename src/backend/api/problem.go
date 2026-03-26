package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"offline-code-judge/model"
	"offline-code-judge/repository"
)

type problemHandler struct {
	repo *repository.ProblemRepo
}

func (h *problemHandler) list(w http.ResponseWriter, r *http.Request) {
	difficulty := r.URL.Query().Get("difficulty")
	problems, err := h.repo.List(r.Context(), difficulty)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if problems == nil {
		problems = []model.Problem{}
	}
	writeJSON(w, http.StatusOK, problems)
}

func (h *problemHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	problem, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "problem not found")
		return
	}

	testCases, err := h.repo.GetTestCases(r.Context(), id, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if testCases == nil {
		testCases = []model.TestCase{}
	}

	templates, err := h.repo.ListTemplates(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if templates == nil {
		templates = []model.ProblemTemplate{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"problem":    problem,
		"test_cases": testCases,
		"templates":  templates,
	})
}

func (h *problemHandler) create(w http.ResponseWriter, r *http.Request) {
	var p model.Problem
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if p.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if len(p.Title) > 255 {
		writeError(w, http.StatusBadRequest, "title exceeds maximum length of 255 characters")
		return
	}
	if p.Difficulty == "" {
		p.Difficulty = "easy"
	}
	validDifficulties := map[string]bool{"easy": true, "medium": true, "hard": true}
	if !validDifficulties[p.Difficulty] {
		writeError(w, http.StatusBadRequest, "difficulty must be easy, medium, or hard")
		return
	}
	if p.ConstraintsJSON == nil {
		p.ConstraintsJSON = json.RawMessage(`{}`)
	}
	if p.LimitsJSON == nil {
		p.LimitsJSON = json.RawMessage(`{"time_ms": 1000, "memory_mb": 128}`)
	}
	if p.InterfaceJSON == nil {
		p.InterfaceJSON = json.RawMessage(`{}`)
	}
	if err := h.repo.Create(r.Context(), &p); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (h *problemHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var p model.Problem
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	p.ID = id
	if len(p.Title) > 255 {
		writeError(w, http.StatusBadRequest, "title exceeds maximum length of 255 characters")
		return
	}
	if p.Difficulty != "" {
		validDifficulties := map[string]bool{"easy": true, "medium": true, "hard": true}
		if !validDifficulties[p.Difficulty] {
			writeError(w, http.StatusBadRequest, "difficulty must be easy, medium, or hard")
			return
		}
	}
	if p.ConstraintsJSON == nil {
		p.ConstraintsJSON = json.RawMessage(`{}`)
	}
	if p.LimitsJSON == nil {
		p.LimitsJSON = json.RawMessage(`{"time_ms": 1000, "memory_mb": 128}`)
	}
	if p.InterfaceJSON == nil {
		p.InterfaceJSON = json.RawMessage(`{}`)
	}
	if err := h.repo.Update(r.Context(), &p); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *problemHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *problemHandler) getTestCases(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	tcs, err := h.repo.GetTestCases(r.Context(), id, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if tcs == nil {
		tcs = []model.TestCase{}
	}
	writeJSON(w, http.StatusOK, tcs)
}

func (h *problemHandler) createTestCase(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var tc model.TestCase
	if err := json.NewDecoder(r.Body).Decode(&tc); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	tc.ProblemID = id
	if err := h.repo.CreateTestCase(r.Context(), &tc); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, tc)
}

func (h *problemHandler) getTemplates(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	tpls, err := h.repo.ListTemplates(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if tpls == nil {
		tpls = []model.ProblemTemplate{}
	}
	writeJSON(w, http.StatusOK, tpls)
}

func (h *problemHandler) upsertTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	language := r.PathValue("language")
	validLangs := map[string]bool{"python": true, "javascript": true, "go": true, "typescript_v6": true}
	if !validLangs[language] {
		writeError(w, http.StatusBadRequest, "unsupported language")
		return
	}
	var body struct {
		TemplateCode string `json:"template_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	const maxTplLen = 64 * 1024
	if len(body.TemplateCode) > maxTplLen {
		writeError(w, http.StatusBadRequest, "template_code exceeds 64KB")
		return
	}
	tpl := &model.ProblemTemplate{
		ProblemID:    id,
		Language:     language,
		TemplateCode: body.TemplateCode,
	}
	if err := h.repo.UpsertTemplate(r.Context(), tpl); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, tpl)
}

func (h *problemHandler) deleteTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	language := r.PathValue("language")
	if err := h.repo.DeleteTemplate(r.Context(), id, language); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
