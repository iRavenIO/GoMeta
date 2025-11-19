-- Migration: Create users table
-- Description: Stores user accounts with email/password authentication
-- Version: 001
-- Created: 2025-11-19

-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(255) PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255),
    username VARCHAR(255),
    role VARCHAR(50) NOT NULL DEFAULT 'user',
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for performance
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_created_at ON users(created_at);

-- Create user_profiles table for additional profile data
CREATE TABLE IF NOT EXISTS user_profiles (
    user_id VARCHAR(255) PRIMARY KEY,
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    display_name VARCHAR(255),
    picture_url TEXT,
    bio TEXT,
    metadata JSONB,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Comments for documentation
COMMENT ON TABLE users IS 'User accounts with email/password authentication';
COMMENT ON COLUMN users.id IS 'Unique user identifier (base64 encoded random)';
COMMENT ON COLUMN users.email IS 'User email address (unique, indexed)';
COMMENT ON COLUMN users.password_hash IS 'bcrypt hashed password (nullable for OAuth-only users)';
COMMENT ON COLUMN users.username IS 'Optional username/display name';
COMMENT ON COLUMN users.role IS 'User role (user, admin, etc.)';
COMMENT ON COLUMN users.email_verified IS 'Whether email has been verified';

COMMENT ON TABLE user_profiles IS 'Extended user profile data';
COMMENT ON COLUMN user_profiles.metadata IS 'Additional profile data as JSON';
