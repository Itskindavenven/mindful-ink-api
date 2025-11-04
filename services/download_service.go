package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"mindful-ink-api/config"
	"mindful-ink-api/models"
)

type DownloadService struct{}

func NewDownloadService() *DownloadService {
	return &DownloadService{}
}

// Generate token untuk file download
func (s *DownloadService) GenerateToken(orderID, productID uint, duration time.Duration) (string, error) {
	tokenBytes := make([]byte, 16)
	_, err := rand.Read(tokenBytes)
	if err != nil {
		return "", err
	}

	token := hex.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(duration)

	downloadToken := models.DownloadToken{
		OrderID:   orderID,
		ProductID: productID,
		Token:     token,
		ExpiresAt: expiresAt,
	}

	if err := config.DB.Create(&downloadToken).Error; err != nil {
		return "", err
	}

	return token, nil
}

// Verify token valid
func (s *DownloadService) VerifyToken(token string) (*models.DownloadToken, error) {
	var t models.DownloadToken
	if err := config.DB.Where("token = ?", token).First(&t).Error; err != nil {
		return nil, errors.New("token not found or invalid")
	}

	if time.Now().After(t.ExpiresAt) {
		return nil, errors.New("token expired")
	}

	return &t, nil
}
