package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/logique/warehouse/internal/model"
	"github.com/logique/warehouse/internal/response"
	"github.com/logique/warehouse/internal/service"
	"github.com/logique/warehouse/internal/validator"
)

type StockHandler struct {
	svc *service.StockService
	v   *validator.Validator
}

func NewStockHandler(svc *service.StockService, v *validator.Validator) *StockHandler {
	return &StockHandler{svc: svc, v: v}
}

type receiveRequest struct {
	ItemID     string `json:"item_id" validate:"required,uuid"`
	LocationID string `json:"location_id" validate:"required,uuid"`
	Qty        int    `json:"qty" validate:"required,gt=0"`
}

func (h *StockHandler) Receive(w http.ResponseWriter, r *http.Request) {
	var req receiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if errs := h.v.Validate(req); errs != nil {
		response.Error(w, http.StatusBadRequest, "validation failed", errs...)
		return
	}
	itemID, _ := uuid.Parse(req.ItemID)
	locID, _ := uuid.Parse(req.LocationID)
	st, err := h.svc.Receive(r.Context(), service.ReceiveInput{
		ItemID: itemID, LocationID: locID, Qty: req.Qty,
	})
	if err != nil {
		switch {
		case errors.Is(err, model.ErrItemMissing):
			response.Error(w, http.StatusNotFound, "item not found",
				response.FieldErr{Field: "item_id", Reason: "Does not exist"})
		case errors.Is(err, model.ErrLocationMissing):
			response.Error(w, http.StatusNotFound, "location not found",
				response.FieldErr{Field: "location_id", Reason: "Does not exist"})
		case errors.Is(err, model.ErrNegativeStock):
			response.Error(w, http.StatusUnprocessableEntity, "stock cannot be negative",
				response.FieldErr{Field: "qty", Reason: "Must be positive"})
		default:
			response.Error(w, http.StatusInternalServerError, "failed to receive stock")
		}
		return
	}
	response.Created(w, "Stock received successfully", st)
}

func (h *StockHandler) ListByItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := uuid.Parse(chi.URLParam(r, "item_id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid item_id")
		return
	}
	stocks, err := h.svc.ListByItem(r.Context(), itemID)
	if err != nil {
		if errors.Is(err, model.ErrItemMissing) {
			response.Error(w, http.StatusNotFound, "item not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to list stock")
		return
	}
	response.OK(w, "Stock retrieved successfully", stocks)
}
