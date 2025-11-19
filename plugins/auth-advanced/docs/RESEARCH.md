# GoMeta Advanced Auth Plugin - Research & Architecture

## Phase 1: Research Summary

### 1. GoAuth Libraries Analysis

The "GoAuth" ecosystem in Go consists of these standard libraries:

#### 1.1 JWT - `github.com/golang-jwt/jwt/v5` (ALREADY IN USE)
- **Current Usage**: Basic JWT generation and validation
- **Supported Algorithms**: HS256, HS384, HS512, RS256, RS384, RS512, ES256, ES384, ES512
- **Features**:
  - Token signing and verification
  - Custom claims support
  - Token parsing and validation
  - Multiple signing methods

**Enhancement Plan**:
- Add RS256 and ES256 support for better security
- Implement token rotation
- Add token blacklisting/revocation
- Custom claims for roles and permissions

#### 1.2 OAuth2 - `golang.org/x/oauth2`
- **Purpose**: OAuth2 client implementation
- **Supported Flows**:
  - Authorization Code Flow
  - PKCE (Proof Key for Code Exchange)
  - Refresh Token Flow
  - Client Credentials Flow
- **Built-in Providers**:
  - Google (`google` package)
  - GitHub (`github` package)
  - Microsoft (`microsoft` package)
  - Generic OIDC providers

**Implementation Plan**:
- Implement Authorization Code Flow (most secure)
- Add PKCE support for mobile/SPA apps
- Create provider registry for easy extensibility
- Implement state parameter for CSRF protection

#### 1.3 OIDC - `github.com/coreos/go-oidc/v3/oidc`
- **Purpose**: OpenID Connect client implementation
- **Features**:
  - Provider discovery via `.well-known/openid-configuration`
  - ID token validation
  - UserInfo endpoint support
  - Claims extraction and validation
  - Multiple provider support

**Implementation Plan**:
- Auto-discovery of OIDC providers
- ID token validation with issuer and audience checks
- Claims mapping to GoMeta user model
- Support for custom OIDC providers

### 2. Existing Auth Plugin Analysis

#### Current Capabilities
```go
Operations:
- generate_token: Creates JWT access + refresh tokens
- validate_token: Validates JWT tokens
- refresh_token: Refreshes access tokens using refresh token
- get_config: Returns public configuration

Current Config:
- secret_key: HMAC secret
- token_expiry: Access token expiry (hours)
- refresh_expiry: Refresh token expiry (hours)
- issuer: Token issuer
- algorithm: Signing algorithm (HS256)
```

#### Integration Points
1. **Backward Compatibility**: Keep existing operations working
2. **Config Merging**: Extend AuthConfig without breaking changes
3. **Plugin Interface**: Implement all required methods
4. **Metrics**: Extend existing metrics (tokensIssued, tokensValid, tokensInvalid)

### 3. Architecture Design

#### 3.1 Layered Architecture

```
┌─────────────────────────────────────────────────────┐
│                  API Layer                          │
│  (Handlers, Routes, Middleware)                     │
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

#### 3.2 Plugin Integration with GoMeta

```
GoMeta Runtime
     ↓
Context (shared state)
     ↓
Auth Plugin Module
     ├── Initialize (load config)
     ├── Process (register routes/middleware)
     └── Execute (handle auth operations)
     ↓
Database (sessions, users, oauth_identities)
External APIs (OAuth providers)
```

#### 3.3 Dependency Flow

```
auth-advanced (Priority: Normal)
  ↓ depends on
database (Priority: Critical)
config (Priority: Critical)
logger (Priority: Critical)
```

### 4. Feature Mapping Matrix

| Feature | Existing Auth | Advanced Auth | Integration Approach | Test Strategy |
|---------|--------------|---------------|---------------------|---------------|
| JWT Generation | ✅ HS256 | ✅ HS256, RS256, ES256 | Extend generator with algorithm selection | Unit + Integration |
| JWT Validation | ✅ Basic | ✅ Enhanced (aud, sub, custom claims) | Enhance validator | Unit + Fuzzing |
| Token Refresh | ✅ Basic | ✅ With rotation detection | Add family_id tracking | Integration |
| OAuth2 Login | ❌ | ✅ Google, GitHub, Microsoft | New oauth2 package | E2E with providers |
| OIDC Support | ❌ | ✅ Full OIDC | New oidc package | E2E + Mock provider |
| Session Management | ❌ | ✅ Memory, Redis, DB | New session package | Integration |
| User Management | ❌ | ✅ CRUD + OAuth linking | New models package | Unit + Integration |
| Password Auth | ❌ | ✅ With bcrypt | New handlers | Integration + Security |
| Rate Limiting | ❌ | ✅ Per endpoint | Middleware | Load testing |
| CSRF Protection | ❌ | ✅ State parameter | OAuth flow | Security testing |

### 5. Configuration Strategy

#### Backward Compatible Config
```yaml
auth:
  # Existing config (v1.0)
  jwt:
    secret_key: ${JWT_SECRET}
    algorithm: HS256
    token_expiry: 24
    refresh_expiry: 168

  # New advanced features (v2.0)
  session:
    driver: memory  # memory, redis, database
    ttl: 3600

  password:
    min_length: 8
    require_uppercase: true

  oauth2:
    enabled: false  # Opt-in for backward compatibility
    providers:
      google:
        enabled: false
        client_id: ${GOOGLE_CLIENT_ID}
        client_secret: ${GOOGLE_CLIENT_SECRET}
```

### 6. Error Handling Strategy

Following GoMeta's error handling patterns:
- Use `errors.NewModuleError` for plugin errors
- Implement recovery strategies (Retry, Fallback, FailFast)
- Add structured logging with context
- Publish error events to EventBus

### 7. Event Publishing

Auth events to publish via GoMeta EventBus:
- `auth.login.success` - User logged in
- `auth.login.failed` - Login attempt failed
- `auth.register.success` - User registered
- `auth.oauth.callback` - OAuth callback received
- `auth.token.refreshed` - Token refreshed
- `auth.session.expired` - Session expired

### 8. Security Considerations

1. **CSRF Protection**: State parameter in OAuth2 flow
2. **Token Security**: Short-lived access tokens, secure refresh tokens
3. **Password Security**: bcrypt with cost 12
4. **Session Security**: Secure cookie flags, SameSite=Strict
5. **Rate Limiting**: Prevent brute force attacks
6. **Input Validation**: Sanitize all user inputs
7. **SQL Injection**: Use parameterized queries
8. **HTTPS Only**: Enforce HTTPS in production

### 9. Performance Targets

- **Login**: < 100ms (excluding database)
- **Token Validation**: < 10ms
- **OAuth Callback**: < 200ms
- **Session Lookup**: < 5ms (with caching)
- **Concurrent Users**: 1000+ simultaneous logins
- **Token Refresh**: < 50ms

### 10. Testing Strategy Summary

- **Unit Tests**: 95% coverage target
- **Integration Tests**: Full OAuth2 flows
- **E2E Tests**: Real provider integration (sandbox)
- **Security Tests**: OWASP Top 10
- **Load Tests**: 1000 concurrent users
- **Chaos Tests**: Network failures, provider outages

---

## Next Steps

1. ✅ Research complete
2. ⏭️ Create directory structure (Phase 2)
3. ⏭️ Setup go.mod with dependencies
4. ⏭️ Create plugin manifest
5. ⏭️ Implement core JWT enhancements
6. ⏭️ Implement OAuth2 flows
7. ⏭️ Implement OIDC integration
8. ⏭️ Create database migrations
9. ⏭️ Write tests
10. ⏭️ Write documentation
11. ⏭️ Create PR

**Estimated Total Effort**: 26-35 hours
**Target Completion**: Phased delivery over multiple sessions
