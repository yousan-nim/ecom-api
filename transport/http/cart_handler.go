package http

import (
	"encoding/json"
	"net/http"

	"ecom-api/service"
)

type CartHandler struct{ Svc *service.CartService }

func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	var body struct{ ProductID string; Qty int }
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Qty <= 0 { body.Qty = 1 }
	uid := r.Context().Value(CtxUserID).(string)
	if err := h.Svc.AddItem(r.Context(), uid, body.ProductID, body.Qty); err != nil {
		JSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
