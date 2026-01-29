package middleware

import (
	"context"
	"net/http"
	"strings"

	"awesomeProject/utils"
)

// AuthMiddleware JWT token doğrulama middleware'i
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Authorization header'ı al
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.RespondUnauthorized(w, "Authorization header required")
			return
		}

		// Bearer token formatını kontrol et
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.RespondUnauthorized(w, "Invalid authorization header format")
			return
		}

		tokenString := parts[1]

		// Token'ı doğrula
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			utils.RespondUnauthorized(w, "Invalid or expired token")
			return
		}

		// User ID'yi context'e ekle
		ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
		ctx = context.WithValue(ctx, "user_email", claims.Email)

		// İsteği context ile devam ettir
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
