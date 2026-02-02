package chat

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v5"

	"github.com/sjdhome/ai-backend/auth"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// In production, this should check against allowed origins
		return true
	},
}

// WSClient represents a WebSocket client connection
type WSClient struct {
	conn     *websocket.Conn
	userID   uuid.UUID
	username string
	send     chan []byte
	module   *Module
}

// handleWebSocket handles WebSocket connections
func (m *Module) handleWebSocket(c *echo.Context) error {
	// Try to get user from middleware context first (if auth middleware was applied)
	userID, ok := auth.GetUserID(c)
	username, _ := auth.GetUsername(c)

	if !ok {
		// Try to authenticate from query parameter (for WebSocket clients that can't set headers)
		token := c.QueryParam("token")
		if token == "" {
			return echo.NewHTTPError(http.StatusUnauthorized, "missing authentication")
		}

		claims, err := m.auth.ValidateAccessToken(token)
		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired token")
		}

		userID = claims.UserID
		username = claims.Username
	}

	// Configure upgrader
	upgrader.ReadBufferSize = m.config.WSReadBufferSize
	upgrader.WriteBufferSize = m.config.WSWriteBufferSize

	// Upgrade connection
	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		m.logger.Error("failed to upgrade websocket", "error", err)
		return err
	}

	client := &WSClient{
		conn:     conn,
		userID:   userID,
		username: username,
		send:     make(chan []byte, 256),
		module:   m,
	}

	// Start client goroutines
	go client.writePump()
	go client.readPump()

	// Send connect message
	client.sendMessage(WSMessage{
		Type: WSTypeConnect,
		Payload: WSConnectPayload{
			UserID:   userID,
			Username: username,
		},
	})

	return nil
}

// readPump pumps messages from the WebSocket connection
func (c *WSClient) readPump() {
	defer func() {
		c.conn.Close()
		close(c.send)
	}()

	c.conn.SetReadLimit(c.module.config.WSMaxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(c.module.config.WSPongTimeout))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(c.module.config.WSPongTimeout))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.module.logger.Error("websocket error", "error", err)
			}
			break
		}

		c.handleMessage(message)
	}
}

// writePump pumps messages to the WebSocket connection
func (c *WSClient) writePump() {
	ticker := time.NewTicker(c.module.config.WSPingInterval)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(c.module.config.WSWriteTimeout))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current WebSocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(c.module.config.WSWriteTimeout))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage handles incoming WebSocket messages
func (c *WSClient) handleMessage(data []byte) {
	var msg WSMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		c.sendError(msg.RequestID, "invalid_message", "invalid message format")
		return
	}

	switch msg.Type {
	case WSTypePing:
		c.sendMessage(WSMessage{
			Type:      WSTypePong,
			RequestID: msg.RequestID,
		})

	default:
		c.sendError(msg.RequestID, "unknown_type", "unknown message type")
	}
}

// sendMessage sends a WebSocket message to the client
func (c *WSClient) sendMessage(msg WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		c.module.logger.Error("failed to marshal message", "error", err)
		return
	}

	select {
	case c.send <- data:
	default:
		// Channel full, client is too slow
		c.module.logger.Warn("client send channel full, dropping message")
	}
}

// sendError sends an error message to the client
func (c *WSClient) sendError(requestID, code, message string) {
	c.sendMessage(WSMessage{
		Type:      WSTypeError,
		RequestID: requestID,
		Payload: WSErrorPayload{
			Code:    code,
			Message: message,
		},
	})
}
