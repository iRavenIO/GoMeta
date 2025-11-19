package config

import "github.com/kousha/gometa/plugins"

// GetSchema returns the configuration schema for the plugin
func GetSchema() plugins.ConfigSchema {
	return plugins.ConfigSchema{
		Description: "Advanced Authentication Plugin Configuration",
		Required:    []string{}, // All fields have defaults or are auto-generated
		Fields: []plugins.FieldSchema{
			// JWT Configuration
			{
				Name:         "jwt.secret_key",
				Type:         "string",
				Description:  "JWT signing secret (min 16 chars, auto-generated if not provided)",
				Required:     false,
				DefaultValue: "auto-generated",
			},
			{
				Name:         "jwt.algorithm",
				Type:         "string",
				Description:  "JWT signing algorithm (HS256, HS384, HS512, RS256, RS384, RS512, ES256, ES384, ES512)",
				Required:     false,
				DefaultValue: "HS256",
			},
			{
				Name:         "jwt.token_expiry",
				Type:         "number",
				Description:  "Access token expiry in hours",
				Required:     false,
				DefaultValue: "24",
			},
			{
				Name:         "jwt.refresh_expiry",
				Type:         "number",
				Description:  "Refresh token expiry in hours",
				Required:     false,
				DefaultValue: "168",
			},
			{
				Name:         "jwt.issuer",
				Type:         "string",
				Description:  "Token issuer name",
				Required:     false,
				DefaultValue: "gometa",
			},

			// Session Configuration
			{
				Name:         "session.driver",
				Type:         "string",
				Description:  "Session storage driver (memory, redis, database)",
				Required:     false,
				DefaultValue: "memory",
			},
			{
				Name:         "session.ttl",
				Type:         "number",
				Description:  "Session TTL in seconds",
				Required:     false,
				DefaultValue: "3600",
			},
			{
				Name:         "session.redis_url",
				Type:         "string",
				Description:  "Redis connection URL (required if driver=redis)",
				Required:     false,
				DefaultValue: "",
			},

			// Password Configuration
			{
				Name:         "password.min_length",
				Type:         "number",
				Description:  "Minimum password length",
				Required:     false,
				DefaultValue: "8",
			},
			{
				Name:         "password.require_uppercase",
				Type:         "boolean",
				Description:  "Require at least one uppercase letter",
				Required:     false,
				DefaultValue: "true",
			},
			{
				Name:         "password.require_lowercase",
				Type:         "boolean",
				Description:  "Require at least one lowercase letter",
				Required:     false,
				DefaultValue: "true",
			},
			{
				Name:         "password.require_number",
				Type:         "boolean",
				Description:  "Require at least one number",
				Required:     false,
				DefaultValue: "true",
			},
			{
				Name:         "password.require_special",
				Type:         "boolean",
				Description:  "Require at least one special character",
				Required:     false,
				DefaultValue: "false",
			},
			{
				Name:         "password.bcrypt_cost",
				Type:         "number",
				Description:  "Bcrypt hashing cost (10-14 recommended)",
				Required:     false,
				DefaultValue: "12",
			},

			// OAuth2 Configuration
			{
				Name:         "oauth2.enabled",
				Type:         "boolean",
				Description:  "Enable OAuth2 authentication",
				Required:     false,
				DefaultValue: "false",
			},
			{
				Name:         "oauth2.callback_url",
				Type:         "string",
				Description:  "OAuth2 callback URL base (e.g., https://example.com)",
				Required:     false,
				DefaultValue: "",
			},

			// OAuth2 Providers
			{
				Name:         "oauth2.providers.google.enabled",
				Type:         "boolean",
				Description:  "Enable Google OAuth2",
				Required:     false,
				DefaultValue: "false",
			},
			{
				Name:         "oauth2.providers.google.client_id",
				Type:         "string",
				Description:  "Google OAuth2 client ID",
				Required:     false,
				DefaultValue: "",
			},
			{
				Name:         "oauth2.providers.google.client_secret",
				Type:         "string",
				Description:  "Google OAuth2 client secret",
				Required:     false,
				DefaultValue: "",
			},
			{
				Name:         "oauth2.providers.github.enabled",
				Type:         "boolean",
				Description:  "Enable GitHub OAuth2",
				Required:     false,
				DefaultValue: "false",
			},
			{
				Name:         "oauth2.providers.github.client_id",
				Type:         "string",
				Description:  "GitHub OAuth2 client ID",
				Required:     false,
				DefaultValue: "",
			},
			{
				Name:         "oauth2.providers.github.client_secret",
				Type:         "string",
				Description:  "GitHub OAuth2 client secret",
				Required:     false,
				DefaultValue: "",
			},
			{
				Name:         "oauth2.providers.microsoft.enabled",
				Type:         "boolean",
				Description:  "Enable Microsoft OAuth2",
				Required:     false,
				DefaultValue: "false",
			},
			{
				Name:         "oauth2.providers.microsoft.client_id",
				Type:         "string",
				Description:  "Microsoft OAuth2 client ID",
				Required:     false,
				DefaultValue: "",
			},
			{
				Name:         "oauth2.providers.microsoft.client_secret",
				Type:         "string",
				Description:  "Microsoft OAuth2 client secret",
				Required:     false,
				DefaultValue: "",
			},
			{
				Name:         "oauth2.providers.microsoft.tenant",
				Type:         "string",
				Description:  "Azure AD tenant ID or 'common'",
				Required:     false,
				DefaultValue: "common",
			},

			// OIDC Configuration
			{
				Name:         "oidc.enabled",
				Type:         "boolean",
				Description:  "Enable generic OIDC provider",
				Required:     false,
				DefaultValue: "false",
			},
			{
				Name:         "oidc.issuer_url",
				Type:         "string",
				Description:  "OIDC issuer URL (auto-discovers .well-known/openid-configuration)",
				Required:     false,
				DefaultValue: "",
			},
			{
				Name:         "oidc.client_id",
				Type:         "string",
				Description:  "OIDC client ID",
				Required:     false,
				DefaultValue: "",
			},
			{
				Name:         "oidc.client_secret",
				Type:         "string",
				Description:  "OIDC client secret",
				Required:     false,
				DefaultValue: "",
			},

			// Rate Limiting
			{
				Name:         "rate_limiting.enabled",
				Type:         "boolean",
				Description:  "Enable rate limiting",
				Required:     false,
				DefaultValue: "true",
			},
			{
				Name:         "rate_limiting.login_attempts",
				Type:         "number",
				Description:  "Max login attempts per window",
				Required:     false,
				DefaultValue: "5",
			},
			{
				Name:         "rate_limiting.window_seconds",
				Type:         "number",
				Description:  "Rate limit window in seconds",
				Required:     false,
				DefaultValue: "300",
			},

			// Security
			{
				Name:         "security.csrf_protection",
				Type:         "boolean",
				Description:  "Enable CSRF protection for OAuth2",
				Required:     false,
				DefaultValue: "true",
			},
			{
				Name:         "security.require_https",
				Type:         "boolean",
				Description:  "Require HTTPS in production (recommended)",
				Required:     false,
				DefaultValue: "false",
			},
			{
				Name:         "security.cookie_secure",
				Type:         "boolean",
				Description:  "Set Secure flag on cookies",
				Required:     false,
				DefaultValue: "true",
			},
			{
				Name:         "security.cookie_http_only",
				Type:         "boolean",
				Description:  "Set HttpOnly flag on cookies",
				Required:     false,
				DefaultValue: "true",
			},
			{
				Name:         "security.cookie_same_site",
				Type:         "string",
				Description:  "SameSite cookie attribute (Strict, Lax, None)",
				Required:     false,
				DefaultValue: "Strict",
			},
		},
	}
}
