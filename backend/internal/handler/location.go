package handler

import (
	"net/http"

	"github.com/logique/warehouse/internal/repository"
	"github.com/logique/warehouse/internal/response"
)

type LocationHandler struct {
	repo *repository.LocationRepository
}

func NewLocationHandler(repo *repository.LocationRepository) *LocationHandler {
	return &LocationHandler{repo: repo}
}

func (h *LocationHandler) List(w http.ResponseWriter, r *http.Request) {
	locs, err := h.repo.List(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list locations")
		return
	}
	response.OK(w, "Locations retrieved successfully", locs)
}
