package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"awesomeProject/models"
	"awesomeProject/services"
	"awesomeProject/utils"
)

// CreateSSHConnection yeni SSH bağlantısı oluşturur
func CreateSSHConnection(w http.ResponseWriter, r *http.Request) {
	// User ID'yi context'ten al
	userID := r.Context().Value("user_id").(int)

	var req models.CreateSSHConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondBadRequest(w, "Invalid request body")
		return
	}

	// SSH bağlantısını oluştur
	connection, err := services.CreateSSHConnection(userID, req)
	if err != nil {
		utils.RespondBadRequest(w, err.Error())
		return
	}

	utils.RespondCreated(w, "SSH connection created successfully", connection)
}

// GetSSHConnections kullanıcının tüm SSH bağlantılarını getirir
func GetSSHConnections(w http.ResponseWriter, r *http.Request) {
	// User ID'yi context'ten al
	userID := r.Context().Value("user_id").(int)

	// Bağlantıları getir
	connections, err := services.GetSSHConnections(userID)
	if err != nil {
		utils.RespondInternalError(w, "Failed to fetch connections")
		return
	}

	// Boş array döndür (null değil)
	if connections == nil {
		connections = []models.SSHConnection{}
	}

	utils.RespondSuccess(w, "Connections retrieved successfully", connections)
}

// GetSSHConnection tek bir SSH bağlantısını getirir
func GetSSHConnection(w http.ResponseWriter, r *http.Request) {
	// User ID'yi context'ten al
	userID := r.Context().Value("user_id").(int)

	// Connection ID'yi URL'den al
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		utils.RespondBadRequest(w, "Invalid connection ID")
		return
	}

	// Bağlantıyı getir
	connection, err := services.GetSSHConnectionByID(connectionID, userID)
	if err != nil {
		utils.RespondNotFound(w, err.Error())
		return
	}

	utils.RespondSuccess(w, "Connection retrieved successfully", connection)
}

// UpdateSSHConnection SSH bağlantısını günceller
func UpdateSSHConnection(w http.ResponseWriter, r *http.Request) {
	// User ID'yi context'ten al
	userID := r.Context().Value("user_id").(int)

	// Connection ID'yi URL'den al
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		utils.RespondBadRequest(w, "Invalid connection ID")
		return
	}

	var req models.UpdateSSHConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondBadRequest(w, "Invalid request body")
		return
	}

	// Bağlantıyı güncelle
	connection, err := services.UpdateSSHConnection(connectionID, userID, req)
	if err != nil {
		utils.RespondBadRequest(w, err.Error())
		return
	}

	utils.RespondSuccess(w, "Connection updated successfully", connection)
}

// DeleteSSHConnection SSH bağlantısını siler
func DeleteSSHConnection(w http.ResponseWriter, r *http.Request) {
	// User ID'yi context'ten al
	userID := r.Context().Value("user_id").(int)

	// Connection ID'yi URL'den al
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		utils.RespondBadRequest(w, "Invalid connection ID")
		return
	}

	// Bağlantıyı sil
	err = services.DeleteSSHConnection(connectionID, userID)
	if err != nil {
		utils.RespondNotFound(w, err.Error())
		return
	}

	utils.RespondSuccess(w, "Connection deleted successfully", nil)
}
