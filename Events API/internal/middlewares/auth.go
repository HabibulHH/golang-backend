package middlewares

import (
	"context"
	"events/internal/utils"
	"net/http"
	"strings"
)

func Authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		const prefix = "Bearer "

		if !strings.HasPrefix(authHeader, prefix) {
			utils.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		token := strings.TrimPrefix(authHeader, prefix)
		if token == "" {
			utils.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		userID, err := utils.VerifyJWT(token)
		if err != nil {
			utils.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		ctx := context.WithValue(r.Context(), "userID", userID)

		next(w, r.WithContext(ctx))
	}
}
