package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	// Server
	Port string

	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// JWT
	JWTSecret        string
	JWTRefreshSecret string
	JWTExpiry        int // minutes
	JWTRefreshExpiry int // days

	// Rate Limiting
	RateLimitRequests int // requests per minute
	LoginRateLimit    int // login attempts per minute
}

var AppConfig Config

func Load() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	AppConfig = Config{
		// Server
		Port: getEnv("PORT", "8080"),

		// Database
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "admin"),
		DBPassword: getEnv("DB_PASSWORD", "admin"),
		DBName:     getEnv("DB_NAME", "tododb"),

		// JWT
		JWTSecret:        getEnv("JWT_SECRET", "hobby-project"),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", "hobby-project-refresh"),
		JWTExpiry:        getEnvInt("JWT_EXPIRY_MINUTES", 15),
		JWTRefreshExpiry: getEnvInt("JWT_REFRESH_EXPIRY_DAYS", 7),

		// Rate Limiting
		RateLimitRequests: getEnvInt("RATE_LIMIT_REQUESTS", 60),
		LoginRateLimit:    getEnvInt("LOGIN_RATE_LIMIT", 5),
	}

	log.Println("Configuration loaded successfully")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
