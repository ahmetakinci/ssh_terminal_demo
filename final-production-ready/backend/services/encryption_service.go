package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"

	"awesomeProject/config"
)

// EncryptData veriyi AES-256 ile şifreler
func EncryptData(plaintext string) (string, error) {
	key := []byte(config.AppConfig.Security.EncryptionKey)

	// Key uzunluğu kontrolü (32 bytes = 256 bits)
	if len(key) != 32 {
		return "", errors.New("encryption key must be 32 bytes long")
	}

	// AES cipher oluştur
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// Plaintext'i byte array'e çevir
	plaintextBytes := []byte(plaintext)

	// GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Nonce oluştur
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Şifrele (nonce + ciphertext)
	ciphertext := gcm.Seal(nonce, nonce, plaintextBytes, nil)

	// Base64 encode
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptData şifrelenmiş veriyi çözer
func DecryptData(ciphertext string) (string, error) {
	key := []byte(config.AppConfig.Security.EncryptionKey)

	// Key uzunluğu kontrolü
	if len(key) != 32 {
		return "", errors.New("encryption key must be 32 bytes long")
	}

	// Base64 decode
	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	// AES cipher oluştur
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Nonce size kontrolü
	nonceSize := gcm.NonceSize()
	if len(ciphertextBytes) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	// Nonce ve ciphertext'i ayır
	nonce, ciphertextBytes := ciphertextBytes[:nonceSize], ciphertextBytes[nonceSize:]

	// Deşifrele
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
