package handlers

import (
	"mindful-ink-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TestEmailRequest struct {
	To      string  `json:"to" binding:"required,email"`
	Product string  `json:"product" binding:"required"`
	Amount  float64 `json:"amount" binding:"required"`
}

type TestHandler struct{}

func NewTestHandler() *TestHandler {
	return &TestHandler{}
}

// POST /api/v1/test/email
func (h *TestHandler) SendTestEmail(c *gin.Context) {
	var req TestEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	emailService := services.NewEmailService()

	// Dummy link sementara
	downloadLink := "https://mindfulink.com/download/testtoken"

	err := emailService.SendPurchaseEmail(req.To, req.Product, req.Amount, downloadLink)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "email sent successfully",
		"to":      req.To,
	})
}
