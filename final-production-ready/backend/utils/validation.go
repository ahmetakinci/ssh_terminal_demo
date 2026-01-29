package utils

import (
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// ValidateEmail email formatını kontrol eder
func ValidateEmail(email string) bool {
	return emailRegex.MatchString(email)
}

// ValidatePassword şifre gereksinimlerini kontrol eder
func ValidatePassword(password string) (bool, string) {
	if len(password) < 8 {
		return false, "Password must be at least 8 characters long"
	}

	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	for _, char := range password {
		switch {
		case 'A' <= char && char <= 'Z':
			hasUpper = true
		case 'a' <= char && char <= 'z':
			hasLower = true
		case '0' <= char && char <= '9':
			hasNumber = true
		case char == '!' || char == '@' || char == '#' || char == '$' || char == '%' || 
			char == '^' || char == '&' || char == '*' || char == '(' || char == ')' || 
			char == '-' || char == '_' || char == '+' || char == '=' || char == '.' || 
			char == ',' || char == '?' || char == '/' || char == '\\' || char == '|':
			hasSpecial = true
		}
	}

	if !hasUpper {
		return false, "Password must contain at least one uppercase letter"
	}
	if !hasLower {
		return false, "Password must contain at least one lowercase letter"
	}
	if !hasNumber {
		return false, "Password must contain at least one number"
	}
	if !hasSpecial {
		return false, "Password must contain at least one special character (!@#$%^&*()-_+=.,?/\\|)"
	}

	return true, ""
}

// ValidateSSHConnection SSH bağlantı bilgilerini kontrol eder
func ValidateSSHConnection(name, host, username, authType string, port int) (bool, string) {
	if strings.TrimSpace(name) == "" {
		return false, "Connection name is required"
	}
	if strings.TrimSpace(host) == "" {
		return false, "Host is required"
	}
	if strings.TrimSpace(username) == "" {
		return false, "Username is required"
	}
	if port <= 0 || port > 65535 {
		return false, "Port must be between 1 and 65535"
	}
	if authType != "password" && authType != "key" {
		return false, "Auth type must be 'password' or 'key'"
	}
	return true, ""
}
