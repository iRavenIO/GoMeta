-- Migration: Create password_resets table
-- Description: Tracks password reset requests
-- Version: 005
-- Created: 2025-11-19

-- Create password_resets table
CREATE TABLE IF NOT EXISTS password_resets (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    token_hash VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    used BOOLEAN NOT NULL DEFAULT FALSE,
    used_at TIMESTAMP,
    ip_address VARCHAR(45),
    user_agent TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Create indexes for performance
CREATE INDEX idx_password_resets_user_id ON password_resets(user_id);
CREATE INDEX idx_password_resets_token_hash ON password_resets(token_hash);
CREATE INDEX idx_password_resets_expires_at ON password_resets(expires_at);
CREATE INDEX idx_password_resets_used ON password_resets(used);

-- Comments for documentation
COMMENT ON TABLE password_resets IS 'Password reset requests';
COMMENT ON COLUMN password_resets.id IS 'Unique reset request identifier';
COMMENT ON COLUMN password_resets.user_id IS 'Reference to user requesting reset';
COMMENT ON COLUMN password_resets.token_hash IS 'Hash of the reset token (sent via email)';
COMMENT ON COLUMN password_resets.expires_at IS 'When this reset token expires (typically 1 hour)';
COMMENT ON COLUMN password_resets.used IS 'Whether this token has been used';
COMMENT ON COLUMN password_resets.used_at IS 'When this token was used';
COMMENT ON COLUMN password_resets.ip_address IS 'IP address of requester (for audit)';
COMMENT ON COLUMN password_resets.user_agent IS 'User agent of requester (for audit)';

-- Security notes:
-- - Tokens should be single-use (marked as used after consumption)
-- - Tokens expire after 1 hour for security
-- - All unused tokens for a user should be invalidated when password is changed
-- - Token hash stored, not plain token (token sent via email)
