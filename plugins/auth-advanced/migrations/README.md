# Database Migrations

This directory contains database migrations for the auth-advanced plugin.

## Migration Files

| File | Description | Tables Created |
|------|-------------|----------------|
| `001_create_users_table.sql` | User accounts with email/password | `users`, `user_profiles` |
| `002_create_sessions_table.sql` | User sessions | `sessions` |
| `003_create_oauth_identities_table.sql` | OAuth2/OIDC provider linkage | `oauth_identities` |
| `004_create_refresh_tokens_table.sql` | Refresh tokens with rotation detection | `refresh_tokens` |
| `005_create_password_resets_table.sql` | Password reset requests | `password_resets` |

## Running Migrations

### PostgreSQL
```bash
# Run all migrations
for file in migrations/*.sql; do
    psql -U username -d database_name -f "$file"
done

# Run specific migration
psql -U username -d database_name -f migrations/001_create_users_table.sql
```

### MySQL
```bash
# Run all migrations
for file in migrations/*.sql; do
    mysql -u username -p database_name < "$file"
done

# Run specific migration
mysql -u username -p database_name < migrations/001_create_users_table.sql
```

### SQLite
```bash
# Run all migrations
for file in migrations/*.sql; do
    sqlite3 database.db < "$file"
done

# Run specific migration
sqlite3 database.db < migrations/001_create_users_table.sql
```

## Rollback

To rollback migrations, use the `rollback.sql` file:

```bash
# PostgreSQL
psql -U username -d database_name -f migrations/rollback.sql

# MySQL
mysql -u username -p database_name < migrations/rollback.sql

# SQLite
sqlite3 database.db < migrations/rollback.sql
```

## Schema Overview

### users
- Primary authentication table
- Stores email, password hash, role
- Indexed on email for fast lookups

### user_profiles
- Extended profile data
- JSONB metadata for flexibility
- One-to-one with users

### sessions
- Session-based authentication
- Configurable TTL
- Indexed on expires_at for cleanup

### oauth_identities
- Links users to OAuth providers
- Stores provider tokens (should be encrypted in production)
- Unique constraint on (provider, provider_user_id)

### refresh_tokens
- Refresh token rotation detection
- Family ID for token lineage tracking
- Revocation support

### password_resets
- Single-use reset tokens
- Short expiry (1 hour recommended)
- Audit trail with IP and user agent

## Security Considerations

1. **Password Storage**: Passwords are bcrypt hashed (never stored plain)
2. **Token Storage**: OAuth tokens should be encrypted at rest in production
3. **Refresh Tokens**: Hashed tokens with rotation detection
4. **Password Resets**: Single-use tokens with short expiry
5. **Indexes**: Optimized for common query patterns
6. **Foreign Keys**: Cascade deletes for data integrity

## Database Compatibility

These migrations are written for PostgreSQL but can be adapted for other databases:

### PostgreSQL (Primary Target)
- Full support including JSONB
- Comments supported
- All features available

### MySQL
- Replace `JSONB` with `JSON`
- Remove `COMMENT` statements (or convert to table comments)
- Replace `BOOLEAN` with `TINYINT(1)`

### SQLite
- Replace `JSONB` with `TEXT`
- Remove `COMMENT` statements
- Replace `TIMESTAMP` with `DATETIME`
- Foreign key constraints need to be enabled

## Migration Strategy

1. **Development**: Use in-memory storage (current default)
2. **Testing**: Run migrations on test database
3. **Staging**: Test migrations with production-like data
4. **Production**: Run migrations during maintenance window

## Future Enhancements

- [ ] Email verification tokens table
- [ ] Two-factor authentication table
- [ ] Audit log table
- [ ] Login history table
- [ ] API keys table
- [ ] Webhook subscriptions table
