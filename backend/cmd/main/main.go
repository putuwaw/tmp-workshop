package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/config"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/controller"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/repository"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/service"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/pkg/database"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/pkg/middleware"
)

func main() {
	// Load environment variables via Config struct
	cfg := config.LoadConfig()

	// Initialize Database
	ctx := context.Background()
	pool, err := database.NewPostgresPool(ctx, cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Run Migrations
	if err := database.RunMigrations(cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Layers
	transactionRepo := repository.NewTransactionRepository(pool)
	transactionService := service.NewTransactionService(transactionRepo)
	transactionCtrl := controller.NewTransactionController(transactionService)
	authCtrl := controller.NewAuthController(cfg.DefaultUserEmail, cfg.DefaultUserPass, cfg.JWTSecret)

	r := gin.Default()

	// Public Routes
	r.POST("/login", authCtrl.Login)
	r.POST("/refresh", authCtrl.Refresh)
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// Protected Routes
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/upload", transactionCtrl.UploadCSV)
		protected.GET("/transactions", transactionCtrl.GetTransactions)
		protected.GET("/visualization", transactionCtrl.GetVisualizationData)
	}

	port := cfg.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
