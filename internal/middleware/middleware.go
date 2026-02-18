package middleware

import (
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
	"todo-app/internal/auth"
	"todo-app/internal/database"
	"todo-app/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()

	}
}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		c.Next()

		log.Printf(
			"[%s] %s | %d | %s | %s | %s",
			c.Request.Method,
			path,
			c.Writer.Status(),
			time.Since(start),
			c.ClientIP(),
			c.Errors.ByType(gin.ErrorTypePrivate).String(),
		)

	}
}

// rate limiter
type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type RateLimiterStore struct {
	visitors map[string]*visitor
	mu       sync.Mutex
}

func NewRateLimiterStore() *RateLimiterStore {
	store := &RateLimiterStore{
		visitors: make(map[string]*visitor),
	}
	// Clean up old visitors every minute
	go store.cleanupVisitors()
	return store
}

func (s *RateLimiterStore) getVisitor(ip string, r rate.Limit, b int) *rate.Limiter {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, exists := s.visitors[ip]
	if !exists {
		limiter := rate.NewLimiter(r, b)
		s.visitors[ip] = &visitor{limiter, time.Now()}
		return limiter
	}

	v.lastSeen = time.Now()
	return v.limiter
}

func (s *RateLimiterStore) cleanupVisitors() {
	for {
		time.Sleep(time.Minute)
		s.mu.Lock()
		for ip, v := range s.visitors {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(s.visitors, ip)
			}
		}
		s.mu.Unlock()
	}
}

// global rate limiter applied to all requests
func GlobalRateLimit(store *RateLimiterStore, requestsPerMinute int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := store.getVisitor(ip, rate.Every(time.Minute/time.Duration(requestsPerMinute)), requestsPerMinute)

		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, models.ErrorResponse{
				Error:   "Too many requests",
				Code:    http.StatusTooManyRequests,
				Details: "Rate limit exceeded. Please slow down.",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// Strict rate limiter - applied to sensitive routes (login/register)
func StrictRateLimit(store *RateLimiterStore, attemptsPerMinute int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		// Strict: only N attempts per minute
		limiter := store.getVisitor("strict:"+ip, rate.Every(time.Minute/time.Duration(attemptsPerMinute)), attemptsPerMinute)

		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, models.ErrorResponse{
				Error:   "Too many login attempts",
				Code:    http.StatusTooManyRequests,
				Details: "You have exceeded the login attempt limit. Please wait before trying again.",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// Auth middleware
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "Authorization header required",
				Code:  http.StatusUnauthorized,
			})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error:   "Invalid authorization format",
				Code:    http.StatusUnauthorized,
				Details: "Expected: Bearer <token>",
			})
			c.Abort()
			return
		}

		claims, err := auth.ValidateAccessToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error:   "Invalid or expired token",
				Code:    http.StatusUnauthorized,
				Details: err.Error(),
			})
			c.Abort()
			return
		}

		// Verify user still exists and is active
		var user models.User
		if err := database.DB.First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "User no longer exists",
				Code:  http.StatusUnauthorized,
			})
			c.Abort()
			return
		}

		if !user.IsActive {
			c.JSON(http.StatusForbidden, models.ErrorResponse{
				Error: "Account has been deactivated",
				Code:  http.StatusForbidden,
			})
			c.Abort()
			return
		}

		// Set user in context
		c.Set("user", user)
		c.Set("user_id", user.ID)
		c.Set("role", user.Role)
		c.Next()
	}
}

// role middleware - checks if user has required role(s) to access the route
func RequireRole(roles ...models.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "Unauthorized",
				Code:  http.StatusUnauthorized,
			})
			c.Abort()
			return
		}

		role := userRole.(models.Role)
		for _, allowedRole := range roles {
			if role == allowedRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, models.ErrorResponse{
			Error:   "Insufficient permissions",
			Code:    http.StatusForbidden,
			Details: "You don't have the required role to access this resource",
		})
		c.Abort()
	}
}
