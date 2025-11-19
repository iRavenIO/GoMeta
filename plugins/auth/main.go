// Package main implements the Auth plugin for GoMeta.
// This plugin provides JWT-based authentication and authorization capabilities.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/plugins"
)

// AuthPlugin implements JWT authentication for GoMeta applications
type AuthPlugin struct {
	config        *AuthConfig
	jwtSecret     []byte
	startTime     time.Time
	tokensIssued  int64
	tokensValid   int64
	tokensInvalid int64
}

const (
	// Default configuration values
	defaultTokenExpiry   = 24  // 24 hours
	defaultRefreshExpiry = 168 // 7 days
	defaultIssuer        = "gometa"
	defaultAlgorithm     = "HS256"
	minSecretKeyLength   = 16
	secretKeyLength      = 32

	// Plugin metadata
	pluginName    = "auth"
	pluginVersion = "1.0.0"

	// Token types
	tokenTypeRefresh = "refresh"
	tokenTypeBearer  = "Bearer"

	// Operations
	opGenerateToken = "generate_token"
	opValidateToken = "validate_token"
	opRefreshToken  = "refresh_token"
	opGetConfig     = "get_config"

	// Default role
	defaultRole = "user"
)

// AuthConfig holds the authentication plugin configuration
type AuthConfig struct {
	SecretKey     string `json:"secret_key"`
	TokenExpiry   int    `json:"token_expiry"`   // in hours
	RefreshExpiry int    `json:"refresh_expiry"` // in hours
	Issuer        string `json:"issuer"`
	Algorithm     string `json:"algorithm"`
}

// NewAuthPlugin creates a new authentication plugin instance
func NewAuthPlugin() *AuthPlugin {
	return &AuthPlugin{
		startTime: time.Now(),
	}
}

// Name returns the plugin name
func (a *AuthPlugin) Name() string {
	return pluginName
}

// Version returns the plugin version
func (a *AuthPlugin) Version() string {
	return pluginVersion
}

// Capabilities returns the plugin capabilities
func (a *AuthPlugin) Capabilities() []string {
	return []string{"authenticate", "authorize", "jwt"}
}

// Dependencies returns the plugin dependencies
func (a *AuthPlugin) Dependencies() []string {
	return []string{} // No dependencies
}

// Initialize initializes the plugin with configuration
func (a *AuthPlugin) Initialize(ctx context.Context, config plugins.PluginConfig) error {
	// Parse configuration with defaults
	a.config = &AuthConfig{
		TokenExpiry:   defaultTokenExpiry,
		RefreshExpiry: defaultRefreshExpiry,
		Issuer:        defaultIssuer,
		Algorithm:     defaultAlgorithm,
	}

	// Load configuration from settings
	if secretKey, ok := config.Settings["secret_key"]; ok && secretKey != "" {
		a.config.SecretKey = secretKey
	} else {
		// Generate random secret if not provided
		secret := make([]byte, secretKeyLength)
		if _, err := rand.Read(secret); err != nil {
			return fmt.Errorf("failed to generate secret: %w", err)
		}
		a.config.SecretKey = base64.URLEncoding.EncodeToString(secret)
	}

	if expiry, ok := config.Settings["token_expiry"]; ok && expiry != "" {
		var hours int
		if _, err := fmt.Sscanf(expiry, "%d", &hours); err == nil && hours > 0 {
			a.config.TokenExpiry = hours
		}
	}

	if issuer, ok := config.Settings["issuer"]; ok && issuer != "" {
		a.config.Issuer = issuer
	}

	a.jwtSecret = []byte(a.config.SecretKey)

	return nil
}

// Execute handles authentication operations
func (a *AuthPlugin) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	// Parse input
	inputMap, ok := input.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid input type, expected map[string]interface{}")
	}

	operation, ok := inputMap["operation"].(string)
	if !ok {
		return nil, fmt.Errorf("operation not specified")
	}

	switch operation {
	case opGenerateToken:
		return a.generateToken(inputMap)
	case opValidateToken:
		return a.validateToken(inputMap)
	case opRefreshToken:
		return a.refreshToken(inputMap)
	case opGetConfig:
		return a.getPublicConfig()
	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// generateToken creates a new JWT token
func (a *AuthPlugin) generateToken(input map[string]interface{}) (interface{}, error) {
	userID, ok := input["user_id"]
	if !ok {
		return nil, fmt.Errorf("user_id required")
	}

	username, _ := input["username"].(string)
	role, _ := input["role"].(string)
	if role == "" {
		role = defaultRole
	}

	// Create claims
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"role":     role,
		"iss":      a.config.Issuer,
		"exp":      time.Now().Add(time.Hour * time.Duration(a.config.TokenExpiry)).Unix(),
		"iat":      time.Now().Unix(),
	}

	// Add custom claims if provided
	if customClaims, ok := input["claims"].(map[string]interface{}); ok {
		for k, v := range customClaims {
			claims[k] = v
		}
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(a.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to sign token: %w", err)
	}

	// Create refresh token
	refreshClaims := jwt.MapClaims{
		"user_id": userID,
		"type":    tokenTypeRefresh,
		"iss":     a.config.Issuer,
		"exp":     time.Now().Add(time.Hour * time.Duration(a.config.RefreshExpiry)).Unix(),
		"iat":     time.Now().Unix(),
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString(a.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	a.tokensIssued++

	return map[string]interface{}{
		"token":         tokenString,
		"refresh_token": refreshTokenString,
		"expires_in":    a.config.TokenExpiry * 3600,
		"token_type":    tokenTypeBearer,
	}, nil
}

// validateToken validates a JWT token
func (a *AuthPlugin) validateToken(input map[string]interface{}) (interface{}, error) {
	tokenString, ok := input["token"].(string)
	if !ok {
		return nil, fmt.Errorf("token required")
	}

	// Parse and validate token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return a.jwtSecret, nil
	})

	if err != nil {
		a.tokensInvalid++
		return map[string]interface{}{
			"valid": false,
			"error": err.Error(),
		}, nil
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		a.tokensValid++
		return map[string]interface{}{
			"valid":  true,
			"claims": claims,
		}, nil
	}

	a.tokensInvalid++
	return map[string]interface{}{
		"valid": false,
		"error": "invalid token",
	}, nil
}

// refreshToken refreshes an access token using a refresh token
func (a *AuthPlugin) refreshToken(input map[string]interface{}) (interface{}, error) {
	refreshTokenString, ok := input["refresh_token"].(string)
	if !ok {
		return nil, fmt.Errorf("refresh_token required")
	}

	// Validate refresh token
	token, err := jwt.Parse(refreshTokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return a.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid refresh token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Check if it's a refresh token
	if tokenType, ok := claims["type"].(string); !ok || tokenType != tokenTypeRefresh {
		return nil, fmt.Errorf("not a refresh token")
	}

	// Generate new access token
	userID := claims["user_id"]
	return a.generateToken(map[string]interface{}{
		"user_id": userID,
	})
}

// getPublicConfig returns public configuration (without secrets)
func (a *AuthPlugin) getPublicConfig() (interface{}, error) {
	return map[string]interface{}{
		"token_expiry":   a.config.TokenExpiry,
		"refresh_expiry": a.config.RefreshExpiry,
		"issuer":         a.config.Issuer,
		"algorithm":      a.config.Algorithm,
	}, nil
}

// Cleanup performs cleanup operations
func (a *AuthPlugin) Cleanup(ctx context.Context) error {
	// Nothing to cleanup
	return nil
}

// HealthCheck checks the plugin health
func (a *AuthPlugin) HealthCheck(ctx context.Context) error {
	// Plugin is always healthy if initialized
	return nil
}

// Status returns the plugin status
func (a *AuthPlugin) Status() plugins.PluginStatus {
	uptime := time.Since(a.startTime)
	return plugins.PluginStatus{
		State:         "running",
		Healthy:       true,
		Message:       "Auth plugin is operational",
		LastCheck:     time.Now().Format(time.RFC3339),
		UptimeSeconds: int64(uptime.Seconds()),
		Metrics: map[string]interface{}{
			"tokens_issued":  a.tokensIssued,
			"tokens_valid":   a.tokensValid,
			"tokens_invalid": a.tokensInvalid,
		},
	}
}

// ValidateConfig validates the plugin configuration
func (a *AuthPlugin) ValidateConfig(config plugins.PluginConfig) error {
	// Check timeout
	if config.Timeout < 1 || config.Timeout > 300 {
		return fmt.Errorf("timeout must be between 1 and 300 seconds")
	}

	// Validate secret key if provided
	if secretKey, ok := config.Settings["secret_key"]; ok && secretKey != "" {
		if len(secretKey) < minSecretKeyLength {
			return fmt.Errorf("secret_key must be at least %d characters", minSecretKeyLength)
		}
	}

	return nil
}

// GetConfigSchema returns the configuration schema
func (a *AuthPlugin) GetConfigSchema() plugins.ConfigSchema {
	return plugins.ConfigSchema{
		Description: "JWT Authentication Plugin Configuration",
		Required:    []string{}, // secret_key is auto-generated if not provided
		Fields: []plugins.FieldSchema{
			{
				Name:         "secret_key",
				Type:         "string",
				Description:  "JWT signing secret (min 16 chars, auto-generated if not provided)",
				Required:     false,
				DefaultValue: "auto-generated",
			},
			{
				Name:         "token_expiry",
				Type:         "number",
				Description:  "Access token expiry in hours",
				Required:     false,
				DefaultValue: "24",
			},
			{
				Name:         "refresh_expiry",
				Type:         "number",
				Description:  "Refresh token expiry in hours",
				Required:     false,
				DefaultValue: "168",
			},
			{
				Name:         "issuer",
				Type:         "string",
				Description:  "Token issuer name",
				Required:     false,
				DefaultValue: "gometa",
			},
		},
	}
}

func main() {
	// Create plugin instance
	authPlugin := NewAuthPlugin()

	// Create plugin map
	pluginMap := map[string]plugin.Plugin{
		pluginName: &plugins.GoMetaPlugin{
			Impl: authPlugin,
		},
	}

	// Serve the plugin
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: plugins.PluginHandshake,
		Plugins:         pluginMap,
		GRPCServer:      plugin.DefaultGRPCServer,
	})
}
