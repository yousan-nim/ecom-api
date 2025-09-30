package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"ecom-api/util"
)

type contextKey string

const CtxUserID contextKey = "uid"
const CtxUserRole contextKey = "role"

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func with(ctx context.Context, k, v any) context.Context { return context.WithValue(ctx, k, v) }

func Auth(jwt *util.JWT) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(strings.ToLower(h), "bearer ") {
				JSON(w, http.StatusUnauthorized, map[string]string{"error": "missing token"})
				return
			}
			token := strings.TrimSpace(h[7:])
			claims, err := jwt.Verify(token)
			if err != nil {
				JSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
				return
			}
			uid, _ := claims["sub"].(string)
			role, _ := claims["role"].(string)
			ctx := r.Context()
			ctx = with(ctx, CtxUserID, uid)
			ctx = with(ctx, CtxUserRole, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
