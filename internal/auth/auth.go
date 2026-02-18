package auth

import (
	"errors"
	"strconv"
	"time"
	"todo-app/internal/config"
	"todo-app/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	UserID   int         `json:"user_id"`
	UserName string      `json:"user_name"`
	Role     models.Role `json:"role"`
	Type     string      `json:"type"` // "access" or "refresh"
	jwt.RegisteredClaims
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func GenerateTokenPair(user models.User) (models.TokenPair, error) {
	cfg := config.AppConfig

	accessToken, err := generateToken(user, "access",
		time.Duration(cfg.JWTExpiry)*time.Minute, []byte(cfg.JWTSecret),
	)
	if err != nil {
		return models.TokenPair{}, err
	}

	refreshToken, err := generateToken(user, "refresh",
		time.Duration(cfg.JWTRefreshExpiry)*time.Minute, []byte(cfg.JWTRefreshSecret),
	)
	if err != nil {
		return models.TokenPair{}, err
	}

	return models.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    cfg.JWTExpiry * 60, // Convert to seconds
		TokenType:    "Bearer",
	}, nil
}

// generate token creates a signed JWT token
func generateToken(user models.User, tokenType string, expiry time.Duration, secret []byte) (string, error) {
	claims := &Claims{
		UserID:   user.ID,
		UserName: user.UserName,
		Role:     user.Role,
		Type:     tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "todo-app",
			Subject:   strconv.Itoa(int(user.ID)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

// ValidateAcessToken validates the access token and returns the claims if valid
func ValidateAccessToken(tokenString string) (*Claims, error) {
	return validateToken(tokenString, []byte(config.AppConfig.JWTSecret), "access")
}

// ValidateRefreshToken validates the refresh token and returns the claims if valid
func ValidateRefreshToken(tokenString string) (*Claims, error) {
	return validateToken(tokenString, []byte(config.AppConfig.JWTRefreshSecret), "refresh")
}

// validateToken parses and validates a JWT token, ensuring it has the correct type and is not expired
func validateToken(tokenString string, secret []byte, expectedType string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	if claims.Type != expectedType {
		return nil, errors.New("invalid token type")
	}

	return claims, nil
}
