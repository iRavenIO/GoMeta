// Package main implements the Advanced Auth plugin for GoMeta.
// This plugin provides comprehensive authentication with OAuth2, OIDC, JWT, and session management.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/plugins"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/config"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/handlers"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/jwt"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/oauth2"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/oidc"
	"github.com/kousha/gometa/plugins/auth-advanced/internal/session"
)

const (
	pluginName    = "auth-advanced"
	pluginVersion = "2.0.0"
)

// AuthAdvancedPlugin implements advanced authentication for GoMeta applications
type AuthAdvancedPlugin struct {
	config         *config.Config
	jwtManager     *jwt.Manager
	oauth2Manager  *oauth2.Manager
	oidcManager    *oidc.Manager
	sessionManager *session.Manager
	handlers       *handlers.Handlers
	startTime      time.Time

	// Metrics
	metrics *Metrics
}

// Metrics tracks plugin usage statistics
type Metrics struct {
	TokensIssued      int64
	TokensValid       int64
	TokensInvalid     int64
	LoginAttempts     int64
	LoginSuccess      int64
	LoginFailed       int64
	OAuth2Logins      int64
	OIDCLogins        int64
	SessionsCreated   int64
	SessionsDestroyed int64
	PasswordResets    int64
}

// NewAuthAdvancedPlugin creates a new advanced authentication plugin instance
func NewAuthAdvancedPlugin() *AuthAdvancedPlugin {
	return &AuthAdvancedPlugin{
		startTime: time.Now(),
		metrics:   &Metrics{},
	}
}

// Name returns the plugin name
func (a *AuthAdvancedPlugin) Name() string {
	return pluginName
}

// Version returns the plugin version
func (a *AuthAdvancedPlugin) Version() string {
	return pluginVersion
}

// Capabilities returns the plugin capabilities
func (a *AuthAdvancedPlugin) Capabilities() []string {
	return []string{
		"authenticate",
		"authorize",
		"oauth2",
		"oidc",
		"jwt",
		"session-management",
		"user-management",
		"password-auth",
		"rate-limiting",
		"csrf-protection",
	}
}

// Dependencies returns the plugin dependencies
func (a *AuthAdvancedPlugin) Dependencies() []string {
	return []string{} // No dependencies
}

// Initialize initializes the plugin with configuration
func (a *AuthAdvancedPlugin) Initialize(ctx context.Context, pluginConfig plugins.PluginConfig) error {
	// Load and validate configuration
	cfg, err := config.Load(pluginConfig)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}
	a.config = cfg

	// Initialize JWT manager
	a.jwtManager, err = jwt.NewManager(cfg.JWT)
	if err != nil {
		return fmt.Errorf("failed to initialize JWT manager: %w", err)
	}

	// Initialize session manager
	a.sessionManager, err = session.NewManager(cfg.Session)
	if err != nil {
		return fmt.Errorf("failed to initialize session manager: %w", err)
	}

	// Initialize OAuth2 manager if enabled
	if cfg.OAuth2.Enabled {
		a.oauth2Manager, err = oauth2.NewManager(cfg.OAuth2)
		if err != nil {
			return fmt.Errorf("failed to initialize OAuth2 manager: %w", err)
		}
	}

	// Initialize OIDC manager if enabled
	if cfg.OIDC.Enabled {
		a.oidcManager, err = oidc.NewManager(ctx, cfg.OIDC)
		if err != nil {
			return fmt.Errorf("failed to initialize OIDC manager: %w", err)
		}
	}

	// Initialize handlers
	a.handlers = handlers.NewHandlers(
		a.jwtManager,
		a.sessionManager,
		a.oauth2Manager,
		a.oidcManager,
		cfg,
		a.metrics,
	)

	return nil
}

// Execute handles authentication operations
func (a *AuthAdvancedPlugin) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	// Parse input
	inputMap, ok := input.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid input type, expected map[string]interface{}")
	}

	operation, ok := inputMap["operation"].(string)
	if !ok {
		return nil, fmt.Errorf("operation not specified")
	}

	// Route to appropriate handler
	switch operation {
	// JWT Operations (backward compatible)
	case "generate_token":
		return a.handlers.GenerateToken(ctx, inputMap)
	case "validate_token":
		return a.handlers.ValidateToken(ctx, inputMap)
	case "refresh_token":
		return a.handlers.RefreshToken(ctx, inputMap)
	case "get_config":
		return a.handlers.GetPublicConfig(ctx)

	// Password Authentication
	case "register":
		return a.handlers.Register(ctx, inputMap)
	case "login":
		return a.handlers.Login(ctx, inputMap)
	case "logout":
		return a.handlers.Logout(ctx, inputMap)

	// OAuth2/OIDC Operations
	case "oauth_authorize_url":
		return a.handlers.GetOAuthAuthorizeURL(ctx, inputMap)
	case "oauth_callback":
		return a.handlers.HandleOAuthCallback(ctx, inputMap)

	// Session Operations
	case "create_session":
		return a.handlers.CreateSession(ctx, inputMap)
	case "get_session":
		return a.handlers.GetSession(ctx, inputMap)
	case "delete_session":
		return a.handlers.DeleteSession(ctx, inputMap)

	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// Cleanup performs cleanup operations
func (a *AuthAdvancedPlugin) Cleanup(ctx context.Context) error {
	if a.sessionManager != nil {
		if err := a.sessionManager.Close(); err != nil {
			return fmt.Errorf("failed to close session manager: %w", err)
		}
	}
	return nil
}

// HealthCheck checks the plugin health
func (a *AuthAdvancedPlugin) HealthCheck(ctx context.Context) error {
	// Check JWT manager
	if a.jwtManager == nil {
		return fmt.Errorf("JWT manager not initialized")
	}

	// Check session manager
	if a.sessionManager == nil {
		return fmt.Errorf("session manager not initialized")
	}

	// Check session storage health
	if err := a.sessionManager.HealthCheck(ctx); err != nil {
		return fmt.Errorf("session manager unhealthy: %w", err)
	}

	return nil
}

// Status returns the plugin status
func (a *AuthAdvancedPlugin) Status() plugins.PluginStatus {
	uptime := time.Since(a.startTime)

	return plugins.PluginStatus{
		State:         "running",
		Healthy:       true,
		Message:       "Advanced Auth plugin is operational",
		LastCheck:     time.Now().Format(time.RFC3339),
		UptimeSeconds: int64(uptime.Seconds()),
		Metrics: map[string]interface{}{
			"tokens_issued":       a.metrics.TokensIssued,
			"tokens_valid":        a.metrics.TokensValid,
			"tokens_invalid":      a.metrics.TokensInvalid,
			"login_attempts":      a.metrics.LoginAttempts,
			"login_success":       a.metrics.LoginSuccess,
			"login_failed":        a.metrics.LoginFailed,
			"oauth2_logins":       a.metrics.OAuth2Logins,
			"oidc_logins":         a.metrics.OIDCLogins,
			"sessions_created":    a.metrics.SessionsCreated,
			"sessions_destroyed":  a.metrics.SessionsDestroyed,
			"password_resets":     a.metrics.PasswordResets,
			"oauth2_enabled":      a.config.OAuth2.Enabled,
			"oidc_enabled":        a.config.OIDC.Enabled,
			"session_driver":      a.config.Session.Driver,
		},
	}
}

// ValidateConfig validates the plugin configuration
func (a *AuthAdvancedPlugin) ValidateConfig(pluginConfig plugins.PluginConfig) error {
	_, err := config.Load(pluginConfig)
	return err
}

// GetConfigSchema returns the configuration schema
func (a *AuthAdvancedPlugin) GetConfigSchema() plugins.ConfigSchema {
	return config.GetSchema()
}

func main() {
	// Create plugin instance
	authPlugin := NewAuthAdvancedPlugin()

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
