package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// ConversationMetadata holds extensible data for Conversation
type ConversationMetadata struct {
	// BranchSelections maps parent_id to selected child message_id
	// Key is parent_id (or "root" for messages with nil parent)
	// Value is the selected message_id under that parent
	BranchSelections map[string]string `json:"branch_selections,omitempty"`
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
