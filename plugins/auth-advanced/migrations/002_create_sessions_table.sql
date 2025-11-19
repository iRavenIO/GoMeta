-- Migration: Create sessions table
-- Description: Stores user sessions for session management
-- Version: 002
-- Created: 2025-11-19

-- Create sessions table
CREATE TABLE IF NOT EXISTS sessions (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,
    metadata JSONB,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Create indexes for performance
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
CREATE INDEX idx_sessions_created_at ON sessions(created_at);

-- Comments for documentation
COMMENT ON TABLE sessions IS 'User sessions for session-based authentication';
COMMENT ON COLUMN sessions.id IS 'Unique session identifier (base64 encoded random)';
COMMENT ON COLUMN sessions.user_id IS 'Reference to user who owns this session';
COMMENT ON COLUMN sessions.expires_at IS 'When this session expires (indexed for cleanup)';
COMMENT ON COLUMN sessions.metadata IS 'Session metadata (IP, user agent, etc.) as JSON';
