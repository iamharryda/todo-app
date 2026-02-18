package handlers

import (
	"net/http"
	"time"
	"todo-app/internal/auth"
	"todo-app/internal/database"
	"todo-app/internal/models"

	"github.com/gin-gonic/gin"
)

// Register - POST /auth/register
func Register(c *gin.Context) {
	var req models.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request body",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	// Check if username or email already exists
	var existing models.User
	result := database.DB.Where("username = ? OR email = ?", req.UserName, req.Email).First(&existing)
	if result.Error == nil {
		c.JSON(http.StatusConflict, models.ErrorResponse{
			Error: "Username or email already exists",
			Code:  http.StatusConflict,
		})
		return
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to process password",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Create user
	user := models.User{
		UserName: req.UserName,
		Email:    req.Email,
		Password: hashedPassword,
		Role:     models.RoleUser, // Default role
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to create user",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Generate token pair
	tokens, err := auth.GenerateTokenPair(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to generate tokens",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusCreated, models.AuthResponse{
		TokenPair: tokens,
		User:      user,
	})
}

// Login - POST /auth/login
func Login(c *gin.Context) {
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request body",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	// Find user - always return same error to prevent user enumeration
	var user models.User
	if err := database.DB.Where("username = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error: "Invalid credentials",
			Code:  http.StatusUnauthorized,
		})
		return
	}

	// Check password
	if !auth.CheckPassword(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error: "Invalid credentials",
			Code:  http.StatusUnauthorized,
		})
		return
	}

	// Check if account is active
	if !user.IsActive {
		c.JSON(http.StatusForbidden, models.ErrorResponse{
			Error: "Account has been deactivated",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Update last login
	now := time.Now()
	database.DB.Model(&user).Update("last_login", now)
	user.LastLogin = &now

	// Generate token pair
	tokens, err := auth.GenerateTokenPair(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to generate tokens",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, models.AuthResponse{
		TokenPair: tokens,
		User:      user,
	})
}

// RefreshToken - POST /auth/refresh
func RefreshToken(c *gin.Context) {
	var req models.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request body",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	// Validate refresh token
	claims, err := auth.ValidateRefreshToken(req.Token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error:   "Invalid or expired refresh token",
			Code:    http.StatusUnauthorized,
			Details: err.Error(),
		})
		return
	}

	// Get user from DB
	var user models.User
	if err := database.DB.First(&user, claims.UserID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error: "User not found",
			Code:  http.StatusUnauthorized,
		})
		return
	}

	// Generate new token pair
	tokens, err := auth.GenerateTokenPair(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to generate tokens",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tokens": tokens,
	})
}

// GetProfile - GET /auth/profile
func GetProfile(c *gin.Context) {
	user, _ := c.Get("user")
	c.JSON(http.StatusOK, user)
}
