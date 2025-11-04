package handlers

import (
	"fmt"
	"net/http"

	"mindful-ink-api/config"
	"mindful-ink-api/models"
	"mindful-ink-api/services"

	"github.com/gin-gonic/gin"
)

type DownloadHandler struct {
	service *services.DownloadService
}

func NewDownloadHandler() *DownloadHandler {
	return &DownloadHandler{service: services.NewDownloadService()}
}

// GET /api/v1/download/:token
func (h *DownloadHandler) DownloadFile(c *gin.Context) {
	token := c.Param("token")

	validToken, err := h.service.VerifyToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var product models.Product
	if err := config.DB.First(&product, validToken.ProductID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	// sementara, local file path dummy (nanti ganti Supabase signed URL)
	filePath := fmt.Sprintf("./storage/%d-%s", product.ID, "file.pdf")

	c.JSON(http.StatusOK, gin.H{
		"message": "token valid",
		"file":    filePath,
	})
}
