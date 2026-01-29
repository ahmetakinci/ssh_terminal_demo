package middleware

import (
	"github.com/rs/cors"
	"awesomeProject/config"
)

// SetupCORS CORS ayarlarını yapılandırır
func SetupCORS() *cors.Cors {
	return cors.New(cors.Options{
		AllowedOrigins: []string{
			config.AppConfig.Server.FrontendURL,
			"http://localhost:3000", // Development için
		},
		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
			"X-CSRF-Token",
		},
		ExposedHeaders: []string{
			"Link",
		},
		AllowCredentials: true,
		MaxAge:           300,
	})
}
