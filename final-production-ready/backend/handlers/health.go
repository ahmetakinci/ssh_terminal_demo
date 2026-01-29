package handlers

import (
	"net/http"

	"awesomeProject/utils"
)

// HealthCheck API sağlık kontrolü endpoint'i
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	utils.RespondSuccess(w, "API is running", map[string]string{
		"status": "healthy",
		"version": "1.0.0",
	})
}
