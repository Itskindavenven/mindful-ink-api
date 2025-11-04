package handlers

import (
	"net/http"
	"time"

	"mindful-ink-api/config"
	"mindful-ink-api/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

type AdminAuthHandler struct {
	secret string
}

func NewAdminAuthHandler(secret string) *AdminAuthHandler {
	return &AdminAuthHandler{secret: secret}
}

type adminLoginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// POST /api/v1/admin/login
func (h *AdminAuthHandler) Login(c *gin.Context) {
	var req adminLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var admin models.Admin
	if err := config.DB.Where("email = ?", req.Email).First(&admin).Error; err != nil {
		// jangan bocorkan apakah email ada atau tidak
		time.Sleep(2 * time.Second)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		time.Sleep(2 * time.Second)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	now := time.Now().Unix()
	admin.LastLoginAt = &now
	config.DB.Save(&admin)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  admin.ID,
		"role": admin.Role,
		"exp":  time.Now().Add(30 * time.Minute).Unix(),
		"aud":  "mindfulink-admin",
		"iss":  "mindfulink-api",
	})
	tokenStr, err := token.SignedString([]byte(h.secret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sign token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": tokenStr,
		"admin": gin.H{
			"id":    admin.ID,
			"email": admin.Email,
			"role":  admin.Role,
		},
	})
}

// GET /api/v1/admin/me
func (h *AdminAuthHandler) Me(c *gin.Context) {
	uid := c.GetUint("user_id")
	var admin models.Admin
	if err := config.DB.First(&admin, uid).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":    admin.ID,
		"email": admin.Email,
		"role":  admin.Role,
	})
}
