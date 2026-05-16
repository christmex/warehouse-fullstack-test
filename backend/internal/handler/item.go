package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/logique/warehouse/internal/model"
	"github.com/logique/warehouse/internal/repository"
	"github.com/logique/warehouse/internal/response"
	"github.com/logique/warehouse/internal/service"
	"github.com/logique/warehouse/internal/validator"
)

type ItemHandler struct {
	svc *service.ItemService
	v   *validator.Validator
}

func NewItemHandler(svc *service.ItemService, v *validator.Validator) *ItemHandler {
	return &ItemHandler{svc: svc, v: v}
}

type itemRequest struct {
	SKU      string `json:"sku" validate:"required,min=1,max=64"`
	Name     string `json:"name" validate:"required,min=1,max=255"`
	Category string `json:"category" validate:"required,min=1,max=64"`
	Unit     string `json:"unit" validate:"required,min=1,max=32"`
}

func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req itemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if errs := h.v.Validate(req); errs != nil {
		response.Error(w, http.StatusBadRequest, "validation failed", errs...)
		return
	}

	it, err := h.svc.Create(r.Context(), service.CreateItemInput{
		SKU: req.SKU, Name: req.Name, Category: req.Category, Unit: req.Unit,
	})
	if err != nil {
		if errors.Is(err, model.ErrSKUExists) {
			response.Error(w, http.StatusConflict, "SKU already exists",
				response.FieldErr{Field: "sku", Reason: "Duplicate entry"})
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to create item")
		return
	}
	response.Created(w, "Item created successfully", it)
}

func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	f := repository.ListItemsFilter{
		Search:   q.Get("search"),
		Category: q.Get("category"),
		Page:     page,
		Limit:    limit,
	}
	items, total, err := h.svc.List(r.Context(), f)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list items")
		return
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = 10
	}
	response.OKList(w, "Items retrieved successfully", items,
		&response.Meta{Page: f.Page, Limit: f.Limit, Total: total})
}

func (h *ItemHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	it, err := h.svc.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "item not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to get item")
		return
	}
	response.OK(w, "Item retrieved successfully", it)
}

func (h *ItemHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req itemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if errs := h.v.Validate(req); errs != nil {
		response.Error(w, http.StatusBadRequest, "validation failed", errs...)
		return
	}
	it, err := h.svc.Update(r.Context(), id, service.UpdateItemInput{
		SKU: req.SKU, Name: req.Name, Category: req.Category, Unit: req.Unit,
	})
	if err != nil {
		switch {
		case errors.Is(err, model.ErrNotFound):
			response.Error(w, http.StatusNotFound, "item not found")
		case errors.Is(err, model.ErrSKUExists):
			response.Error(w, http.StatusConflict, "SKU already exists",
				response.FieldErr{Field: "sku", Reason: "Duplicate entry"})
		default:
			response.Error(w, http.StatusInternalServerError, "failed to update item")
		}
		return
	}
	response.OK(w, "Item updated successfully", it)
}

func (h *ItemHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, model.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "item not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to delete item")
		return
	}
	response.OK(w, "Item deleted successfully", nil)
}
