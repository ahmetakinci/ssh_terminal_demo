package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"awesomeProject/config"
	"awesomeProject/models"
	"awesomeProject/services"
	"awesomeProject/utils"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var googleOAuthConfig *oauth2.Config

// InitGoogleOAuth Google OAuth yapılandırmasını başlatır
func InitGoogleOAuth() {
	googleOAuthConfig = &oauth2.Config{
		ClientID:     config.AppConfig.Google.ClientID,
		ClientSecret: config.AppConfig.Google.ClientSecret,
		RedirectURL:  config.AppConfig.Google.RedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}
}

// Register kullanıcı kayıt handler'ı
func Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest

	// Request body'yi parse et
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondBadRequest(w, "Invalid request body")
		return
	}

	// Validasyonlar
	if req.Email == "" || req.Password == "" || req.Name == "" {
		utils.RespondBadRequest(w, "Email, password and name are required")
		return
	}

	// Kullanıcıyı kaydet
	user, err := services.RegisterUser(req.Email, req.Password, req.Name)
	if err != nil {
		if err.Error() == "email already registered" {
			utils.RespondError(w, http.StatusConflict, err.Error())
			return
		}
		log.Printf("Registration error: %v", err)
		utils.RespondInternalError(w, "Failed to register user")
		return
	}

	// JWT token oluştur
	token, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		log.Printf("Token generation error: %v", err)
		utils.RespondInternalError(w, "Failed to generate token")
		return
	}

	// Refresh token oluştur
	refreshToken, err := utils.GenerateRefreshToken(user.ID, user.Email)
	if err != nil {
		log.Printf("Refresh token generation error: %v", err)
		utils.RespondInternalError(w, "Failed to generate refresh token")
		return
	}

	// Response oluştur
	response := models.AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         *user,
	}

	utils.RespondCreated(w, "User registered successfully", response)
}

// Login kullanıcı giriş handler'ı
func Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest

	// Request body'yi parse et
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondBadRequest(w, "Invalid request body")
		return
	}

	// Validasyonlar
	if req.Email == "" || req.Password == "" {
		utils.RespondBadRequest(w, "Email and password are required")
		return
	}

	// Kullanıcı girişi
	user, err := services.LoginUser(req.Email, req.Password)
	if err != nil {
		utils.RespondUnauthorized(w, err.Error())
		return
	}

	// JWT token oluştur
	token, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		log.Printf("Token generation error: %v", err)
		utils.RespondInternalError(w, "Failed to generate token")
		return
	}

	// Refresh token oluştur
	refreshToken, err := utils.GenerateRefreshToken(user.ID, user.Email)
	if err != nil {
		log.Printf("Refresh token generation error: %v", err)
		utils.RespondInternalError(w, "Failed to generate refresh token")
		return
	}

	// Response oluştur
	response := models.AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         *user,
	}

	utils.RespondSuccess(w, "Login successful", response)
}

// GoogleLogin Google OAuth başlatır
func GoogleLogin(w http.ResponseWriter, r *http.Request) {
	if googleOAuthConfig == nil {
		utils.RespondInternalError(w, "Google OAuth not configured")
		return
	}

	// OAuth URL'ini oluştur
	url := googleOAuthConfig.AuthCodeURL("state", oauth2.AccessTypeOffline)

	// Redirect yap
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// GoogleCallback Google OAuth callback handler'ı
func GoogleCallback(w http.ResponseWriter, r *http.Request) {
	if googleOAuthConfig == nil {
		utils.RespondInternalError(w, "Google OAuth not configured")
		return
	}

	// Authorization code'u al
	code := r.URL.Query().Get("code")
	if code == "" {
		utils.RespondBadRequest(w, "Authorization code not found")
		return
	}

	// Token al
	token, err := googleOAuthConfig.Exchange(r.Context(), code)
	if err != nil {
		log.Printf("Token exchange error: %v", err)
		utils.RespondInternalError(w, "Failed to exchange token")
		return
	}

	// HTTP client oluştur
	client := googleOAuthConfig.Client(r.Context(), token)

	// Kullanıcı bilgilerini al
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		log.Printf("Failed to get user info: %v", err)
		utils.RespondInternalError(w, "Failed to get user info")
		return
	}
	defer resp.Body.Close()

	// Response'u parse et
	var userInfo struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		log.Printf("Failed to decode user info: %v", err)
		utils.RespondInternalError(w, "Failed to decode user info")
		return
	}

	// Kullanıcıyı veritabanında bul veya oluştur
	user, err := services.GetOrCreateGoogleUser(userInfo.ID, userInfo.Email, userInfo.Name, userInfo.Picture)
	if err != nil {
		log.Printf("Get or create user error: %v", err)
		utils.RespondInternalError(w, "Failed to process user")
		return
	}

	// JWT token oluştur
	jwtToken, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		log.Printf("Token generation error: %v", err)
		utils.RespondInternalError(w, "Failed to generate token")
		return
	}

	// Refresh token oluştur
	refreshToken, err := utils.GenerateRefreshToken(user.ID, user.Email)
	if err != nil {
		log.Printf("Refresh token generation error: %v", err)
		utils.RespondInternalError(w, "Failed to generate refresh token")
		return
	}

	// Frontend'e token ile redirect yap
	redirectURL := config.AppConfig.Server.FrontendURL + "/auth/callback?token=" + jwtToken + "&refresh_token=" + refreshToken
	http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
}

// GetCurrentUser mevcut kullanıcı bilgilerini döner (auth middleware'den sonra)
func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	// Context'ten user ID'yi al (AuthMiddleware tarafından set edilmiş)
	userID := r.Context().Value("user_id").(int)

	// Kullanıcıyı getir
	user, err := services.GetUserByID(userID)
	if err != nil {
		utils.RespondNotFound(w, "User not found")
		return
	}

	utils.RespondSuccess(w, "User retrieved successfully", user)
}
