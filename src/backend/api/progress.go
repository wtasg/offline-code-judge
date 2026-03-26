package api

import (
	"net/http"

	"offline-code-judge/repository"
)

type progressHandler struct {
	repo *repository.SubmissionRepo
}

func (h *progressHandler) getProgress(w http.ResponseWriter, r *http.Request) {
	progress, err := h.repo.GetProgress(r.Context(), 1)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, progress)
}
