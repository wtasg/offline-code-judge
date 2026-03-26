package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"offline-code-judge/model"
	"offline-code-judge/repository"
)

type pathHandler struct {
	repo *repository.PathRepo
}

func (h *pathHandler) list(w http.ResponseWriter, r *http.Request) {
	paths, err := h.repo.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if paths == nil {
		paths = []model.Path{}
	}
	writeJSON(w, http.StatusOK, paths)
}

func (h *pathHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	path, err := h.repo.GetByID(r.Context(), id, 1)
	if err != nil {
		writeError(w, http.StatusNotFound, "path not found")
		return
	}
	writeJSON(w, http.StatusOK, path)
}

func (h *pathHandler) create(w http.ResponseWriter, r *http.Request) {
	var p model.Path
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if p.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if err := h.repo.Create(r.Context(), &p); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, p)
}
