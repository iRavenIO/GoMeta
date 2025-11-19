// Package oidc provides OpenID Connect authentication
package oidc

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/kousha/gometa/plugins/auth-advanced/internal/config"
)

// Manager handles OIDC authentication
type Manager struct {
	config     config.OIDCConfig
	provider   *oidc.Provider
	verifier   *oidc.IDTokenVerifier
	oauthCfg   *oauth2.Config
}

// IDTokenClaims represents the standard OIDC ID token claims
type IDTokenClaims struct {
	Issuer          string `json:"iss"`
	Subject         string `json:"sub"`
	Audience        string `json:"aud"`
	Expiration      int64  `json:"exp"`
	IssuedAt        int64  `json:"iat"`
	Email           string `json:"email"`
	EmailVerified   bool   `json:"email_verified"`
	Name            string `json:"name"`
	PreferredName   string `json:"preferred_username"`
	Picture         string `json:"picture"`
}

// NewManager creates a new OIDC manager
func NewManager(ctx context.Context, cfg config.OIDCConfig) (*Manager, error) {
	if !cfg.Enabled {
		return &Manager{config: cfg}, nil
	}

	// Discover OIDC provider configuration
	provider, err := oidc.NewProvider(ctx, cfg.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("failed to discover OIDC provider: %w", err)
	}

	// Create OAuth2 config
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  "", // Will be set by callback handler
		Scopes:       cfg.Scopes,
		Endpoint:     provider.Endpoint(),
	}

	// Create ID token verifier
	verifier := provider.Verifier(&oidc.Config{
		ClientID: cfg.ClientID,
	})

	return &Manager{
		config:     cfg,
		provider:   provider,
		verifier:   verifier,
		oauthCfg:   oauthCfg,
	}, nil
}

// GetAuthorizeURL generates the OIDC authorization URL
func (m *Manager) GetAuthorizeURL(state string, redirectURL string) (string, error) {
	if m.oauthCfg == nil {
		return "", fmt.Errorf("OIDC not enabled")
	}

	// Set redirect URL
	cfg := *m.oauthCfg
	cfg.RedirectURL = redirectURL

	// Generate authorization URL
	url := cfg.AuthCodeURL(state, oauth2.SetAuthURLParam("state", state))

	return url, nil
}

// Exchange exchanges the authorization code for tokens
func (m *Manager) Exchange(ctx context.Context, code, redirectURL string) (*oauth2.Token, error) {
	if m.oauthCfg == nil {
		return nil, fmt.Errorf("OIDC not enabled")
	}

	// Set redirect URL
	cfg := *m.oauthCfg
	cfg.RedirectURL = redirectURL

	// Exchange code for token
	token, err := cfg.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("token exchange failed: %w", err)
	}

	return token, nil
}

// VerifyIDToken verifies and extracts claims from an ID token
func (m *Manager) VerifyIDToken(ctx context.Context, rawIDToken string) (*IDTokenClaims, error) {
	if m.verifier == nil {
		return nil, fmt.Errorf("OIDC not enabled")
	}

	// Verify ID token
	idToken, err := m.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("ID token verification failed: %w", err)
	}

	// Extract claims
	var claims IDTokenClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("failed to extract claims: %w", err)
	}

	return &claims, nil
}

// GetUserInfo retrieves user information from the UserInfo endpoint
func (m *Manager) GetUserInfo(ctx context.Context, token *oauth2.Token) (*oidc.UserInfo, error) {
	if m.provider == nil {
		return nil, fmt.Errorf("OIDC not enabled")
	}

	// Get user info from UserInfo endpoint
	userInfo, err := m.provider.UserInfo(ctx, oauth2.StaticTokenSource(token))
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	return userInfo, nil
}

// IsEnabled checks if OIDC is enabled
func (m *Manager) IsEnabled() bool {
	return m.config.Enabled && m.provider != nil
}
