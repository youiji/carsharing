package handlers

import (
	"net/http"

	"carsharing/internal/services"
	"carsharing/internal/util"
)

type StatsHandler struct {
	svc *services.StatsService
}

func (h *StatsHandler) Get(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.Get(r.Context())
	if err != nil {
		util.WriteError(w, r, err)
		return
	}
	util.WriteJSON(w, http.StatusOK, stats)
}
