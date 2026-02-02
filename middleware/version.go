package middleware

import (
	"strconv"

	"github.com/labstack/echo/v5"
)

// Version header names
const (
	HeaderAPIVersion = "X-API-Version"
)

// Context key for storing API version
type contextKey string

const (
	APIVersionKey contextKey = "api_version"
)

// CurrentVersion is the latest API version
const CurrentVersion = 1

// APIVersion middleware extracts the API version from the X-API-Version header.
// If not specified, the latest version is used.
func APIVersion() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			version := CurrentVersion

			versionHeader := c.Request().Header.Get(HeaderAPIVersion)
			if versionHeader != "" {
				if v, err := strconv.Atoi(versionHeader); err == nil && v > 0 {
					version = v
				}
			}

			// Store version in context
			c.Set(string(APIVersionKey), version)

			// Add version to response header
			c.Response().Header().Set(HeaderAPIVersion, strconv.Itoa(version))

			return next(c)
		}
	}
}

// GetAPIVersion retrieves the API version from the Echo context.
// Returns the current version if not set.
func GetAPIVersion(c *echo.Context) int {
	version, ok := c.Get(string(APIVersionKey)).(int)
	if !ok {
		return CurrentVersion
	}
	return version
}
