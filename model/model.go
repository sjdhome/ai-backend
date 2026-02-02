package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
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

// Scan implements the sql.Scanner interface for ConversationMetadata
func (m *ConversationMetadata) Scan(src interface{}) error {
	if src == nil {
		*m = ConversationMetadata{}
		return nil
	}

	var data []byte
	switch v := src.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("cannot scan type %T into ConversationMetadata", src)
	}

	return json.Unmarshal(data, m)
}

// Value implements the driver.Valuer interface for ConversationMetadata
func (m ConversationMetadata) Value() (driver.Value, error) {
	return json.Marshal(m)
}

// MessageMetadata holds extensible data for Message
type MessageMetadata struct {
	// Fields to be added as needed
}

// Scan implements the sql.Scanner interface for MessageMetadata
func (m *MessageMetadata) Scan(src interface{}) error {
	if src == nil {
		*m = MessageMetadata{}
		return nil
	}

	var data []byte
	switch v := src.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("cannot scan type %T into MessageMetadata", src)
	}

	return json.Unmarshal(data, m)
}

// Value implements the driver.Valuer interface for MessageMetadata
func (m MessageMetadata) Value() (driver.Value, error) {
	return json.Marshal(m)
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
