// Package handlers provides operation handlers for the auth-advanced plugin
package handlers

import (
	"context"
	"fmt"

	"github.com/kousha/gometa/plugins/auth-advanced/internal/config"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/jwt"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/oauth2"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/oidc"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/session"
)

// Metrics tracks operation statistics
type Metrics struct {
	TokensIssued      *int64
	TokensValid       *int64
	TokensInvalid     *int64
	LoginAttempts     *int64
	LoginSuccess      *int64
	LoginFailed       *int64
	OAuth2Logins      *int64
	OIDCLogins        *int64
	SessionsCreated   *int64
	SessionsDestroyed *int64
	PasswordResets    *int64
}

// Handlers handles all authentication operations
type Handlers struct {
	jwtManager     *jwt.Manager
	sessionManager *session.Manager
	oauth2Manager  *oauth2.Manager
	oidcManager    *oidc.Manager
	config         *config.Config
	metrics        interface{}
}

// NewHandlers creates a new handlers instance
func NewHandlers(
	jwtManager *jwt.Manager,
	sessionManager *session.Manager,
	oauth2Manager *oauth2.Manager,
	oidcManager *oidc.Manager,
	cfg *config.Config,
	metrics interface{},
) *Handlers {
	return &Handlers{
		jwtManager:     jwtManager,
		sessionManager: sessionManager,
		oauth2Manager:  oauth2Manager,
		oidcManager:    oidcManager,
		config:         cfg,
		metrics:        metrics,
	}
}

// GenerateToken creates a new JWT token (backward compatible with auth v1.0)
func (h *Handlers) GenerateToken(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	userID, ok := input["user_id"]
	if !ok {
		return nil, fmt.Errorf("user_id required")
	}

	username, _ := input["username"].(string)
	role, _ := input["role"].(string)
	if role == "" {
		role = "user"
	}

	// Extract custom claims if provided
	var customClaims map[string]interface{}
	if claims, ok := input["claims"].(map[string]interface{}); ok {
		customClaims = claims
	}

	// Generate access token
	token, err := h.jwtManager.GenerateToken(fmt.Sprint(userID), username, role, customClaims)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Generate refresh token
	refreshToken, err := h.jwtManager.GenerateRefreshToken(fmt.Sprint(userID))
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return map[string]interface{}{
		"token":         token,
		"refresh_token": refreshToken,
		"expires_in":    h.jwtManager.GetExpiryTime(),
		"token_type":    "Bearer",
	}, nil
}

// ValidateToken validates a JWT token
func (h *Handlers) ValidateToken(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	tokenString, ok := input["token"].(string)
	if !ok {
		return nil, fmt.Errorf("token required")
	}

	claims, err := h.jwtManager.ValidateToken(tokenString)
	if err != nil {
		return map[string]interface{}{
			"valid": false,
			"error": err.Error(),
		}, nil
	}

	return map[string]interface{}{
		"valid":  true,
		"claims": claims,
	}, nil
}

// RefreshToken refreshes an access token using a refresh token
func (h *Handlers) RefreshToken(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	refreshTokenString, ok := input["refresh_token"].(string)
	if !ok {
		return nil, fmt.Errorf("refresh_token required")
	}

	// Validate refresh token
	userID, err := h.jwtManager.ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Generate new tokens
	return h.GenerateToken(ctx, map[string]interface{}{
		"user_id": userID,
	})
}

// GetPublicConfig returns public configuration
func (h *Handlers) GetPublicConfig(ctx context.Context) (interface{}, error) {
	return map[string]interface{}{
		"token_expiry":   h.config.JWT.TokenExpiry,
		"refresh_expiry": h.config.JWT.RefreshExpiry,
		"issuer":         h.config.JWT.Issuer,
		"algorithm":      h.config.JWT.Algorithm,
		"oauth2_enabled": h.config.OAuth2.Enabled,
		"oidc_enabled":   h.config.OIDC.Enabled,
		"oauth2_providers": map[string]bool{
			"google":    h.config.OAuth2.Providers.Google.Enabled,
			"github":    h.config.OAuth2.Providers.GitHub.Enabled,
			"microsoft": h.config.OAuth2.Providers.Microsoft.Enabled,
		},
	}, nil
}

// Register registers a new user with password
func (h *Handlers) Register(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	// TODO: Implement user registration in Phase 3
	return nil, fmt.Errorf("register operation not yet implemented")
}

// Login authenticates a user with email/password
func (h *Handlers) Login(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	// TODO: Implement password login in Phase 3
	return nil, fmt.Errorf("login operation not yet implemented")
}

// Logout invalidates a session
func (h *Handlers) Logout(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	// TODO: Implement logout in Phase 3
	return nil, fmt.Errorf("logout operation not yet implemented")
}

// GetOAuthAuthorizeURL generates OAuth2 authorization URL
func (h *Handlers) GetOAuthAuthorizeURL(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	if h.oauth2Manager == nil {
		return nil, fmt.Errorf("OAuth2 not enabled")
	}

	provider, ok := input["provider"].(string)
	if !ok {
		return nil, fmt.Errorf("provider required")
	}

	url, state, err := h.oauth2Manager.GetAuthorizeURL(provider)
	if err != nil {
		return nil, fmt.Errorf("failed to generate authorize URL: %w", err)
	}

	return map[string]interface{}{
		"url":   url,
		"state": state,
	}, nil
}

// HandleOAuthCallback handles OAuth2 callback
func (h *Handlers) HandleOAuthCallback(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	// TODO: Implement OAuth2 callback handling in Phase 3
	return nil, fmt.Errorf("oauth_callback operation not yet implemented")
}

// CreateSession creates a new session
func (h *Handlers) CreateSession(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	userID, ok := input["user_id"]
	if !ok {
		return nil, fmt.Errorf("user_id required")
	}

	metadata, _ := input["metadata"].(map[string]interface{})

	session, err := h.sessionManager.Create(ctx, fmt.Sprint(userID), metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return map[string]interface{}{
		"session_id": session.ID,
		"expires_at": session.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}

// GetSession retrieves a session by ID
func (h *Handlers) GetSession(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	sessionID, ok := input["session_id"].(string)
	if !ok {
		return nil, fmt.Errorf("session_id required")
	}

	session, err := h.sessionManager.Get(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return map[string]interface{}{
		"session": map[string]interface{}{
			"id":         session.ID,
			"user_id":    session.UserID,
			"created_at": session.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			"expires_at": session.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
			"metadata":   session.Metadata,
		},
	}, nil
}

// DeleteSession deletes a session
func (h *Handlers) DeleteSession(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	sessionID, ok := input["session_id"].(string)
	if !ok {
		return nil, fmt.Errorf("session_id required")
	}

	err := h.sessionManager.Delete(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to delete session: %w", err)
	}

	return map[string]interface{}{
		"success": true,
	}, nil
}
