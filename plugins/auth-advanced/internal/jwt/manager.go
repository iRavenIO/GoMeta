// Package jwt provides JWT token generation and validation
package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/config"
)

// Manager handles JWT token operations
type Manager struct {
	config    config.JWTConfig
	secret    []byte
	algorithm jwt.SigningMethod
}

// NewManager creates a new JWT manager
func NewManager(cfg config.JWTConfig) (*Manager, error) {
	// Determine signing method based on algorithm
	var signingMethod jwt.SigningMethod
	switch cfg.Algorithm {
	case "HS256":
		signingMethod = jwt.SigningMethodHS256
	case "HS384":
		signingMethod = jwt.SigningMethodHS384
	case "HS512":
		signingMethod = jwt.SigningMethodHS512
	case "RS256":
		signingMethod = jwt.SigningMethodRS256
	case "RS384":
		signingMethod = jwt.SigningMethodRS384
	case "RS512":
		signingMethod = jwt.SigningMethodRS512
	case "ES256":
		signingMethod = jwt.SigningMethodES256
	case "ES384":
		signingMethod = jwt.SigningMethodES384
	case "ES512":
		signingMethod = jwt.SigningMethodES512
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", cfg.Algorithm)
	}

	return &Manager{
		config:    cfg,
		secret:    []byte(cfg.SecretKey),
		algorithm: signingMethod,
	}, nil
}

// GenerateToken creates a new access token
func (m *Manager) GenerateToken(userID, username, role string, customClaims map[string]interface{}) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"role":     role,
		"iss":      m.config.Issuer,
		"exp":      time.Now().Add(time.Hour * time.Duration(m.config.TokenExpiry)).Unix(),
		"iat":      time.Now().Unix(),
	}

	// Add custom claims
	for k, v := range customClaims {
		claims[k] = v
	}

	token := jwt.NewWithClaims(m.algorithm, claims)
	return token.SignedString(m.secret)
}

// GenerateRefreshToken creates a new refresh token
func (m *Manager) GenerateRefreshToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"type":    "refresh",
		"iss":     m.config.Issuer,
		"exp":     time.Now().Add(time.Hour * time.Duration(m.config.RefreshExpiry)).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(m.algorithm, claims)
	return token.SignedString(m.secret)
}

// ValidateToken validates a JWT token and returns claims
func (m *Manager) ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method matches
		if token.Method.Alg() != m.algorithm.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("token validation failed: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// ValidateRefreshToken validates a refresh token
func (m *Manager) ValidateRefreshToken(tokenString string) (string, error) {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		return "", err
	}

	// Check if it's a refresh token
	tokenType, ok := claims["type"].(string)
	if !ok || tokenType != "refresh" {
		return "", fmt.Errorf("not a refresh token")
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return "", fmt.Errorf("missing user_id in refresh token")
	}

	return userID, nil
}

// GetExpiryTime returns the token expiry duration
func (m *Manager) GetExpiryTime() int {
	return m.config.TokenExpiry * 3600 // Convert hours to seconds
}
