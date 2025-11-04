package main

import (
	"log"
	"os"

	"mindful-ink-api/config"
	"mindful-ink-api/handlers"
	"mindful-ink-api/middleware"
	"mindful-ink-api/models"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	dir, _ := os.Getwd()
	log.Println("📂 Current working directory:", dir)

	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  Warning: .env file not found, using system environment")
	}
	// 1️⃣ Koneksi database
	if err := config.ConnectDatabase(); err != nil {
		log.Fatal(err)
	}

	// 2️⃣ Auto migrate semua model
	if err := config.DB.AutoMigrate(
		&models.Admin{},
		&models.Product{},
		&models.Page{},
		&models.Order{},
		&models.OrderItem{},
		&models.WebhookLog{},
	); err != nil {
		log.Fatal("❌ Migration failed:", err)
	}

	// 3️⃣ Setup router
	r := gin.Default()

	secret := os.Getenv("JWT_SECRET")

	// 4️⃣ Inisialisasi handler
	adminAuth := handlers.NewAdminAuthHandler(secret)
	productHandler := handlers.NewProductHandler()
	paymentHandler := handlers.NewPaymentHandler()

	api := r.Group("/api/v1")

	testHandler := handlers.NewTestHandler()

	api.POST("/test/email", testHandler.SendTestEmail)

	// 🧩 ADMIN AUTH
	admin := api.Group("/admin")
	{
		admin.POST("/login", adminAuth.Login)
		admin.GET("/me", middleware.JWTAuthAdmin(), adminAuth.Me)
	}

	// 🧱 PRODUCT CRUD (Protected)
	products := api.Group("/products")
	products.Use(middleware.JWTAuthAdmin())
	{
		products.POST("", productHandler.Create)
		products.GET("", productHandler.List)
		products.GET("/:id", productHandler.GetByID)
		products.PUT("/:id", productHandler.Update)
		products.DELETE("/:id", productHandler.Delete)
	}

	// 💳 PAYPAL PAYMENT (Public endpoint)
	payments := api.Group("/payment")
	{
		payments.POST("/create", paymentHandler.CreatePayment)
		payments.POST("/webhook", paymentHandler.Webhook)
		payments.POST("/capture/:orderID", paymentHandler.CapturePayment)
	}

	downloadHandler := handlers.NewDownloadHandler()
	api.GET("/download/:token", downloadHandler.DownloadFile)

	// 5️⃣ Run server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("✅ Database connected & migrated")
	log.Println("🚀 Mindful Ink API running at http://localhost:" + port)
	r.Run(":" + port)
}
