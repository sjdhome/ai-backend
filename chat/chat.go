package chat

import (
	"log/slog"

	"github.com/labstack/echo/v5"

	"github.com/sjdhome/ai-backend/aimodel"
	"github.com/sjdhome/ai-backend/auth"
	"github.com/sjdhome/ai-backend/config"
	"github.com/sjdhome/ai-backend/db"
	"github.com/sjdhome/ai-backend/db/sqlc"
)

// Config is an alias for config.ChatConfig
type Config = config.ChatConfig

// Module represents the chat module
type Module struct {
	db       *db.DB
	queries  *sqlc.Queries
	config   Config
	logger   *slog.Logger
	auth     *auth.Module
	registry *aimodel.Registry
}

// New creates a new chat module instance
func New(database *db.DB, authModule *auth.Module, registry *aimodel.Registry, config Config, logger *slog.Logger) *Module {
	return &Module{
		db:       database,
		queries:  database.Queries,
		config:   config,
		logger:   logger.With(slog.String("module", "chat")),
		auth:     authModule,
		registry: registry,
	}
}

// RegisterRoutes registers chat routes on the given Echo group
func (m *Module) RegisterRoutes(g *echo.Group) {
	// All routes require authentication
	g.Use(m.auth.RequireAuth())

	// Model routes
	g.GET("/models", m.handleListModels)

	// Conversation routes
	g.POST("/conversations", m.handleCreateConversation)
	g.GET("/conversations", m.handleListConversations)
	g.GET("/conversations/:id", m.handleGetConversation)
	g.PATCH("/conversations/:id", m.handleUpdateConversation)
	g.DELETE("/conversations/:id", m.handleDeleteConversation)

	// Message routes
	g.GET("/conversations/:id/messages", m.handleGetMessages)
	g.POST("/conversations/:id/messages", m.handleSendMessage)
	g.POST("/conversations/:id/messages/:messageId/edit", m.handleEditMessage)

	// Branch routes
	g.POST("/conversations/:id/switch-branch", m.handleSwitchBranch)

	// Regenerate route
	g.POST("/conversations/:id/regenerate", m.handleRegenerate)

	// WebSocket route
	g.GET("/ws", m.handleWebSocket)
}
