package http

import (
	"encoding/json"
	"net/http"

	"ecom-api/service"
)

type OrderHandler struct{ Svc *service.OrderService }

func (h *OrderHandler) Place(w http.ResponseWriter, r *http.Request) {
	var body struct{ Currency string }
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Currency == "" { body.Currency = "USD" }
	uid := r.Context().Value(CtxUserID).(string)
	o, err := h.Svc.PlaceOrder(r.Context(), uid, body.Currency)
	if err != nil { JSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()}); return }
	JSON(w, http.StatusOK, o)
}
