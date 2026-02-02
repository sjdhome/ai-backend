package auth

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

// Context keys for storing auth information
type contextKey string

const (
	UserIDKey   contextKey = "user_id"
	UsernameKey contextKey = "username"
)

// RequireAuth is a middleware that requires a valid access token
func (m *Module) RequireAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
			}

			tokenString := parts[1]
			claims, err := m.ValidateAccessToken(tokenString)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired token")
			}

			// Store user info in context
			c.Set(string(UserIDKey), claims.UserID)
			c.Set(string(UsernameKey), claims.Username)

			return next(c)
		}
	}
}

// GetUserID retrieves the user ID from the Echo context
func GetUserID(c *echo.Context) (uuid.UUID, bool) {
	userID, ok := c.Get(string(UserIDKey)).(uuid.UUID)
	return userID, ok
}

// GetUsername retrieves the username from the Echo context
func GetUsername(c *echo.Context) (string, bool) {
	username, ok := c.Get(string(UsernameKey)).(string)
	return username, ok
}
