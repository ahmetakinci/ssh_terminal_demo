package routes

import (
	"awesomeProject/handlers"
	"awesomeProject/middleware"
	"github.com/gorilla/mux"
)

// SetupRoutes tüm route'ları yapılandırır
func SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	// Middleware'ler
	router.Use(middleware.LoggingMiddleware)

	// API router
	api := router.PathPrefix("/api").Subrouter()

	// Health check endpoint
	api.HandleFunc("/health", handlers.HealthCheck).Methods("GET")

	// Auth routes (Public)
	authRouter := api.PathPrefix("/auth").Subrouter()
	authRouter.HandleFunc("/register", handlers.Register).Methods("POST")
	authRouter.HandleFunc("/login", handlers.Login).Methods("POST")
	authRouter.HandleFunc("/google", handlers.GoogleLogin).Methods("GET")
	authRouter.HandleFunc("/google/callback", handlers.GoogleCallback).Methods("GET")

	// Protected auth routes
	protectedAuthRouter := authRouter.PathPrefix("").Subrouter()
	protectedAuthRouter.Use(middleware.AuthMiddleware)
	protectedAuthRouter.HandleFunc("/me", handlers.GetCurrentUser).Methods("GET")

	// SSH routes (Protected)
	sshRouter := api.PathPrefix("/ssh").Subrouter()
	sshRouter.Use(middleware.AuthMiddleware)
	sshRouter.HandleFunc("/connections", handlers.CreateSSHConnection).Methods("POST")
	sshRouter.HandleFunc("/connections", handlers.GetSSHConnections).Methods("GET")
	sshRouter.HandleFunc("/connections/{id}", handlers.GetSSHConnection).Methods("GET")
	sshRouter.HandleFunc("/connections/{id}", handlers.UpdateSSHConnection).Methods("PUT")
	sshRouter.HandleFunc("/connections/{id}", handlers.DeleteSSHConnection).Methods("DELETE")

	// WebSocket route (Protected)
	wsRouter := api.PathPrefix("/ws").Subrouter()
	wsRouter.Use(middleware.AuthMiddleware)
	wsRouter.HandleFunc("/terminal/{connectionId}", handlers.HandleWebSocket)

	return router
}
