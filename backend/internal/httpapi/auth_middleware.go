package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/mmaglione1/geekit/backend/internal/domain"
)

type contextKey string

const authContextKey contextKey = "auth_info"

// AuthInfo contiene la identidad autenticada extraída del JWT para usar en handlers.
type AuthInfo struct {
	UserID    string
	Role      domain.Role
	IsNewUser bool
}

// TokenParserFunc abstrae la verificación de un token Bearer sin acoplar httpapi a service.
type TokenParserFunc func(tokenString string) (AuthInfo, error)

// WithAuthInfo guarda la identidad autenticada en el contexto del request.
func WithAuthInfo(ctx context.Context, info AuthInfo) context.Context {
	return context.WithValue(ctx, authContextKey, info)
}

// AuthInfoFromContext recupera la identidad autenticada del contexto del request.
func AuthInfoFromContext(ctx context.Context) (AuthInfo, bool) {
	info, ok := ctx.Value(authContextKey).(AuthInfo)
	return info, ok
}

// Authenticate verifica el header Authorization: Bearer <token> e inyecta AuthInfo en el contexto.
func Authenticate(parseToken TokenParserFunc) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				WriteError(w, http.StatusUnauthorized, "unauthorized", "missing authorization header")
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid authorization header format")
				return
			}

			info, err := parseToken(strings.TrimSpace(parts[1]))
			if err != nil {
				WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired token")
				return
			}

			ctx := WithAuthInfo(r.Context(), info)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireCompletedOnboarding bloquea el acceso si el usuario todavía no eligió su username.
func RequireCompletedOnboarding() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			info, ok := AuthInfoFromContext(r.Context())
			if !ok {
				WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
				return
			}

			if info.IsNewUser {
				WriteError(w, http.StatusForbidden, "onboarding_required", "must choose a username before accessing this resource")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
