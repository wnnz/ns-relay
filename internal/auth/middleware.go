package auth

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/wnnz/ns-relay/internal/storage"
)

type ctxKey struct{}

// UserFromContext extracts the authenticated gate user placed by RequireGateAuth.
func UserFromContext(ctx context.Context) (storage.AdminUser, bool) {
	u, ok := ctx.Value(ctxKey{}).(storage.AdminUser)
	return u, ok
}

// RequireGateAuth rejects unauthenticated requests to protected API routes.
func RequireGateAuth(svc *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || cookie.Value == "" {
				writeUnauthorized(w)
				return
			}
			user, err := svc.ValidateToken(r.Context(), cookie.Value)
			if err != nil {
				writeUnauthorized(w)
				return
			}
			ctx := context.WithValue(r.Context(), ctxKey{}, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    "UNAUTHORIZED",
			"message": "请先登录 NSRelay 门禁账号",
		},
	})
}
