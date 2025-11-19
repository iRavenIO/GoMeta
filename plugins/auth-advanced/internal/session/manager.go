// Package session provides session management with multiple storage backends
package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"github.com/kousha/gometa/plugins/auth-advanced/internal/config"
)

// Session represents a user session
type Session struct {
	ID        string
	UserID    string
	CreatedAt time.Time
	ExpiresAt time.Time
	Metadata  map[string]interface{}
}

// Manager handles session storage and retrieval
type Manager struct {
	config  config.SessionConfig
	storage Storage
}

// Storage defines the interface for session storage backends
type Storage interface {
	Create(ctx context.Context, session *Session) error
	Get(ctx context.Context, sessionID string) (*Session, error)
	Delete(ctx context.Context, sessionID string) error
	DeleteByUserID(ctx context.Context, userID string) error
	HealthCheck(ctx context.Context) error
	Close() error
}

// NewManager creates a new session manager
func NewManager(cfg config.SessionConfig) (*Manager, error) {
	var storage Storage
	var err error

	switch cfg.Driver {
	case "memory":
		storage = NewMemoryStorage()
	case "redis":
		storage, err = NewRedisStorage(cfg.RedisURL)
		if err != nil {
			return nil, fmt.Errorf("failed to create Redis storage: %w", err)
		}
	case "database":
		storage, err = NewDatabaseStorage()
		if err != nil {
			return nil, fmt.Errorf("failed to create database storage: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported session driver: %s", cfg.Driver)
	}

	return &Manager{
		config:  cfg,
		storage: storage,
	}, nil
}

// Create creates a new session
func (m *Manager) Create(ctx context.Context, userID string, metadata map[string]interface{}) (*Session, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}

	session := &Session{
		ID:        sessionID,
		UserID:    userID,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(time.Duration(m.config.TTL) * time.Second),
		Metadata:  metadata,
	}

	if err := m.storage.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to store session: %w", err)
	}

	return session, nil
}

// Get retrieves a session by ID
func (m *Manager) Get(ctx context.Context, sessionID string) (*Session, error) {
	session, err := m.storage.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// Check if session is expired
	if time.Now().After(session.ExpiresAt) {
		_ = m.storage.Delete(ctx, sessionID)
		return nil, fmt.Errorf("session expired")
	}

	return session, nil
}

// Delete deletes a session
func (m *Manager) Delete(ctx context.Context, sessionID string) error {
	return m.storage.Delete(ctx, sessionID)
}

// DeleteByUserID deletes all sessions for a user (logout all devices)
func (m *Manager) DeleteByUserID(ctx context.Context, userID string) error {
	return m.storage.DeleteByUserID(ctx, userID)
}

// HealthCheck checks the session storage health
func (m *Manager) HealthCheck(ctx context.Context) error {
	return m.storage.HealthCheck(ctx)
}

// Close closes the session storage
func (m *Manager) Close() error {
	return m.storage.Close()
}

// generateSessionID generates a cryptographically secure session ID
func generateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// MemoryStorage implements in-memory session storage
type MemoryStorage struct {
	sessions map[string]*Session
	mu       sync.RWMutex
}

// NewMemoryStorage creates a new in-memory storage
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		sessions: make(map[string]*Session),
	}
}

// Create stores a session in memory
func (s *MemoryStorage) Create(ctx context.Context, session *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.ID] = session
	return nil
}

// Get retrieves a session from memory
func (s *MemoryStorage) Get(ctx context.Context, sessionID string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[sessionID]
	if !ok {
		return nil, fmt.Errorf("session not found")
	}

	return session, nil
}

// Delete removes a session from memory
func (s *MemoryStorage) Delete(ctx context.Context, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
	return nil
}

// DeleteByUserID removes all sessions for a user from memory
func (s *MemoryStorage) DeleteByUserID(ctx context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, session := range s.sessions {
		if session.UserID == userID {
			delete(s.sessions, id)
		}
	}

	return nil
}

// HealthCheck checks memory storage health
func (s *MemoryStorage) HealthCheck(ctx context.Context) error {
	return nil
}

// Close closes memory storage (no-op)
func (s *MemoryStorage) Close() error {
	return nil
}

// RedisStorage implements Redis-based session storage (placeholder)
type RedisStorage struct {
	url string
	// TODO: Add Redis client in Phase 3
}

// NewRedisStorage creates a new Redis storage
func NewRedisStorage(url string) (*RedisStorage, error) {
	// TODO: Implement Redis connection in Phase 3
	return &RedisStorage{url: url}, nil
}

// Create stores a session in Redis
func (s *RedisStorage) Create(ctx context.Context, session *Session) error {
	// TODO: Implement Redis storage in Phase 3
	return fmt.Errorf("Redis storage not yet implemented")
}

// Get retrieves a session from Redis
func (s *RedisStorage) Get(ctx context.Context, sessionID string) (*Session, error) {
	// TODO: Implement Redis retrieval in Phase 3
	return nil, fmt.Errorf("Redis storage not yet implemented")
}

// Delete removes a session from Redis
func (s *RedisStorage) Delete(ctx context.Context, sessionID string) error {
	// TODO: Implement Redis deletion in Phase 3
	return fmt.Errorf("Redis storage not yet implemented")
}

// DeleteByUserID removes all sessions for a user from Redis
func (s *RedisStorage) DeleteByUserID(ctx context.Context, userID string) error {
	// TODO: Implement Redis deletion by user ID in Phase 3
	return fmt.Errorf("Redis storage not yet implemented")
}

// HealthCheck checks Redis connection health
func (s *RedisStorage) HealthCheck(ctx context.Context) error {
	// TODO: Implement Redis health check in Phase 3
	return fmt.Errorf("Redis storage not yet implemented")
}

// Close closes Redis connection
func (s *RedisStorage) Close() error {
	// TODO: Implement Redis close in Phase 3
	return nil
}

// DatabaseStorage implements database-based session storage (placeholder)
type DatabaseStorage struct {
	// TODO: Add database connection in Phase 3
}

// NewDatabaseStorage creates a new database storage
func NewDatabaseStorage() (*DatabaseStorage, error) {
	// TODO: Implement database connection in Phase 3
	return &DatabaseStorage{}, nil
}

// Create stores a session in database
func (s *DatabaseStorage) Create(ctx context.Context, session *Session) error {
	// TODO: Implement database storage in Phase 3
	return fmt.Errorf("Database storage not yet implemented")
}

// Get retrieves a session from database
func (s *DatabaseStorage) Get(ctx context.Context, sessionID string) (*Session, error) {
	// TODO: Implement database retrieval in Phase 3
	return nil, fmt.Errorf("Database storage not yet implemented")
}

// Delete removes a session from database
func (s *DatabaseStorage) Delete(ctx context.Context, sessionID string) error {
	// TODO: Implement database deletion in Phase 3
	return fmt.Errorf("Database storage not yet implemented")
}

// DeleteByUserID removes all sessions for a user from database
func (s *DatabaseStorage) DeleteByUserID(ctx context.Context, userID string) error {
	// TODO: Implement database deletion by user ID in Phase 3
	return fmt.Errorf("Database storage not yet implemented")
}

// HealthCheck checks database connection health
func (s *DatabaseStorage) HealthCheck(ctx context.Context) error {
	// TODO: Implement database health check in Phase 3
	return fmt.Errorf("Database storage not yet implemented")
}

// Close closes database connection
func (s *DatabaseStorage) Close() error {
	// TODO: Implement database close in Phase 3
	return nil
}
