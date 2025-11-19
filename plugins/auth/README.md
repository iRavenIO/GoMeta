# GoMeta Auth Plugin

JWT-based authentication and authorization plugin for GoMeta applications.

## Features

- **JWT Token Generation**: Create secure JWT tokens with custom claims
- **Token Validation**: Validate and verify JWT tokens
- **Refresh Tokens**: Support for long-lived refresh tokens
- **Configurable**: Customizable token expiry, issuer, and secret key
- **Metrics**: Track token issuance and validation statistics

## Configuration

```yaml
plugins:
  - name: auth
    enabled: true
    settings:
      secret_key: "your-secret-key-min-16-chars"  # Auto-generated if not provided
      token_expiry: "24"                           # hours
      refresh_expiry: "168"                        # hours (7 days)
      issuer: "your-app-name"
```

## Operations

### Generate Token

```json
{
  "operation": "generate_token",
  "user_id": "123",
  "username": "john",
  "role": "admin",
  "claims": {
    "email": "john@example.com"
  }
}
```

**Response:**
```json
{
  "token": "eyJhbGc...",
  "refresh_token": "eyJhbGc...",
  "expires_in": 86400,
  "token_type": "Bearer"
}
```

### Validate Token

```json
{
  "operation": "validate_token",
  "token": "eyJhbGc..."
}
```

**Response:**
```json
{
  "valid": true,
  "claims": {
    "user_id": "123",
    "username": "john",
    "role": "admin",
    "exp": 1234567890
  }
}
```

### Refresh Token

```json
{
  "operation": "refresh_token",
  "refresh_token": "eyJhbGc..."
}
```

**Response:**
```json
{
  "token": "eyJhbGc...",
  "refresh_token": "eyJhbGc...",
  "expires_in": 86400,
  "token_type": "Bearer"
}
```

### Get Config

```json
{
  "operation": "get_config"
}
```

**Response:**
```json
{
  "token_expiry": 24,
  "refresh_expiry": 168,
  "issuer": "gometa",
  "algorithm": "HS256"
}
```

## Building

```bash
cd plugins/auth
go build -o auth-plugin
```

## Usage in Applications

The auth plugin can be integrated into your GoMeta applications to provide authentication middleware for protected routes.

## Security Notes

- Always use a strong, random secret key in production
- Store secret keys securely (environment variables, secrets manager)
- Use HTTPS in production to protect tokens in transit
- Implement token rotation and revocation for enhanced security
