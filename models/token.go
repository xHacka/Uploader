package models

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// GetUploadToken retrieves the current upload token
func GetUploadToken() (string, error) {
	var token string
	query := `SELECT value FROM config WHERE key = 'upload_token'`
	err := DB.QueryRow(query).Scan(&token)
	if err != nil {
		return "", err
	}
	return token, nil
}

// SetUploadToken sets a new upload token
func SetUploadToken(token string) error {
	query := `UPDATE config SET value = ?, updated_at = ? WHERE key = 'upload_token'`
	_, err := DB.Exec(query, token, time.Now())
	return err
}

// GenerateUploadToken generates a new random token
func GenerateUploadToken() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// ValidateUploadToken checks if the provided token matches
func ValidateUploadToken(providedToken string) (bool, error) {
	storedToken, err := GetUploadToken()
	if err != nil {
		return false, err
	}

	// If no token is set, allow all uploads
	if storedToken == "" {
		return true, nil
	}

	return providedToken == storedToken, nil
}
