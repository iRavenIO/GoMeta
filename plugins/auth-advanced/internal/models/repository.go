// Package models provides data storage for users and OAuth identities
package models

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"
	"time"
)

// UserRepository manages user storage
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id string) error
}

// OAuthRepository manages OAuth identity storage
type OAuthRepository interface {
	Create(ctx context.Context, identity *OAuthIdentity) error
	GetByProviderID(ctx context.Context, provider, providerID string) (*OAuthIdentity, error)
	GetByUserID(ctx context.Context, userID string) ([]*OAuthIdentity, error)
	Update(ctx context.Context, identity *OAuthIdentity) error
	Delete(ctx context.Context, id string) error
}

// MemoryUserRepository implements in-memory user storage
type MemoryUserRepository struct {
	users       map[string]*User
	emailIndex  map[string]string // email -> user ID
	mu          sync.RWMutex
}

// NewMemoryUserRepository creates a new in-memory user repository
func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{
		users:      make(map[string]*User),
		emailIndex: make(map[string]string),
	}
}

// Create creates a new user
func (r *MemoryUserRepository) Create(ctx context.Context, user *User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if email already exists
	if _, exists := r.emailIndex[user.Email]; exists {
		return fmt.Errorf("user with email %s already exists", user.Email)
	}

	// Generate ID if not provided
	if user.ID == "" {
		id, err := generateID()
		if err != nil {
			return fmt.Errorf("failed to generate user ID: %w", err)
		}
		user.ID = id
	}

	// Set timestamps
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	// Store user
	r.users[user.ID] = user
	r.emailIndex[user.Email] = user.ID

	return nil
}

// GetByID retrieves a user by ID
func (r *MemoryUserRepository) GetByID(ctx context.Context, id string) (*User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

// GetByEmail retrieves a user by email
func (r *MemoryUserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userID, exists := r.emailIndex[email]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	user, exists := r.users[userID]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

// Update updates a user
func (r *MemoryUserRepository) Update(ctx context.Context, user *User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[user.ID]; !exists {
		return fmt.Errorf("user not found")
	}

	// Update timestamp
	user.UpdatedAt = time.Now()

	// Update user
	r.users[user.ID] = user

	return nil
}

// Delete deletes a user
func (r *MemoryUserRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return fmt.Errorf("user not found")
	}

	// Remove from indexes
	delete(r.emailIndex, user.Email)
	delete(r.users, id)

	return nil
}

// MemoryOAuthRepository implements in-memory OAuth identity storage
type MemoryOAuthRepository struct {
	identities    map[string]*OAuthIdentity
	providerIndex map[string]string // "provider:providerID" -> identity ID
	userIndex     map[string][]string // userID -> []identity IDs
	mu            sync.RWMutex
}

// NewMemoryOAuthRepository creates a new in-memory OAuth repository
func NewMemoryOAuthRepository() *MemoryOAuthRepository {
	return &MemoryOAuthRepository{
		identities:    make(map[string]*OAuthIdentity),
		providerIndex: make(map[string]string),
		userIndex:     make(map[string][]string),
	}
}

// Create creates a new OAuth identity
func (r *MemoryOAuthRepository) Create(ctx context.Context, identity *OAuthIdentity) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Generate ID if not provided
	if identity.ID == "" {
		id, err := generateID()
		if err != nil {
			return fmt.Errorf("failed to generate identity ID: %w", err)
		}
		identity.ID = id
	}

	// Set timestamps
	now := time.Now()
	identity.CreatedAt = now
	identity.UpdatedAt = now

	// Create provider key
	providerKey := fmt.Sprintf("%s:%s", identity.Provider, identity.ProviderID)

	// Check if already exists
	if _, exists := r.providerIndex[providerKey]; exists {
		return fmt.Errorf("OAuth identity already exists for provider %s", identity.Provider)
	}

	// Store identity
	r.identities[identity.ID] = identity
	r.providerIndex[providerKey] = identity.ID

	// Update user index
	r.userIndex[identity.UserID] = append(r.userIndex[identity.UserID], identity.ID)

	return nil
}

// GetByProviderID retrieves an OAuth identity by provider and provider user ID
func (r *MemoryOAuthRepository) GetByProviderID(ctx context.Context, provider, providerID string) (*OAuthIdentity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	providerKey := fmt.Sprintf("%s:%s", provider, providerID)
	identityID, exists := r.providerIndex[providerKey]
	if !exists {
		return nil, fmt.Errorf("OAuth identity not found")
	}

	identity, exists := r.identities[identityID]
	if !exists {
		return nil, fmt.Errorf("OAuth identity not found")
	}

	return identity, nil
}

// GetByUserID retrieves all OAuth identities for a user
func (r *MemoryOAuthRepository) GetByUserID(ctx context.Context, userID string) ([]*OAuthIdentity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	identityIDs, exists := r.userIndex[userID]
	if !exists {
		return []*OAuthIdentity{}, nil
	}

	identities := make([]*OAuthIdentity, 0, len(identityIDs))
	for _, id := range identityIDs {
		if identity, exists := r.identities[id]; exists {
			identities = append(identities, identity)
		}
	}

	return identities, nil
}

// Update updates an OAuth identity
func (r *MemoryOAuthRepository) Update(ctx context.Context, identity *OAuthIdentity) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.identities[identity.ID]; !exists {
		return fmt.Errorf("OAuth identity not found")
	}

	// Update timestamp
	identity.UpdatedAt = time.Now()

	// Update identity
	r.identities[identity.ID] = identity

	return nil
}

// Delete deletes an OAuth identity
func (r *MemoryOAuthRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	identity, exists := r.identities[id]
	if !exists {
		return fmt.Errorf("OAuth identity not found")
	}

	// Remove from indexes
	providerKey := fmt.Sprintf("%s:%s", identity.Provider, identity.ProviderID)
	delete(r.providerIndex, providerKey)

	// Remove from user index
	if identityIDs, exists := r.userIndex[identity.UserID]; exists {
		newIDs := make([]string, 0, len(identityIDs)-1)
		for _, iID := range identityIDs {
			if iID != id {
				newIDs = append(newIDs, iID)
			}
		}
		r.userIndex[identity.UserID] = newIDs
	}

	delete(r.identities, id)

	return nil
}

// generateID generates a unique ID
func generateID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
