package api

import (
	"net/http"
	"strconv"

	"offline-code-judge/repository"
)

type analyticsHandler struct {
	repo *repository.AnalyticsRepo
}

func (h *analyticsHandler) overview(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.GetOverview(r.Context(), 1)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *analyticsHandler) activity(w http.ResponseWriter, r *http.Request) {
	rangeParam := r.URL.Query().Get("range")
	days := 30
	switch rangeParam {
	case "7d":
		days = 7
	case "90d":
		days = 90
	case "1y":
		days = 365
	case "all":
		days = 3650
	}
	data, err := h.repo.GetActivity(r.Context(), 1, days)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if data == nil {
		data = []repository.DailyActivity{}
	}
	writeJSON(w, http.StatusOK, data)
}

func (h *analyticsHandler) languages(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.GetLanguageStats(r.Context(), 1)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if stats == nil {
		stats = []repository.LanguageStat{}
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *analyticsHandler) difficulty(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.GetDifficultyStats(r.Context(), 1)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if stats == nil {
		stats = []repository.DifficultyStat{}
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *analyticsHandler) problemStats(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	_ = id // TODO: per-problem stats
	writeJSON(w, http.StatusOK, map[string]any{})
}
