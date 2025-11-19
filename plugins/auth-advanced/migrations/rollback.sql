-- Rollback all migrations for auth-advanced plugin
-- WARNING: This will delete all data in the auth tables
-- Use with caution!

-- Drop tables in reverse order of creation (respecting foreign key constraints)

DROP TABLE IF EXISTS password_resets;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS oauth_identities;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS user_profiles;
DROP TABLE IF EXISTS users;

-- Migration rollback complete
-- All auth-advanced tables have been removed
