package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"ecom-api/service"
)

type AuthHandler struct {
	Svc *service.AuthService
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name, Email, Password string
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))
	u, token, err := h.Svc.Signup(r.Context(), body.Name, body.Email, body.Password)
	if err != nil {
		JSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	JSON(w, http.StatusOK, map[string]any{"user": u, "token": token})
}

func (h *AuthHandler) Signin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email, Password string
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))
	u, token, err := h.Svc.Signin(r.Context(), body.Email, body.Password)
	if err != nil {
		JSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}
	JSON(w, http.StatusOK, map[string]any{"user": u, "token": token})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	uid := r.Context().Value(CtxUserID).(string)
	JSON(w, http.StatusOK, map[string]string{"id": uid})
}

