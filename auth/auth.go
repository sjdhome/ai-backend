package auth

import (
	"log/slog"

	"github.com/labstack/echo/v5"

	"github.com/sjdhome/ai-backend/config"
	"github.com/sjdhome/ai-backend/db"
	"github.com/sjdhome/ai-backend/db/sqlc"
)

// Config is an alias for config.AuthConfig
type Config = config.AuthConfig

// Module represents the authentication module
type Module struct {
	db      *db.DB
	queries *sqlc.Queries
	config  Config
	logger  *slog.Logger
}

// New creates a new auth module instance
func New(database *db.DB, config Config, logger *slog.Logger) *Module {
	return &Module{
		db:      database,
		queries: database.Queries,
		config:  config,
		logger:  logger.With(slog.String("module", "auth")),
	}
}

// RegisterRoutes registers auth routes on the given Echo group
func (m *Module) RegisterRoutes(g *echo.Group) {
	// Public routes
	g.POST("/register", m.handleRegister)
	g.POST("/login", m.handleLogin)
	g.POST("/refresh", m.handleRefresh)

	// Logout requires refresh token in body but no auth header
	g.POST("/logout", m.handleLogout)

	// Protected routes (require access token)
	protected := g.Group("")
	protected.Use(m.RequireAuth())

	protected.POST("/logout-all", m.handleLogoutAll)
	protected.GET("/me", m.handleMe)
	protected.GET("/sessions", m.handleListSessions)
	protected.DELETE("/sessions/:id", m.handleRevokeSession)
}
