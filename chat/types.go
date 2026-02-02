package chat

import (
	"time"

	"github.com/google/uuid"
)

// CreateConversationRequest represents the request to create a conversation
type CreateConversationRequest struct {
	Title string `json:"title,omitempty"`
	Model string `json:"model"`
}

// UpdateConversationRequest represents the request to update a conversation
type UpdateConversationRequest struct {
	Title *string `json:"title,omitempty"`
	Model *string `json:"model,omitempty"`
}

// ConversationResponse represents a conversation in API responses
type ConversationResponse struct {
	ID           uuid.UUID  `json:"id"`
	Title        string     `json:"title"`
	Model        string     `json:"model"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	ActiveLeafID *uuid.UUID `json:"active_leaf_id,omitempty"`
}

// ConversationListResponse represents a paginated list of conversations
type ConversationListResponse struct {
	Conversations []ConversationResponse `json:"conversations"`
	Total         int64                  `json:"total"`
	Page          int                    `json:"page"`
	PageSize      int                    `json:"page_size"`
}

// SendMessageRequest represents the request to send a message
type SendMessageRequest struct {
	Content  string     `json:"content"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"`
}

// EditMessageRequest represents the request to edit a message
type EditMessageRequest struct {
	Content string `json:"content"`
}

// MessageResponse represents a message in API responses
type MessageResponse struct {
	ID             uuid.UUID  `json:"id"`
	ConversationID uuid.UUID  `json:"conversation_id"`
	ParentID       *uuid.UUID `json:"parent_id,omitempty"`
	Role           string     `json:"role"`
	Content        string     `json:"content"`
	CreatedAt      time.Time  `json:"created_at"`
}

// MessagePathItem represents a message in the current conversation path
type MessagePathItem struct {
	ID           uuid.UUID  `json:"id"`
	ParentID     *uuid.UUID `json:"parent_id,omitempty"`
	Role         string     `json:"role"`
	Content      string     `json:"content"`
	CreatedAt    time.Time  `json:"created_at"`
	SiblingCount int        `json:"sibling_count"`
	SiblingIndex int        `json:"sibling_index"`
}

// MessagesResponse represents the message list for a conversation
type MessagesResponse struct {
	ConversationID uuid.UUID         `json:"conversation_id"`
	Messages       []MessagePathItem `json:"messages"`
}

// SwitchBranchRequest represents the request to switch to a different branch
type SwitchBranchRequest struct {
	MessageID    uuid.UUID `json:"message_id"`    // Current message to identify the branch point
	SiblingIndex int       `json:"sibling_index"` // Target branch index (0-based)
}

// RegenerateRequest represents the request to regenerate an assistant message
type RegenerateRequest struct {
	MessageID uuid.UUID `json:"message_id"` // The assistant message to regenerate
}

// WSMessageType represents WebSocket message types
type WSMessageType string

const (
	// Server to Client
	WSTypeConnect     WSMessageType = "connect"
	WSTypePong        WSMessageType = "pong"
	WSTypeError       WSMessageType = "error"
	WSTypeStreamStart WSMessageType = "stream_start"
	WSTypeStreamDelta WSMessageType = "stream_delta"
	WSTypeStreamEnd   WSMessageType = "stream_end"
	WSTypeTruncate    WSMessageType = "truncate"

	// Client to Server
	WSTypePing WSMessageType = "ping"
)

// WSMessage represents a WebSocket message
type WSMessage struct {
	Type      WSMessageType `json:"type"`
	RequestID string        `json:"request_id,omitempty"`
	Payload   interface{}   `json:"payload,omitempty"`
}

// WSConnectPayload represents the connect message payload
type WSConnectPayload struct {
	UserID   uuid.UUID `json:"user_id"`
	Username string    `json:"username"`
}

// WSErrorPayload represents the error message payload
type WSErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WSStreamStartPayload represents the stream_start message payload
type WSStreamStartPayload struct {
	ConversationID uuid.UUID  `json:"conversation_id"`
	MessageID      uuid.UUID  `json:"message_id"`
	ParentID       *uuid.UUID `json:"parent_id,omitempty"`
}

// WSStreamDeltaPayload represents the stream_delta message payload
type WSStreamDeltaPayload struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	MessageID      uuid.UUID `json:"message_id"`
	Delta          string    `json:"delta"`
}

// WSStreamEndPayload represents the stream_end message payload
type WSStreamEndPayload struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	MessageID      uuid.UUID `json:"message_id"`
	FullContent    string    `json:"full_content"`
}

// WSTruncatePayload represents the truncate message payload
// Used to notify clients to remove messages starting from a specific message
type WSTruncatePayload struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	FromMessageID  uuid.UUID `json:"from_message_id"`
}
