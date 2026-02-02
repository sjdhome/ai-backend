package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v5"

	"github.com/sjdhome/ai-backend/db/sqlc"
)

// RegisterRequest represents the request body for user registration
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginRequest represents the request body for user login
type LoginRequest struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name,omitempty"`
}

// RefreshRequest represents the request body for token refresh
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// TokenResponse represents the response containing tokens
type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TokenType    string    `json:"token_type"`
}

// UserResponse represents the user info response
type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

// SessionResponse represents a session in the list
type SessionResponse struct {
	ID         uuid.UUID `json:"id"`
	DeviceName *string   `json:"device_name,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	IsCurrent  bool      `json:"is_current"`
}

// handleRegister handles user registration
func (m *Module) handleRegister(c *echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Username == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "username and password are required")
	}

	if len(req.Username) < 3 || len(req.Username) > 50 {
		return echo.NewHTTPError(http.StatusBadRequest, "username must be between 3 and 50 characters")
	}

	if len(req.Password) < 8 {
		return echo.NewHTTPError(http.StatusBadRequest, "password must be at least 8 characters")
	}

	ctx := c.Request().Context()

	// Check if username exists
	exists, err := m.queries.UsernameExists(ctx, req.Username)
	if err != nil {
		m.logger.Error("failed to check username existence", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
	if exists {
		return echo.NewHTTPError(http.StatusConflict, "username already exists")
	}

	// Hash password
	passwordHash, err := m.HashPassword(req.Password)
	if err != nil {
		m.logger.Error("failed to hash password", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Create user
	now := time.Now()
	user, err := m.queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:           uuid.New(),
		Username:     req.Username,
		PasswordHash: passwordHash,
		CreatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
		UpdatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to create user", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusCreated, UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		CreatedAt: user.CreatedAt.Time,
	})
}

// handleLogin handles user login
func (m *Module) handleLogin(c *echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Username == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "username and password are required")
	}

	ctx := c.Request().Context()

	// Get user by username
	user, err := m.queries.GetUserByUsername(ctx, req.Username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
		}
		m.logger.Error("failed to get user", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Verify password
	valid, err := m.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil {
		m.logger.Error("failed to verify password", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
	if !valid {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
	}

	// Generate tokens
	accessToken, expiresAt, err := m.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		m.logger.Error("failed to generate access token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	rawRefreshToken, tokenHash, err := m.GenerateRefreshToken()
	if err != nil {
		m.logger.Error("failed to generate refresh token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Store refresh token
	now := time.Now()
	refreshExpiresAt := now.Add(m.config.RefreshTokenExpiry)

	var deviceName pgtype.Text
	if req.DeviceName != "" {
		deviceName = pgtype.Text{String: req.DeviceName, Valid: true}
	}

	_, err = m.queries.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{
		ID:         uuid.New(),
		UserID:     user.ID,
		TokenHash:  tokenHash,
		DeviceName: deviceName,
		ExpiresAt:  pgtype.Timestamptz{Time: refreshExpiresAt, Valid: true},
		CreatedAt:  pgtype.Timestamptz{Time: now, Valid: true},
		LastUsedAt: pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to create refresh token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefreshToken,
		ExpiresAt:    expiresAt,
		TokenType:    "Bearer",
	})
}

// handleRefresh handles token refresh
func (m *Module) handleRefresh(c *echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.RefreshToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "refresh_token is required")
	}

	ctx := c.Request().Context()

	// Hash the provided token
	tokenHash, err := HashRefreshToken(req.RefreshToken)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid refresh token format")
	}

	// Get the token from DB
	refreshToken, err := m.queries.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired refresh token")
		}
		m.logger.Error("failed to get refresh token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Get user
	user, err := m.queries.GetUserByID(ctx, refreshToken.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusUnauthorized, "user not found")
		}
		m.logger.Error("failed to get user", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Revoke the old refresh token
	if err := m.queries.RevokeRefreshToken(ctx, refreshToken.ID); err != nil {
		m.logger.Error("failed to revoke refresh token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Generate new tokens
	accessToken, expiresAt, err := m.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		m.logger.Error("failed to generate access token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	newRawRefreshToken, newTokenHash, err := m.GenerateRefreshToken()
	if err != nil {
		m.logger.Error("failed to generate refresh token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Store new refresh token with same device name
	now := time.Now()
	refreshExpiresAt := now.Add(m.config.RefreshTokenExpiry)

	_, err = m.queries.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{
		ID:         uuid.New(),
		UserID:     user.ID,
		TokenHash:  newTokenHash,
		DeviceName: refreshToken.DeviceName,
		ExpiresAt:  pgtype.Timestamptz{Time: refreshExpiresAt, Valid: true},
		CreatedAt:  pgtype.Timestamptz{Time: now, Valid: true},
		LastUsedAt: pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to create refresh token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRawRefreshToken,
		ExpiresAt:    expiresAt,
		TokenType:    "Bearer",
	})
}

// handleLogout handles user logout (revokes current session)
func (m *Module) handleLogout(c *echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.RefreshToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "refresh_token is required")
	}

	ctx := c.Request().Context()

	tokenHash, err := HashRefreshToken(req.RefreshToken)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid refresh token format")
	}

	if err := m.queries.RevokeRefreshTokenByHash(ctx, tokenHash); err != nil {
		m.logger.Error("failed to revoke refresh token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "logged out successfully"})
}

// handleLogoutAll handles logout from all sessions
func (m *Module) handleLogoutAll(c *echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	ctx := c.Request().Context()

	if err := m.queries.RevokeAllUserRefreshTokens(ctx, userID); err != nil {
		m.logger.Error("failed to revoke all refresh tokens", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "logged out from all sessions"})
}

// handleMe returns the current user's information
func (m *Module) handleMe(c *echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	ctx := c.Request().Context()

	user, err := m.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "user not found")
		}
		m.logger.Error("failed to get user", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		CreatedAt: user.CreatedAt.Time,
	})
}

// handleListSessions lists all active sessions for the current user
func (m *Module) handleListSessions(c *echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	ctx := c.Request().Context()

	tokens, err := m.queries.ListUserRefreshTokens(ctx, sqlc.ListUserRefreshTokensParams{
		UserID: userID,
		Limit:  100,
		Offset: 0,
	})
	if err != nil {
		m.logger.Error("failed to list refresh tokens", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	sessions := make([]SessionResponse, len(tokens))
	for i, token := range tokens {
		var deviceName *string
		if token.DeviceName.Valid {
			deviceName = &token.DeviceName.String
		}

		sessions[i] = SessionResponse{
			ID:         token.ID,
			DeviceName: deviceName,
			CreatedAt:  token.CreatedAt.Time,
			LastUsedAt: token.LastUsedAt.Time,
			ExpiresAt:  token.ExpiresAt.Time,
			IsCurrent:  false, // We don't track current session token in middleware
		}
	}

	return c.JSON(http.StatusOK, sessions)
}

// handleRevokeSession revokes a specific session
func (m *Module) handleRevokeSession(c *echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	sessionIDStr := c.Param("id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid session id")
	}

	ctx := c.Request().Context()

	// Get the session to verify ownership
	token, err := m.queries.GetRefreshTokenByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "session not found")
		}
		m.logger.Error("failed to get refresh token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Verify ownership
	if token.UserID != userID {
		return echo.NewHTTPError(http.StatusForbidden, "access denied")
	}

	// Revoke the session
	if err := m.queries.RevokeRefreshToken(ctx, sessionID); err != nil {
		m.logger.Error("failed to revoke refresh token", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "session revoked"})
}
