package services

import (
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"awesomeProject/database"
	"awesomeProject/models"
	"awesomeProject/utils"
)

// RegisterUser yeni kullanıcı kaydı yapar
func RegisterUser(email, password, name string) (*models.User, error) {
	// Email validasyonu
	if !utils.ValidateEmail(email) {
		return nil, errors.New("invalid email format")
	}

	// Şifre validasyonu
	if valid, msg := utils.ValidatePassword(password); !valid {
		return nil, errors.New(msg)
	}

	// Email'in zaten kullanılıp kullanılmadığını kontrol et
	var exists bool
	err := database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)", email).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("email already registered")
	}

	// Şifreyi hashle
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Kullanıcıyı veritabanına kaydet
	result, err := database.DB.Exec(
		"INSERT INTO users (email, password_hash, name, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		email, string(hashedPassword), name, time.Now(), time.Now(),
	)
	if err != nil {
		return nil, err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	// Kullanıcı bilgilerini oluştur
	user := &models.User{
		ID:        int(userID),
		Email:     email,
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return user, nil
}

// LoginUser kullanıcı girişi yapar
func LoginUser(email, password string) (*models.User, error) {
	var user models.User
	var passwordHash string

	// Kullanıcıyı email ile bul
	err := database.DB.QueryRow(
		"SELECT id, email, password_hash, name, created_at, updated_at FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Email, &passwordHash, &user.Name, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	// Şifreyi kontrol et
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	return &user, nil
}

// GetUserByID ID ile kullanıcı getirir
func GetUserByID(userID int) (*models.User, error) {
	var user models.User

	err := database.DB.QueryRow(
		"SELECT id, email, name, created_at, updated_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// GetOrCreateGoogleUser Google OAuth ile kullanıcı getirir veya oluşturur
func GetOrCreateGoogleUser(googleID, email, name, picture string) (*models.User, error) {
	var user models.User

	// Google ID ile kullanıcıyı bul
	err := database.DB.QueryRow(
		"SELECT id, email, google_id, name, picture, created_at, updated_at FROM users WHERE google_id = ?",
		googleID,
	).Scan(&user.ID, &user.Email, &user.GoogleID, &user.Name, &user.Picture, &user.CreatedAt, &user.UpdatedAt)

	if err == nil {
		// Kullanıcı bulundu
		return &user, nil
	}

	if err != sql.ErrNoRows {
		// Başka bir hata oluştu
		return nil, err
	}

	// Kullanıcı bulunamadı, yeni kullanıcı oluştur
	result, err := database.DB.Exec(
		"INSERT INTO users (email, google_id, name, picture, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		email, googleID, name, picture, time.Now(), time.Now(),
	)
	if err != nil {
		return nil, err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	user = models.User{
		ID:        int(userID),
		Email:     email,
		GoogleID:  &googleID,
		Name:      name,
		Picture:   picture,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return &user, nil
}
