// Package config handles configuration loading and validation for the auth-advanced plugin
package config

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strconv"

	"github.com/kousha/gometa/plugins"
)

const (
	// JWT defaults
	defaultTokenExpiry   = 24
	defaultRefreshExpiry = 168
	defaultIssuer        = "gometa"
	defaultAlgorithm     = "HS256"
	minSecretKeyLength   = 16
	secretKeyLength      = 32

	// Session defaults
	defaultSessionDriver = "memory"
	defaultSessionTTL    = 3600

	// Password defaults
	defaultMinPasswordLength = 8
	defaultBcryptCost        = 12

	// Rate limiting defaults
	defaultLoginAttempts = 5
	defaultWindowSeconds = 300

	// Security defaults
	defaultCookieSameSite = "Strict"
)

// Config holds all configuration for the auth-advanced plugin
type Config struct {
	JWT          JWTConfig
	Session      SessionConfig
	Password     PasswordConfig
	OAuth2       OAuth2Config
	OIDC         OIDCConfig
	RateLimiting RateLimitingConfig
	Security     SecurityConfig
}

// JWTConfig configures JWT token generation and validation
type JWTConfig struct {
	SecretKey     string
	Algorithm     string
	TokenExpiry   int // hours
	RefreshExpiry int // hours
	Issuer        string
}

// SessionConfig configures session management
type SessionConfig struct {
	Driver   string // memory, redis, database
	TTL      int    // seconds
	RedisURL string
}

// PasswordConfig configures password requirements
type PasswordConfig struct {
	MinLength       int
	RequireUpper    bool
	RequireLower    bool
	RequireNumber   bool
	RequireSpecial  bool
	BcryptCost      int
}

// OAuth2Config configures OAuth2 providers
type OAuth2Config struct {
	Enabled     bool
	CallbackURL string
	Providers   OAuth2Providers
}

// OAuth2Providers holds configuration for each OAuth2 provider
type OAuth2Providers struct {
	Google    OAuth2Provider
	GitHub    OAuth2Provider
	Microsoft MicrosoftProvider
}

// OAuth2Provider holds configuration for a generic OAuth2 provider
type OAuth2Provider struct {
	Enabled      bool
	ClientID     string
	ClientSecret string
	Scopes       []string
}

// MicrosoftProvider extends OAuth2Provider with Microsoft-specific settings
type MicrosoftProvider struct {
	OAuth2Provider
	Tenant string
}

// OIDCConfig configures generic OIDC provider
type OIDCConfig struct {
	Enabled      bool
	IssuerURL    string
	ClientID     string
	ClientSecret string
	Scopes       []string
}

// RateLimitingConfig configures rate limiting
type RateLimitingConfig struct {
	Enabled       bool
	LoginAttempts int
	WindowSeconds int
}

// SecurityConfig configures security settings
type SecurityConfig struct {
	CSRFProtection bool
	RequireHTTPS   bool
	CookieSecure   bool
	CookieHTTPOnly bool
	CookieSameSite string
}

// Load loads and validates configuration from plugin settings
func Load(pluginConfig plugins.PluginConfig) (*Config, error) {
	cfg := &Config{
		JWT: JWTConfig{
			TokenExpiry:   defaultTokenExpiry,
			RefreshExpiry: defaultRefreshExpiry,
			Issuer:        defaultIssuer,
			Algorithm:     defaultAlgorithm,
		},
		Session: SessionConfig{
			Driver: defaultSessionDriver,
			TTL:    defaultSessionTTL,
		},
		Password: PasswordConfig{
			MinLength:      defaultMinPasswordLength,
			RequireUpper:   true,
			RequireLower:   true,
			RequireNumber:  true,
			RequireSpecial: false,
			BcryptCost:     defaultBcryptCost,
		},
		RateLimiting: RateLimitingConfig{
			Enabled:       true,
			LoginAttempts: defaultLoginAttempts,
			WindowSeconds: defaultWindowSeconds,
		},
		Security: SecurityConfig{
			CSRFProtection: true,
			RequireHTTPS:   false,
			CookieSecure:   true,
			CookieHTTPOnly: true,
			CookieSameSite: defaultCookieSameSite,
		},
	}

	// Load JWT configuration
	if err := loadJWTConfig(&cfg.JWT, pluginConfig.Settings); err != nil {
		return nil, fmt.Errorf("failed to load JWT config: %w", err)
	}

	// Load Session configuration
	loadSessionConfig(&cfg.Session, pluginConfig.Settings)

	// Load Password configuration
	loadPasswordConfig(&cfg.Password, pluginConfig.Settings)

	// Load OAuth2 configuration
	loadOAuth2Config(&cfg.OAuth2, pluginConfig.Settings)

	// Load OIDC configuration
	loadOIDCConfig(&cfg.OIDC, pluginConfig.Settings)

	// Load Rate Limiting configuration
	loadRateLimitingConfig(&cfg.RateLimiting, pluginConfig.Settings)

	// Load Security configuration
	loadSecurityConfig(&cfg.Security, pluginConfig.Settings)

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// loadJWTConfig loads JWT configuration with auto-generation of secret
func loadJWTConfig(cfg *JWTConfig, settings map[string]string) error {
	if secretKey, ok := settings["jwt.secret_key"]; ok && secretKey != "" {
		cfg.SecretKey = secretKey
	} else {
		// Generate random secret if not provided
		secret := make([]byte, secretKeyLength)
		if _, err := rand.Read(secret); err != nil {
			return fmt.Errorf("failed to generate secret: %w", err)
		}
		cfg.SecretKey = base64.URLEncoding.EncodeToString(secret)
	}

	if algorithm, ok := settings["jwt.algorithm"]; ok && algorithm != "" {
		cfg.Algorithm = algorithm
	}

	if expiry, ok := settings["jwt.token_expiry"]; ok && expiry != "" {
		if hours, err := strconv.Atoi(expiry); err == nil && hours > 0 {
			cfg.TokenExpiry = hours
		}
	}

	if expiry, ok := settings["jwt.refresh_expiry"]; ok && expiry != "" {
		if hours, err := strconv.Atoi(expiry); err == nil && hours > 0 {
			cfg.RefreshExpiry = hours
		}
	}

	if issuer, ok := settings["jwt.issuer"]; ok && issuer != "" {
		cfg.Issuer = issuer
	}

	return nil
}

// loadSessionConfig loads session configuration
func loadSessionConfig(cfg *SessionConfig, settings map[string]string) {
	if driver, ok := settings["session.driver"]; ok && driver != "" {
		cfg.Driver = driver
	}

	if ttl, ok := settings["session.ttl"]; ok && ttl != "" {
		if seconds, err := strconv.Atoi(ttl); err == nil && seconds > 0 {
			cfg.TTL = seconds
		}
	}

	if redisURL, ok := settings["session.redis_url"]; ok {
		cfg.RedisURL = redisURL
	}
}

// loadPasswordConfig loads password policy configuration
func loadPasswordConfig(cfg *PasswordConfig, settings map[string]string) {
	if minLen, ok := settings["password.min_length"]; ok && minLen != "" {
		if length, err := strconv.Atoi(minLen); err == nil && length > 0 {
			cfg.MinLength = length
		}
	}

	if val, ok := settings["password.require_uppercase"]; ok {
		cfg.RequireUpper = val == "true"
	}

	if val, ok := settings["password.require_lowercase"]; ok {
		cfg.RequireLower = val == "true"
	}

	if val, ok := settings["password.require_number"]; ok {
		cfg.RequireNumber = val == "true"
	}

	if val, ok := settings["password.require_special"]; ok {
		cfg.RequireSpecial = val == "true"
	}

	if cost, ok := settings["password.bcrypt_cost"]; ok && cost != "" {
		if c, err := strconv.Atoi(cost); err == nil && c >= 10 && c <= 14 {
			cfg.BcryptCost = c
		}
	}
}

// loadOAuth2Config loads OAuth2 configuration
func loadOAuth2Config(cfg *OAuth2Config, settings map[string]string) {
	if enabled, ok := settings["oauth2.enabled"]; ok {
		cfg.Enabled = enabled == "true"
	}

	if callbackURL, ok := settings["oauth2.callback_url"]; ok {
		cfg.CallbackURL = callbackURL
	}

	// Google
	if enabled, ok := settings["oauth2.providers.google.enabled"]; ok {
		cfg.Providers.Google.Enabled = enabled == "true"
	}
	cfg.Providers.Google.ClientID = settings["oauth2.providers.google.client_id"]
	cfg.Providers.Google.ClientSecret = settings["oauth2.providers.google.client_secret"]
	cfg.Providers.Google.Scopes = []string{"openid", "profile", "email"}

	// GitHub
	if enabled, ok := settings["oauth2.providers.github.enabled"]; ok {
		cfg.Providers.GitHub.Enabled = enabled == "true"
	}
	cfg.Providers.GitHub.ClientID = settings["oauth2.providers.github.client_id"]
	cfg.Providers.GitHub.ClientSecret = settings["oauth2.providers.github.client_secret"]
	cfg.Providers.GitHub.Scopes = []string{"user:email"}

	// Microsoft
	if enabled, ok := settings["oauth2.providers.microsoft.enabled"]; ok {
		cfg.Providers.Microsoft.Enabled = enabled == "true"
	}
	cfg.Providers.Microsoft.ClientID = settings["oauth2.providers.microsoft.client_id"]
	cfg.Providers.Microsoft.ClientSecret = settings["oauth2.providers.microsoft.client_secret"]
	cfg.Providers.Microsoft.Tenant = settings["oauth2.providers.microsoft.tenant"]
	if cfg.Providers.Microsoft.Tenant == "" {
		cfg.Providers.Microsoft.Tenant = "common"
	}
	cfg.Providers.Microsoft.Scopes = []string{"openid", "profile", "email"}
}

// loadOIDCConfig loads OIDC configuration
func loadOIDCConfig(cfg *OIDCConfig, settings map[string]string) {
	if enabled, ok := settings["oidc.enabled"]; ok {
		cfg.Enabled = enabled == "true"
	}

	cfg.IssuerURL = settings["oidc.issuer_url"]
	cfg.ClientID = settings["oidc.client_id"]
	cfg.ClientSecret = settings["oidc.client_secret"]
	cfg.Scopes = []string{"openid", "profile", "email"}
}

// loadRateLimitingConfig loads rate limiting configuration
func loadRateLimitingConfig(cfg *RateLimitingConfig, settings map[string]string) {
	if enabled, ok := settings["rate_limiting.enabled"]; ok {
		cfg.Enabled = enabled == "true"
	}

	if attempts, ok := settings["rate_limiting.login_attempts"]; ok && attempts != "" {
		if count, err := strconv.Atoi(attempts); err == nil && count > 0 {
			cfg.LoginAttempts = count
		}
	}

	if window, ok := settings["rate_limiting.window_seconds"]; ok && window != "" {
		if seconds, err := strconv.Atoi(window); err == nil && seconds > 0 {
			cfg.WindowSeconds = seconds
		}
	}
}

// loadSecurityConfig loads security configuration
func loadSecurityConfig(cfg *SecurityConfig, settings map[string]string) {
	if val, ok := settings["security.csrf_protection"]; ok {
		cfg.CSRFProtection = val == "true"
	}

	if val, ok := settings["security.require_https"]; ok {
		cfg.RequireHTTPS = val == "true"
	}

	if val, ok := settings["security.cookie_secure"]; ok {
		cfg.CookieSecure = val == "true"
	}

	if val, ok := settings["security.cookie_http_only"]; ok {
		cfg.CookieHTTPOnly = val == "true"
	}

	if sameSite, ok := settings["security.cookie_same_site"]; ok && sameSite != "" {
		cfg.CookieSameSite = sameSite
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Validate JWT
	if len(c.JWT.SecretKey) < minSecretKeyLength {
		return fmt.Errorf("JWT secret key must be at least %d characters", minSecretKeyLength)
	}

	validAlgorithms := map[string]bool{
		"HS256": true, "HS384": true, "HS512": true,
		"RS256": true, "RS384": true, "RS512": true,
		"ES256": true, "ES384": true, "ES512": true,
	}
	if !validAlgorithms[c.JWT.Algorithm] {
		return fmt.Errorf("invalid JWT algorithm: %s", c.JWT.Algorithm)
	}

	// Validate Session
	validDrivers := map[string]bool{"memory": true, "redis": true, "database": true}
	if !validDrivers[c.Session.Driver] {
		return fmt.Errorf("invalid session driver: %s", c.Session.Driver)
	}

	if c.Session.Driver == "redis" && c.Session.RedisURL == "" {
		return fmt.Errorf("redis_url required when session driver is redis")
	}

	// Validate Password
	if c.Password.MinLength < 8 {
		return fmt.Errorf("minimum password length must be at least 8")
	}

	if c.Password.BcryptCost < 10 || c.Password.BcryptCost > 14 {
		return fmt.Errorf("bcrypt cost must be between 10 and 14")
	}

	// Validate OAuth2
	if c.OAuth2.Enabled {
		if c.OAuth2.CallbackURL == "" {
			return fmt.Errorf("callback_url required when OAuth2 is enabled")
		}

		// At least one provider must be enabled
		hasProvider := c.OAuth2.Providers.Google.Enabled ||
			c.OAuth2.Providers.GitHub.Enabled ||
			c.OAuth2.Providers.Microsoft.Enabled

		if !hasProvider {
			return fmt.Errorf("at least one OAuth2 provider must be enabled")
		}

		// Validate Google
		if c.OAuth2.Providers.Google.Enabled {
			if c.OAuth2.Providers.Google.ClientID == "" || c.OAuth2.Providers.Google.ClientSecret == "" {
				return fmt.Errorf("Google OAuth2 client_id and client_secret required")
			}
		}

		// Validate GitHub
		if c.OAuth2.Providers.GitHub.Enabled {
			if c.OAuth2.Providers.GitHub.ClientID == "" || c.OAuth2.Providers.GitHub.ClientSecret == "" {
				return fmt.Errorf("GitHub OAuth2 client_id and client_secret required")
			}
		}

		// Validate Microsoft
		if c.OAuth2.Providers.Microsoft.Enabled {
			if c.OAuth2.Providers.Microsoft.ClientID == "" || c.OAuth2.Providers.Microsoft.ClientSecret == "" {
				return fmt.Errorf("Microsoft OAuth2 client_id and client_secret required")
			}
		}
	}

	// Validate OIDC
	if c.OIDC.Enabled {
		if c.OIDC.IssuerURL == "" || c.OIDC.ClientID == "" || c.OIDC.ClientSecret == "" {
			return fmt.Errorf("OIDC issuer_url, client_id, and client_secret required when OIDC is enabled")
		}
	}

	// Validate Security
	validSameSite := map[string]bool{"Strict": true, "Lax": true, "None": true}
	if !validSameSite[c.Security.CookieSameSite] {
		return fmt.Errorf("invalid cookie_same_site: %s", c.Security.CookieSameSite)
	}

	return nil
}
