package auth

import (
	"net/http"
	"strings"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/api"
	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/user"
)

func RequireAuth(next http.Handler) http.Handler {
	return api.Handler(func(w http.ResponseWriter, r *http.Request) error {
		scheme, tokenString, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		tokenString = strings.TrimSpace(tokenString)
		if !strings.EqualFold(scheme, "Bearer") || tokenString == "" {
			return ErrMissingToken
		}

		token, err := ValidateAccessToken(tokenString)
		if err != nil {
			return err
		}

		next.ServeHTTP(w, r.WithContext(user.ContextWithToken(r.Context(), token)))
		return nil
	})
}
