# GoMeta Advanced Auth Plugin

**Version**: 2.0.0
**Status**: In Development (Phase 2)

## Overview

The Advanced Auth plugin provides enterprise-grade authentication and authorization for GoMeta applications with support for:

- **Enhanced JWT**: Multiple signing algorithms (HS256, HS384, HS512, RS256, RS384, RS512, ES256, ES384, ES512)
- **OAuth2 Integration**: Google, GitHub, Microsoft providers
- **OIDC Support**: Generic OpenID Connect provider support
- **Session Management**: Multiple storage backends (memory, Redis, database)
- **Password Authentication**: Secure bcrypt hashing with configurable policies
- **Rate Limiting**: Protect against brute force attacks
- **CSRF Protection**: State parameter validation for OAuth2 flows

## Features

### ✅ Backward Compatible

All operations from `auth@1.0.0` work unchanged:
- `generate_token`
- `validate_token`
- `refresh_token`
- `get_config`

### 🚀 New Features (v2.0)

#### Password Authentication
- User registration with email/password
- Secure password hashing (bcrypt)
- Configurable password policies
- Password reset flows

#### OAuth2 & OIDC
- Multiple provider support (Google, GitHub, Microsoft)
- Generic OIDC provider support
- Automatic provider discovery
- Secure token exchange
- User profile mapping

#### Session Management
- Multiple storage backends
- Configurable TTL
- Session invalidation (logout)
- Multi-device logout support

#### Security
- CSRF protection with state parameter
- Rate limiting per endpoint
- Secure cookie flags (HttpOnly, Secure, SameSite)
- HTTPS enforcement option

## Installation

### Prerequisites

- Go 1.24.0 or later
- GoMeta framework

### Build

```bash
cd plugins/auth-advanced
go mod tidy
go build -o auth-advanced ./cmd/main.go
```

## Configuration

### Basic Configuration (Backward Compatible)

```yaml
plugins:
  - name: auth-advanced
    enabled: true
    settings:
      jwt.secret_key: "your-secret-key-here"
      jwt.token_expiry: "24"
      jwt.refresh_expiry: "168"
```

### Advanced Configuration

```yaml
plugins:
  - name: auth-advanced
    enabled: true
    settings:
      # JWT Configuration
      jwt.secret_key: "${JWT_SECRET}"
      jwt.algorithm: "HS256"
      jwt.token_expiry: "24"
      jwt.refresh_expiry: "168"
      jwt.issuer: "my-app"

      # Session Management
      session.driver: "memory"  # memory, redis, database
      session.ttl: "3600"

      # Password Policy
      password.min_length: "8"
      password.require_uppercase: "true"
      password.require_lowercase: "true"
      password.require_number: "true"
      password.require_special: "false"
      password.bcrypt_cost: "12"

      # OAuth2 (Optional)
      oauth2.enabled: "true"
      oauth2.callback_url: "https://example.com"

      # Google OAuth2
      oauth2.providers.google.enabled: "true"
      oauth2.providers.google.client_id: "${GOOGLE_CLIENT_ID}"
      oauth2.providers.google.client_secret: "${GOOGLE_CLIENT_SECRET}"

      # GitHub OAuth2
      oauth2.providers.github.enabled: "true"
      oauth2.providers.github.client_id: "${GITHUB_CLIENT_ID}"
      oauth2.providers.github.client_secret: "${GITHUB_CLIENT_SECRET}"

      # Microsoft OAuth2
      oauth2.providers.microsoft.enabled: "true"
      oauth2.providers.microsoft.client_id: "${MICROSOFT_CLIENT_ID}"
      oauth2.providers.microsoft.client_secret: "${MICROSOFT_CLIENT_SECRET}"
      oauth2.providers.microsoft.tenant: "common"

      # OIDC (Generic Provider)
      oidc.enabled: "false"
      oidc.issuer_url: "https://your-oidc-provider.com"
      oidc.client_id: "${OIDC_CLIENT_ID}"
      oidc.client_secret: "${OIDC_CLIENT_SECRET}"

      # Rate Limiting
      rate_limiting.enabled: "true"
      rate_limiting.login_attempts: "5"
      rate_limiting.window_seconds: "300"

      # Security
      security.csrf_protection: "true"
      security.require_https: "false"
      security.cookie_secure: "true"
      security.cookie_http_only: "true"
      security.cookie_same_site: "Strict"
```

## Operations

### JWT Operations (Backward Compatible)

#### generate_token
```json
{
  "operation": "generate_token",
  "user_id": "123",
  "username": "john",
  "role": "user",
  "claims": {
    "custom_field": "value"
  }
}
```

#### validate_token
```json
{
  "operation": "validate_token",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### refresh_token
```json
{
  "operation": "refresh_token",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Password Authentication

#### register
```json
{
  "operation": "register",
  "email": "user@example.com",
  "password": "SecurePass123!",
  "username": "john",
  "profile": {
    "first_name": "John",
    "last_name": "Doe"
  }
}
```

#### login
```json
{
  "operation": "login",
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

### OAuth2 Operations

#### oauth_authorize_url
```json
{
  "operation": "oauth_authorize_url",
  "provider": "google"
}
```

#### oauth_callback
```json
{
  "operation": "oauth_callback",
  "provider": "google",
  "code": "auth_code_from_provider",
  "state": "csrf_state_token"
}
```

### Session Operations

#### create_session
```json
{
  "operation": "create_session",
  "user_id": "123",
  "metadata": {
    "ip_address": "192.168.1.1",
    "user_agent": "Mozilla/5.0"
  }
}
```

#### get_session
```json
{
  "operation": "get_session",
  "session_id": "session_token"
}
```

#### delete_session
```json
{
  "operation": "delete_session",
  "session_id": "session_token"
}
```

## Development Status

### ✅ Completed (Phase 1-2)
- [x] Research and architecture design
- [x] Directory structure
- [x] Configuration system
- [x] JWT manager (basic implementation)
- [x] Session manager (memory storage)
- [x] OAuth2 manager (structure)
- [x] OIDC manager (structure)
- [x] Operation handlers

### 🚧 In Progress (Phase 3)
- [ ] Complete OAuth2 provider implementations
- [ ] Complete OIDC user info extraction
- [ ] Password authentication implementation
- [ ] User management with database
- [ ] Rate limiting middleware
- [ ] Redis session storage
- [ ] Database session storage

### 📋 Planned (Phase 4-8)
- [ ] Database migrations
- [ ] Comprehensive tests (95% coverage target)
- [ ] Complete documentation
- [ ] Performance optimization
- [ ] Security hardening
- [ ] Load testing

## Documentation

- [Research & Architecture](docs/RESEARCH.md) - Comprehensive research and design document
- [API Documentation](docs/API.md) - Complete API reference (coming in Phase 6)
- [OAuth2 Flow Guide](docs/OAUTH2_FLOW.md) - OAuth2 integration guide (coming in Phase 6)
- [OIDC Guide](docs/OIDC_GUIDE.md) - OIDC setup guide (coming in Phase 6)
- [Configuration](docs/CONFIGURATION.md) - Detailed configuration reference (coming in Phase 6)
- [Migration Guide](docs/MIGRATION.md) - Migrating from auth v1.0 (coming in Phase 6)
- [Troubleshooting](docs/TROUBLESHOOTING.md) - Common issues and solutions (coming in Phase 6)

## Architecture

The plugin follows a **layered architecture**:

```
┌─────────────────────────────────────────────────────┐
│                  API Layer                          │
│  (Handlers, Operations)                             │
└─────────────────────────────────────────────────────┘
                        ↓
┌─────────────────────────────────────────────────────┐
│                Service Layer                        │
│  (OAuth2, OIDC, Session, User Management)           │
└─────────────────────────────────────────────────────┘
                        ↓
┌─────────────────────────────────────────────────────┐
│                  Core Layer                         │
│  (JWT, Crypto, Validation, Storage)                 │
└─────────────────────────────────────────────────────┘
```

## Performance Targets

- **Login**: < 100ms (excluding database)
- **Token Validation**: < 10ms
- **OAuth Callback**: < 200ms
- **Session Lookup**: < 5ms (with caching)
- **Concurrent Users**: 1000+ simultaneous logins
- **Token Refresh**: < 50ms

## Security

The plugin implements multiple security layers:

1. **CSRF Protection**: State parameter validation in OAuth2 flows
2. **Token Security**: Short-lived access tokens, secure refresh tokens
3. **Password Security**: bcrypt with configurable cost (10-14)
4. **Session Security**: Secure cookie flags, SameSite=Strict
5. **Rate Limiting**: Prevent brute force attacks
6. **Input Validation**: Sanitize all user inputs
7. **HTTPS Enforcement**: Optional HTTPS-only mode

## License

MIT License - See LICENSE file for details

## Contributing

This plugin is part of the GoMeta framework. For contribution guidelines, see the main [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Support

For issues and questions:
- GitHub Issues: https://github.com/kousha/gometa/issues
- Documentation: https://github.com/kousha/gometa/wiki
