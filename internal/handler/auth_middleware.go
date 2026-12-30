package handler

import (
	"context"
	"net/http"
	"strings"

	"practice/internal/model"
	"practice/internal/security"
)

type userContextKey struct{}

func RequireAuth(tokens *security.TokenManager, sessions model.ISessionStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if tokens == nil || sessions == nil {
				writeError(w, http.StatusNotImplemented, "authentication is not configured")
				return
			}
			parts := strings.Fields(r.Header.Get("Authorization"))
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				writeError(w, http.StatusUnauthorized, "authentication required")
				return
			}
			user, err := tokens.Parse(parts[1])
			if err != nil {
				writeError(w, http.StatusUnauthorized, "invalid authentication token")
				return
			}
			session, err := sessions.Get(r.Context(), user.SessionID)
			if err != nil || session.UserID != user.ID {
				writeError(w, http.StatusUnauthorized, "invalid authentication session")
				return
			}
			user.Role = session.Role
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey{}, user)))
		})
	}
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := userFromContext(r.Context())
			if !ok {
				writeError(w, http.StatusUnauthorized, "authentication required")
				return
			}
			if user.Role != role {
				writeError(w, http.StatusForbidden, "insufficient permissions")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func userFromContext(ctx context.Context) (model.AuthenticatedUser, bool) {
	v, ok := ctx.Value(userContextKey{}).(model.AuthenticatedUser)
	return v, ok
}
