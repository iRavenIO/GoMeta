// Package middleware provides authentication middleware
package middleware

import (
	"fmt"
	"sync"
	"time"

	"github.com/kousha/gometa/plugins/auth-advanced/internal/config"
)

// RateLimiter implements rate limiting for login attempts
type RateLimiter struct {
	config   config.RateLimitingConfig
	attempts map[string][]time.Time
	mu       sync.RWMutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(cfg config.RateLimitingConfig) *RateLimiter {
	rl := &RateLimiter{
		config:   cfg,
		attempts: make(map[string][]time.Time),
	}

	// Start cleanup goroutine
	go rl.cleanup()

	return rl
}

// CheckLimit checks if a key (email or IP) has exceeded the rate limit
func (rl *RateLimiter) CheckLimit(key string) error {
	if !rl.config.Enabled {
		return nil
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-time.Duration(rl.config.WindowSeconds) * time.Second)

	// Get attempts for this key
	attempts, exists := rl.attempts[key]
	if !exists {
		return nil
	}

	// Count attempts in current window
	validAttempts := make([]time.Time, 0)
	for _, attempt := range attempts {
		if attempt.After(windowStart) {
			validAttempts = append(validAttempts, attempt)
		}
	}

	// Update attempts
	rl.attempts[key] = validAttempts

	// Check if limit exceeded
	if len(validAttempts) >= rl.config.LoginAttempts {
		return fmt.Errorf("rate limit exceeded: too many login attempts, please try again later")
	}

	return nil
}

// RecordAttempt records a login attempt
func (rl *RateLimiter) RecordAttempt(key string) {
	if !rl.config.Enabled {
		return
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.attempts[key] = append(rl.attempts[key], time.Now())
}

// Reset resets the rate limit for a key
func (rl *RateLimiter) Reset(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	delete(rl.attempts, key)
}

// cleanup periodically removes old attempts
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(time.Duration(rl.config.WindowSeconds) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()

		now := time.Now()
		windowStart := now.Add(-time.Duration(rl.config.WindowSeconds) * time.Second)

		for key, attempts := range rl.attempts {
			validAttempts := make([]time.Time, 0)
			for _, attempt := range attempts {
				if attempt.After(windowStart) {
					validAttempts = append(validAttempts, attempt)
				}
			}

			if len(validAttempts) == 0 {
				delete(rl.attempts, key)
			} else {
				rl.attempts[key] = validAttempts
			}
		}

		rl.mu.Unlock()
	}
}
