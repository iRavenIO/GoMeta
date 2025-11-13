package middleware

import (
	"net/http"
	"strings"

	"github.com/kousha/gometa/plugins/auth/shared/jwt"
	"github.com/labstack/echo/v4"
)

const (
	// ContextKeyUser is the key for storing user claims in context
	ContextKeyUser = "user"
)

// Config holds JWT middleware configuration
type Config struct {
	TokenManager *jwt.TokenManager
	Skipper      func(c echo.Context) bool
}

// JWTAuth returns JWT authentication middleware
func JWTAuth(config Config) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Skip if skipper returns true
			if config.Skipper != nil && config.Skipper(c) {
				return next(c)
			}

			// Extract token from Authorization header
			auth := c.Request().Header.Get("Authorization")
			if auth == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
			}

			// Check Bearer prefix
			parts := strings.SplitN(auth, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
			}

			tokenString := parts[1]

			// Verify token
			claims, err := config.TokenManager.Verify(tokenString)
			if err != nil {
				if err == jwt.ErrExpiredToken {
					return echo.NewHTTPError(http.StatusUnauthorized, "token expired")
				}
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}

			// Store claims in context
			c.Set(ContextKeyUser, claims)

			return next(c)
		}
	}
}

// RequireRole returns middleware that requires specific role
func RequireRole(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get user from context
			user, ok := c.Get(ContextKeyUser).(*jwt.Claims)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
			}

			// Check if user has required role
			for _, role := range roles {
				if user.Role == role {
					return next(c)
				}
			}

			return echo.NewHTTPError(http.StatusForbidden, "insufficient permissions")
		}
	}
}

// GetUser extracts user claims from context
func GetUser(c echo.Context) (*jwt.Claims, error) {
	user, ok := c.Get(ContextKeyUser).(*jwt.Claims)
	if !ok {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "user not found in context")
	}
	return user, nil
}
