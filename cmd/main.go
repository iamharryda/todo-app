package main

import (
	"log"
	"net/http"
	"todo-app/internal/config"
	"todo-app/internal/database"
	"todo-app/internal/handlers"
	"todo-app/internal/middleware"
	"todo-app/internal/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load config
	config.Load()

	// Connect to database
	database.Connect()
	database.Migrate()
	database.Seed()

	// Setup Gin
	router := gin.New()
	router.Use(gin.Recovery()) // Recover from panics

	// Global Middleware
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())

	// Rate limiter stores
	globalStore := middleware.NewRateLimiterStore()
	loginStore := middleware.NewRateLimiterStore()

	// Global rate limit (60 req/min)
	router.Use(middleware.GlobalRateLimit(globalStore, config.AppConfig.RateLimitRequests))

	// Health check (no auth, no rate limit)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"version": "1.0.0",
		})
	})

	//PUBLIC ROUTES
	authRoutes := router.Group("/auth")
	{
		// Strict rate limit on login/register (5 per min)
		authRoutes.POST("/register",
			middleware.StrictRateLimit(loginStore, config.AppConfig.LoginRateLimit),
			handlers.Register,
		)
		authRoutes.POST("/login",
			middleware.StrictRateLimit(loginStore, config.AppConfig.LoginRateLimit),
			handlers.Login,
		)
		authRoutes.POST("/refresh", handlers.RefreshToken)
	}

	//  PROTECTED ROUTES
	api := router.Group("/api")
	api.Use(middleware.AuthRequired())
	{
		// Profile
		api.GET("/profile", handlers.GetProfile)

		// Todo CRUD
		api.GET("/todos", handlers.GetTodos)
		api.GET("/todos/:id", handlers.GetTodo)
		api.POST("/todos", handlers.CreateTodo)
		api.PUT("/todos/:id", handlers.UpdateTodo)
		api.DELETE("/todos/:id", handlers.DeleteTodo)
	}

	// ADMIN ROUTES
	admin := router.Group("/admin")
	admin.Use(middleware.AuthRequired())
	admin.Use(middleware.RequireRole(models.RoleAdmin))
	{
		admin.GET("/users", handlers.GetAllUsers)
		admin.PATCH("/users/:id/status", handlers.ToggleUserStatus)
		admin.PATCH("/users/:id/promote", handlers.PromoteToAdmin)
	}

	// Start server
	log.Printf("Server starting on port %s", config.AppConfig.Port)
	err := router.Run(":" + config.AppConfig.Port)
	if err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
