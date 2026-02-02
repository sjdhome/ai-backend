package app

import (
	"github.com/sjdhome/ai-backend/auth"
	"github.com/sjdhome/ai-backend/chat"
	"github.com/sjdhome/ai-backend/db"
)

// Config holds the application configuration
type Config struct {
	// Server configuration
	Address string

	// Database configuration
	Database db.Config

	// Module configurations
	Auth auth.Config
	Chat chat.Config
}

// DefaultConfig returns a Config with sensible defaults
func DefaultConfig(databaseURL, jwtSecret string) Config {
	return Config{
		Address:  ":8080",
		Database: db.DefaultConfig(databaseURL),
		Auth:     auth.DefaultConfig(jwtSecret),
		Chat:     chat.DefaultConfig(),
	}
}
