package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ecom-api/domain"
	"ecom-api/service"

	"github.com/go-chi/chi/v5"
)

type ProductHandler struct { Svc *service.ProductService }

func (h *ProductHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Get("/{id}", h.get)
	r.Post("/", h.create)
	return r
}

func (h *ProductHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 100 { limit = 20 }
	ps, err := h.Svc.List(r.Context(), limit, offset)
	if err != nil { JSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list"}); return }
	JSON(w, http.StatusOK, map[string]any{"items": ps, "limit": limit, "offset": offset})
}

func (h *ProductHandler) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, err := h.Svc.Get(r.Context(), id)
	if err != nil { JSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); return }
	JSON(w, http.StatusOK, p)
}

func (h *ProductHandler) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug string `json:"slug"`
		Title string `json:"title"`
		Description string `json:"description"`
		PriceCents int `json:"priceCents"`
		Currency string `json:"currency"`
		Stock int `json:"stock"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	product := domain.Product{
		Slug: body.Slug,
		Title: body.Title,
		Description: body.Description,
		PriceCents: body.PriceCents,
		Currency: body.Currency,
		Stock: body.Stock,
	}

	created, err := h.Svc.Create(r.Context(), product)
	if err != nil {
		JSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	JSON(w, http.StatusCreated, created)
}
