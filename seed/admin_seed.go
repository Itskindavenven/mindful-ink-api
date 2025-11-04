package main

import (
	"log"
	"time"

	"mindful-ink-api/config"
	"mindful-ink-api/models"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := config.ConnectDatabase(); err != nil {
		log.Fatal(err)
	}

	pass, _ := bcrypt.GenerateFromPassword([]byte("Admin123!"), bcrypt.DefaultCost)
	now := time.Now().Unix()

	admin := models.Admin{
		Email:        "admin@mindful.local",
		PasswordHash: string(pass),
		Role:         "superadmin",
		LastLoginAt:  &now,
	}

	if err := config.DB.Create(&admin).Error; err != nil {
		log.Fatal(err)
	}

	log.Println("✅ Admin created:", admin.Email)
}
