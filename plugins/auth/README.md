# plugins/auth - Authentication Plugin

## Overview

The `auth` plugin adds authentication and authorization capabilities to generated applications.

## Features

- JWT token authentication
- Session management
- Role-based access control (RBAC)
- OAuth2 integration
- Password hashing and validation

## Configuration

```yaml
# gometa.yaml
plugins:
  auth:
    enabled: true
    provider: "jwt"  # jwt, session, oauth
    secret: "${AUTH_SECRET}"
```

## Generated Code

- Auth middleware
- Login/logout handlers
- User authentication service
- Token validation

## Usage

```bash
gometa plugin enable auth
gometa compile
```

## See Also

- [../README.md](../README.md) - Plugin system
- [../../modules/policy/](../../modules/policy/) - Access policies
