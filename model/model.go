package model

import (
	"time"

	"github.com/google/uuid"
)

// Role defines the message sender type
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// ConversationMetadata holds extensible data for Conversation
type ConversationMetadata struct {
	// Fields to be added as needed
}

// MessageMetadata holds extensible data for Message
type MessageMetadata struct {
	// Fields to be added as needed
}

// Conversation represents a chat session
type Conversation struct {
	ID           uuid.UUID            `json:"id"` // UUIDv7
	Title        string               `json:"title"`
	Model        string               `json:"model"`
	Metadata     ConversationMetadata `json:"metadata"`
	CreatedAt    time.Time            `json:"createdAt"`
	UpdatedAt    time.Time            `json:"updatedAt"`
	DeletedAt    *time.Time           `json:"deletedAt,omitempty"`
	ActiveLeafID *uuid.UUID           `json:"activeLeafId,omitempty"` // UUIDv7
}

// Message represents a single message in a conversation
type Message struct {
	ID             uuid.UUID       `json:"id"`                 // UUIDv7
	ConversationID uuid.UUID       `json:"conversationId"`     // UUIDv7
	ParentID       *uuid.UUID      `json:"parentId,omitempty"` // UUIDv7
	Role           Role            `json:"role"`
	Content        string          `json:"content"`
	Metadata       MessageMetadata `json:"metadata"`
	CreatedAt      time.Time       `json:"createdAt"`
	DeletedAt      *time.Time      `json:"deletedAt,omitempty"`
}
