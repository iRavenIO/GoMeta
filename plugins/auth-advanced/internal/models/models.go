// Package models defines data models for the auth-advanced plugin
package models

import "time"

// User represents a registered user
type User struct {
	ID            string
	Email         string
	PasswordHash  string
	Username      string
	Role          string
	Profile       map[string]interface{}
	EmailVerified bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// OAuthIdentity links a user to an OAuth2/OIDC provider
type OAuthIdentity struct {
	ID           string
	UserID       string
	Provider     string // google, github, microsoft, oidc
	ProviderID   string // User ID from the provider
	Email        string
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// RefreshToken represents a refresh token
type RefreshToken struct {
	ID        string
	UserID    string
	Token     string
	FamilyID  string // For rotation detection
	ExpiresAt time.Time
	Revoked   bool
	CreatedAt time.Time
}

// PasswordReset represents a password reset request
type PasswordReset struct {
	ID        string
	UserID    string
	Token     string
	ExpiresAt time.Time
	Used      bool
	CreatedAt time.Time
}

// LoginAttempt tracks login attempts for rate limiting
type LoginAttempt struct {
	Email     string
	IPAddress string
	Timestamp time.Time
	Success   bool
}
