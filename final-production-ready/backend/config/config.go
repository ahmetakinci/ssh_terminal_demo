package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Google   GoogleOAuthConfig
	Security SecurityConfig
}

type ServerConfig struct {
	Port        string
	Environment string
	FrontendURL string
}

type DatabaseConfig struct {
	Path string
}

type JWTConfig struct {
	Secret                string
	Expiration            time.Duration
	RefreshTokenExpiration time.Duration
}

type GoogleOAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type SecurityConfig struct {
	EncryptionKey string
}

var AppConfig *Config

// LoadConfig yükler environment değişkenlerini ve config'i oluşturur
func LoadConfig() *Config {
	// .env dosyasını yükle (production'da environment variables kullanılacak)
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	config := &Config{
		Server: ServerConfig{
			Port:        getEnv("PORT", "8080"),
			Environment: getEnv("ENVIRONMENT", "development"),
			FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),
		},
		Database: DatabaseConfig{
			Path: getEnv("DB_PATH", "./data/ssh_terminal.db"),
		},
		JWT: JWTConfig{
			Secret:                getEnv("JWT_SECRET", "your-super-secret-jwt-key"),
			Expiration:            parseDuration(getEnv("JWT_EXPIRATION", "24h")),
			RefreshTokenExpiration: parseDuration(getEnv("REFRESH_TOKEN_EXPIRATION", "168h")),
		},
		Google: GoogleOAuthConfig{
			ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
			ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
			RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/auth/google/callback"),
		},
		Security: SecurityConfig{
			EncryptionKey: getEnv("ENCRYPTION_KEY", ""),
		},
	}

	AppConfig = config
	return config
}

// getEnv helper function to get environment variable with default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// parseDuration helper function to parse duration string
func parseDuration(s string) time.Duration {
	duration, err := time.ParseDuration(s)
	if err != nil {
		log.Printf("Error parsing duration %s: %v, using default 24h", s, err)
		return 24 * time.Hour
	}
	return duration
}
