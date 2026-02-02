package app

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/sjdhome/ai-backend/aimodel"
	"github.com/sjdhome/ai-backend/auth"
	"github.com/sjdhome/ai-backend/chat"
	"github.com/sjdhome/ai-backend/db"
	versionmw "github.com/sjdhome/ai-backend/middleware"
)

// App represents the application instance
type App struct {
	config   Config
	logger   *slog.Logger
	echo     *echo.Echo
	server   *http.Server
	db       *db.DB
	auth     *auth.Module
	chat     *chat.Module
	registry *aimodel.Registry
}

// New creates and initializes a new App instance
func New(ctx context.Context, config Config, logger *slog.Logger) (*App, error) {
	app := &App{
		config: config,
		logger: logger.With(slog.String("module", "app")),
	}

	if err := app.init(ctx); err != nil {
		return nil, err
	}

	return app, nil
}

// init initializes all components
func (a *App) init(ctx context.Context) error {
	// Run database migrations
	a.logger.Info("running database migrations")
	if err := db.RunMigrations(a.config.Database.URL, a.logger); err != nil {
		return err
	}

	// Initialize database connection
	database, err := db.New(ctx, a.config.Database)
	if err != nil {
		return err
	}
	a.db = database
	a.logger.Info("database connection established")

	// Initialize AI model registry
	a.registry = aimodel.NewRegistry()

	// Initialize auth module
	a.auth = auth.New(a.db, a.config.Auth, a.logger)

	// Initialize chat module
	a.chat = chat.New(a.db, a.auth, a.registry, a.config.Chat, a.logger)

	// Initialize Echo
	a.echo = echo.New()
	a.setupMiddleware()
	a.setupRoutes()

	return nil
}

// setupMiddleware configures Echo middleware
func (a *App) setupMiddleware() {
	a.echo.Use(middleware.RequestID())
	a.echo.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:       true,
		LogURI:          true,
		LogMethod:       true,
		LogLatency:      true,
		LogRemoteIP:     true,
		LogUserAgent:    true,
		LogRequestID:    true,
		LogResponseSize: true,
		HandleError:     true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			attrs := []slog.Attr{
				slog.String("id", v.RequestID),
				slog.String("remote_ip", v.RemoteIP),
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.String("user_agent", v.UserAgent),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.Int64("bytes_out", v.ResponseSize),
			}
			if v.Error != nil {
				attrs = append(attrs, slog.String("error", v.Error.Error()))
			}
			a.logger.LogAttrs(c.Request().Context(), slog.LevelInfo, "request", attrs...)
			return nil
		},
	}))
}

// setupRoutes configures all routes
func (a *App) setupRoutes() {
	// Root route
	a.echo.GET("/", a.handleIndex)

	// Auth routes
	a.auth.RegisterRoutes(a.echo.Group("/auth"))

	// API routes with version middleware
	api := a.echo.Group("/api")
	api.Use(versionmw.APIVersion())

	// Chat routes
	a.chat.RegisterRoutes(api)
}

// handleIndex handles the root endpoint
func (a *App) handleIndex(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"hello": "world",
	})
}

// Start starts the HTTP server
func (a *App) Start() error {
	a.logger.Info("starting server", slog.String("address", a.config.Server.Address))

	a.server = &http.Server{
		Addr:    a.config.Server.Address,
		Handler: a.echo,
	}

	if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown(ctx context.Context) error {
	a.logger.Info("shutting down server")

	// Shutdown HTTP server
	if a.server != nil {
		if err := a.server.Shutdown(ctx); err != nil {
			a.logger.Error("failed to shutdown server", slog.String("error", err.Error()))
		}
	}

	// Close database connection
	if a.db != nil {
		a.db.Close()
		a.logger.Info("database connection closed")
	}

	return nil
}

// DB returns the database instance
func (a *App) DB() *db.DB {
	return a.db
}

// Auth returns the auth module
func (a *App) Auth() *auth.Module {
	return a.auth
}

// Chat returns the chat module
func (a *App) Chat() *chat.Module {
	return a.chat
}

// Registry returns the AI model registry
func (a *App) Registry() *aimodel.Registry {
	return a.registry
}
