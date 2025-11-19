-- Migration: Create oauth_identities table
-- Description: Links user accounts to OAuth2/OIDC providers
-- Version: 003
-- Created: 2025-11-19

-- Create oauth_identities table
CREATE TABLE IF NOT EXISTS oauth_identities (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    provider VARCHAR(50) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    access_token TEXT,
    refresh_token TEXT,
    expires_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(provider, provider_user_id)
);

-- Create indexes for performance
CREATE INDEX idx_oauth_identities_user_id ON oauth_identities(user_id);
CREATE INDEX idx_oauth_identities_provider ON oauth_identities(provider);
CREATE INDEX idx_oauth_identities_email ON oauth_identities(email);
CREATE UNIQUE INDEX idx_oauth_identities_provider_user ON oauth_identities(provider, provider_user_id);

-- Comments for documentation
COMMENT ON TABLE oauth_identities IS 'OAuth2/OIDC provider identities linked to users';
COMMENT ON COLUMN oauth_identities.id IS 'Unique identity identifier';
COMMENT ON COLUMN oauth_identities.user_id IS 'Reference to user account';
COMMENT ON COLUMN oauth_identities.provider IS 'OAuth provider (google, github, microsoft, oidc)';
COMMENT ON COLUMN oauth_identities.provider_user_id IS 'User ID from the OAuth provider';
COMMENT ON COLUMN oauth_identities.email IS 'Email from OAuth provider';
COMMENT ON COLUMN oauth_identities.access_token IS 'OAuth access token (encrypted in production)';
COMMENT ON COLUMN oauth_identities.refresh_token IS 'OAuth refresh token (encrypted in production)';
COMMENT ON COLUMN oauth_identities.expires_at IS 'When access token expires';
