package services

import (
	"database/sql"
	"errors"
	"time"

	"awesomeProject/database"
	"awesomeProject/models"
	"awesomeProject/utils"
)

// SSHConnectionInfo terminal için gerekli bağlantı bilgileri
type SSHConnectionInfo struct {
	ID       int
	Host     string
	Port     int
	Username string
	AuthType string
}

// CreateSSHConnection yeni SSH bağlantısı oluşturur
func CreateSSHConnection(userID int, req models.CreateSSHConnectionRequest) (*models.SSHConnection, error) {
	// Validasyon
	if valid, msg := utils.ValidateSSHConnection(req.Name, req.Host, req.Username, req.AuthType, req.Port); !valid {
		return nil, errors.New(msg)
	}

	// Port default değer
	if req.Port == 0 {
		req.Port = 22
	}

	// Auth type validasyonu
	if req.AuthType != "password" && req.AuthType != "key" {
		return nil, errors.New("auth_type must be 'password' or 'key'")
	}

	// Password veya key kontrolü
	if req.AuthType == "password" && req.Password == "" {
		return nil, errors.New("password is required for password authentication")
	}
	if req.AuthType == "key" && req.PrivateKey == "" {
		return nil, errors.New("private_key is required for key authentication")
	}

	var passwordEncrypted, privateKeyEncrypted string
	var err error

	// Şifreleme
	if req.AuthType == "password" {
		passwordEncrypted, err = EncryptData(req.Password)
		if err != nil {
			return nil, errors.New("failed to encrypt password")
		}
	} else {
		privateKeyEncrypted, err = EncryptData(req.PrivateKey)
		if err != nil {
			return nil, errors.New("failed to encrypt private key")
		}
	}

	// Veritabanına kaydet
	result, err := database.DB.Exec(
		`INSERT INTO ssh_connections 
		(user_id, name, host, port, username, auth_type, password_encrypted, private_key_encrypted, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, req.Name, req.Host, req.Port, req.Username, req.AuthType,
		passwordEncrypted, privateKeyEncrypted, time.Now(), time.Now(),
	)
	if err != nil {
		return nil, err
	}

	connectionID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	connection := &models.SSHConnection{
		ID:        int(connectionID),
		UserID:    userID,
		Name:      req.Name,
		Host:      req.Host,
		Port:      req.Port,
		Username:  req.Username,
		AuthType:  req.AuthType,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return connection, nil
}

// GetSSHConnections kullanıcının tüm SSH bağlantılarını getirir
func GetSSHConnections(userID int) ([]models.SSHConnection, error) {
	rows, err := database.DB.Query(
		`SELECT id, user_id, name, host, port, username, auth_type, created_at, updated_at 
		FROM ssh_connections 
		WHERE user_id = ? 
		ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var connections []models.SSHConnection
	for rows.Next() {
		var conn models.SSHConnection
		err := rows.Scan(
			&conn.ID, &conn.UserID, &conn.Name, &conn.Host, &conn.Port,
			&conn.Username, &conn.AuthType, &conn.CreatedAt, &conn.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		connections = append(connections, conn)
	}

	return connections, nil
}

// GetSSHConnectionByID ID ile SSH bağlantısı getirir
func GetSSHConnectionByID(connectionID, userID int) (*models.SSHConnection, error) {
	var conn models.SSHConnection

	err := database.DB.QueryRow(
		`SELECT id, user_id, name, host, port, username, auth_type, created_at, updated_at 
		FROM ssh_connections 
		WHERE id = ? AND user_id = ?`,
		connectionID, userID,
	).Scan(
		&conn.ID, &conn.UserID, &conn.Name, &conn.Host, &conn.Port,
		&conn.Username, &conn.AuthType, &conn.CreatedAt, &conn.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("connection not found")
		}
		return nil, err
	}

	return &conn, nil
}

// GetSSHConnectionCredentials bağlantı bilgilerini şifre/key ile getirir (terminal için)
func GetSSHConnectionCredentials(connectionID, userID int) (*SSHConnectionInfo, string, error) {
	var connInfo SSHConnectionInfo
	var authType string
	var passwordEncrypted, privateKeyEncrypted sql.NullString

	err := database.DB.QueryRow(
		`SELECT id, host, port, username, auth_type, 
		password_encrypted, private_key_encrypted 
		FROM ssh_connections 
		WHERE id = ? AND user_id = ?`,
		connectionID, userID,
	).Scan(
		&connInfo.ID, &connInfo.Host, &connInfo.Port,
		&connInfo.Username, &authType, &passwordEncrypted, &privateKeyEncrypted,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", errors.New("connection not found")
		}
		return nil, "", err
	}

	connInfo.AuthType = authType

	// Şifreyi/key'i çöz
	var credential string
	if authType == "password" && passwordEncrypted.Valid {
		credential, err = DecryptData(passwordEncrypted.String)
		if err != nil {
			return nil, "", errors.New("failed to decrypt password")
		}
	} else if authType == "key" && privateKeyEncrypted.Valid {
		credential, err = DecryptData(privateKeyEncrypted.String)
		if err != nil {
			return nil, "", errors.New("failed to decrypt private key")
		}
	}

	return &connInfo, credential, nil
}

// UpdateSSHConnection SSH bağlantısını günceller
func UpdateSSHConnection(connectionID, userID int, req models.UpdateSSHConnectionRequest) (*models.SSHConnection, error) {
	// Önce bağlantının var olduğunu ve kullanıcıya ait olduğunu kontrol et
	existingConn, err := GetSSHConnectionByID(connectionID, userID)
	if err != nil {
		return nil, err
	}

	// Update edilecek alanları hazırla
	if req.Name != "" {
		existingConn.Name = req.Name
	}
	if req.Host != "" {
		existingConn.Host = req.Host
	}
	if req.Port > 0 {
		existingConn.Port = req.Port
	}
	if req.Username != "" {
		existingConn.Username = req.Username
	}
	if req.AuthType != "" {
		existingConn.AuthType = req.AuthType
	}

	// Şifre/key güncellemesi
	var passwordEncrypted, privateKeyEncrypted sql.NullString

	if req.Password != "" {
		encrypted, err := EncryptData(req.Password)
		if err != nil {
			return nil, errors.New("failed to encrypt password")
		}
		passwordEncrypted = sql.NullString{String: encrypted, Valid: true}
	}

	if req.PrivateKey != "" {
		encrypted, err := EncryptData(req.PrivateKey)
		if err != nil {
			return nil, errors.New("failed to encrypt private key")
		}
		privateKeyEncrypted = sql.NullString{String: encrypted, Valid: true}
	}

	// Database güncelle
	_, err = database.DB.Exec(
		`UPDATE ssh_connections 
		SET name = ?, host = ?, port = ?, username = ?, auth_type = ?, 
		password_encrypted = COALESCE(?, password_encrypted), 
		private_key_encrypted = COALESCE(?, private_key_encrypted),
		updated_at = ?
		WHERE id = ? AND user_id = ?`,
		existingConn.Name, existingConn.Host, existingConn.Port, existingConn.Username,
		existingConn.AuthType, passwordEncrypted, privateKeyEncrypted, time.Now(),
		connectionID, userID,
	)

	if err != nil {
		return nil, err
	}

	existingConn.UpdatedAt = time.Now()
	return existingConn, nil
}

// DeleteSSHConnection SSH bağlantısını siler
func DeleteSSHConnection(connectionID, userID int) error {
	result, err := database.DB.Exec(
		`DELETE FROM ssh_connections WHERE id = ? AND user_id = ?`,
		connectionID, userID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("connection not found")
	}

	return nil
}
