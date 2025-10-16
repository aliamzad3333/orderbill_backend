package main

import (
	"log"

	"github.com/aatapu/orderbill_backend/internal/config"
	"github.com/aatapu/orderbill_backend/internal/database"
	"github.com/aatapu/orderbill_backend/internal/handlers"
	"github.com/aatapu/orderbill_backend/internal/middleware"
	"github.com/aatapu/orderbill_backend/internal/repository"
	"github.com/aatapu/orderbill_backend/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set Gin mode
	gin.SetMode(cfg.Server.GinMode)

	// Connect to MongoDB
	db := database.ConnectDB(cfg)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db, cfg)

	// Initialize services
	userService := service.NewUserService(userRepo, cfg)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)

	// Setup Gin router
	router := gin.Default()

	// Add CORS middleware globally
	router.Use(middleware.CORS())

	// Group API routes
	api := router.Group("/api/v1")
	{
		// User routes with CORS
		users := api.Group("/users")
		{
			// Authentication endpoints
			users.POST("/register", userHandler.Register)
			users.POST("/login", userHandler.Login)
			users.POST("/logout", userHandler.Logout) // New logout endpoint
		}
	}

	// Start server
	serverAddr := ":" + cfg.Server.Port
	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := router.Run(serverAddr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
