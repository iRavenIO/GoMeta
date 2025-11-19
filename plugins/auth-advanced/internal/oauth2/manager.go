// Package oauth2 provides OAuth2 authentication flows
package oauth2

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
	"golang.org/x/oauth2/microsoft"

	"github.com/kousha/gometa/plugins/auth-advanced/internal/config"
)

// Manager handles OAuth2 flows
type Manager struct {
	config    config.OAuth2Config
	providers map[string]*oauth2.Config
}

// UserInfo represents OAuth2 user information
type UserInfo struct {
	Provider string
	ID       string
	Email    string
	Name     string
	Picture  string
}

// NewManager creates a new OAuth2 manager
func NewManager(cfg config.OAuth2Config) (*Manager, error) {
	m := &Manager{
		config:    cfg,
		providers: make(map[string]*oauth2.Config),
	}

	// Configure Google
	if cfg.Providers.Google.Enabled {
		m.providers["google"] = &oauth2.Config{
			ClientID:     cfg.Providers.Google.ClientID,
			ClientSecret: cfg.Providers.Google.ClientSecret,
			RedirectURL:  cfg.CallbackURL + "/auth/callback/google",
			Scopes:       cfg.Providers.Google.Scopes,
			Endpoint:     google.Endpoint,
		}
	}

	// Configure GitHub
	if cfg.Providers.GitHub.Enabled {
		m.providers["github"] = &oauth2.Config{
			ClientID:     cfg.Providers.GitHub.ClientID,
			ClientSecret: cfg.Providers.GitHub.ClientSecret,
			RedirectURL:  cfg.CallbackURL + "/auth/callback/github",
			Scopes:       cfg.Providers.GitHub.Scopes,
			Endpoint:     github.Endpoint,
		}
	}

	// Configure Microsoft
	if cfg.Providers.Microsoft.Enabled {
		endpoint := microsoft.AzureADEndpoint(cfg.Providers.Microsoft.Tenant)
		m.providers["microsoft"] = &oauth2.Config{
			ClientID:     cfg.Providers.Microsoft.ClientID,
			ClientSecret: cfg.Providers.Microsoft.ClientSecret,
			RedirectURL:  cfg.CallbackURL + "/auth/callback/microsoft",
			Scopes:       cfg.Providers.Microsoft.Scopes,
			Endpoint:     endpoint,
		}
	}

	return m, nil
}

// GetAuthorizeURL generates the OAuth2 authorization URL
func (m *Manager) GetAuthorizeURL(provider string, options ...oauth2.AuthCodeOption) (string, string, error) {
	cfg, ok := m.providers[provider]
	if !ok {
		return "", "", fmt.Errorf("provider not configured: %s", provider)
	}

	// Generate CSRF state token
	state, err := generateState()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate state: %w", err)
	}

	// Add state to options
	options = append(options, oauth2.SetAuthURLParam("state", state))

	// Generate authorization URL
	url := cfg.AuthCodeURL(state, options...)

	return url, state, nil
}

// Exchange exchanges the authorization code for an access token
func (m *Manager) Exchange(ctx context.Context, provider, code string) (*oauth2.Token, error) {
	cfg, ok := m.providers[provider]
	if !ok {
		return nil, fmt.Errorf("provider not configured: %s", provider)
	}

	token, err := cfg.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("token exchange failed: %w", err)
	}

	return token, nil
}

// GetUserInfo retrieves user information from the OAuth2 provider
func (m *Manager) GetUserInfo(ctx context.Context, provider string, token *oauth2.Token) (*UserInfo, error) {
	cfg, ok := m.providers[provider]
	if !ok {
		return nil, fmt.Errorf("provider not configured: %s", provider)
	}

	client := cfg.Client(ctx, token)

	// Provider-specific user info endpoints
	switch provider {
	case "google":
		return m.getGoogleUserInfo(ctx, client)
	case "github":
		return m.getGitHubUserInfo(ctx, client)
	case "microsoft":
		return m.getMicrosoftUserInfo(ctx, client)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}
}

// getGoogleUserInfo retrieves Google user information
func (m *Manager) getGoogleUserInfo(ctx context.Context, client interface{}) (*UserInfo, error) {
	// TODO: Implement Google UserInfo API call in Phase 3
	return &UserInfo{
		Provider: "google",
		// Placeholder data
	}, nil
}

// getGitHubUserInfo retrieves GitHub user information
func (m *Manager) getGitHubUserInfo(ctx context.Context, client interface{}) (*UserInfo, error) {
	// TODO: Implement GitHub User API call in Phase 3
	return &UserInfo{
		Provider: "github",
		// Placeholder data
	}, nil
}

// getMicrosoftUserInfo retrieves Microsoft user information
func (m *Manager) getMicrosoftUserInfo(ctx context.Context, client interface{}) (*UserInfo, error) {
	// TODO: Implement Microsoft Graph API call in Phase 3
	return &UserInfo{
		Provider: "microsoft",
		// Placeholder data
	}, nil
}

// generateState generates a cryptographically secure state parameter for CSRF protection
func generateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// IsProviderEnabled checks if a provider is enabled
func (m *Manager) IsProviderEnabled(provider string) bool {
	_, ok := m.providers[provider]
	return ok
}
