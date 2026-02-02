package chat

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sjdhome/ai-backend/config"
	"github.com/sjdhome/ai-backend/db/sqlc"
	"github.com/sjdhome/ai-backend/model"
)

func TestDefaultChatConfig(t *testing.T) {
	cfg := config.DefaultChatConfig()

	if cfg.DefaultModel == "" {
		t.Error("DefaultModel should not be empty")
	}

	if cfg.MaxMessageLength <= 0 {
		t.Error("MaxMessageLength should be positive")
	}

	if cfg.MaxTitleLength <= 0 {
		t.Error("MaxTitleLength should be positive")
	}

	if cfg.DefaultPageSize <= 0 {
		t.Error("DefaultPageSize should be positive")
	}

	if cfg.MaxPageSize <= 0 {
		t.Error("MaxPageSize should be positive")
	}

	if cfg.DefaultPageSize > cfg.MaxPageSize {
		t.Error("DefaultPageSize should not exceed MaxPageSize")
	}

	if cfg.WSPingInterval <= 0 {
		t.Error("WSPingInterval should be positive")
	}

	if cfg.WSPongTimeout <= 0 {
		t.Error("WSPongTimeout should be positive")
	}
}

func TestBuildMessagePath(t *testing.T) {
	m := &Module{}

	t.Run("empty messages", func(t *testing.T) {
		path := m.buildMessagePath([]sqlc.Message{}, model.ConversationMetadata{})
		if len(path) != 0 {
			t.Errorf("path should be empty, got %d", len(path))
		}
	})

	t.Run("single message", func(t *testing.T) {
		rootID := uuid.Must(uuid.NewV7())
		messages := []sqlc.Message{
			{
				ID:             rootID,
				ConversationID: uuid.Must(uuid.NewV7()),
				ParentID:       uuid.NullUUID{},
				Role:           sqlc.MessageRoleUser,
				Content:        "Hello",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
		}

		path := m.buildMessagePath(messages, model.ConversationMetadata{})
		if len(path) != 1 {
			t.Fatalf("expected 1 message, got %d", len(path))
		}

		if path[0].ID != rootID {
			t.Errorf("expected ID %v, got %v", rootID, path[0].ID)
		}

		if path[0].SiblingCount != 1 {
			t.Errorf("expected sibling_count 1, got %d", path[0].SiblingCount)
		}

		if path[0].SiblingIndex != 0 {
			t.Errorf("expected sibling_index 0, got %d", path[0].SiblingIndex)
		}
	})

	t.Run("linear conversation", func(t *testing.T) {
		rootID := uuid.Must(uuid.NewV7())
		childID := uuid.Must(uuid.NewV7())
		grandchildID := uuid.Must(uuid.NewV7())
		convID := uuid.Must(uuid.NewV7())

		messages := []sqlc.Message{
			{
				ID:             rootID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{},
				Role:           sqlc.MessageRoleUser,
				Content:        "User 1",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
			{
				ID:             childID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{UUID: rootID, Valid: true},
				Role:           sqlc.MessageRoleAssistant,
				Content:        "Assistant 1",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
			{
				ID:             grandchildID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{UUID: childID, Valid: true},
				Role:           sqlc.MessageRoleUser,
				Content:        "User 2",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
		}

		path := m.buildMessagePath(messages, model.ConversationMetadata{})
		if len(path) != 3 {
			t.Fatalf("expected 3 messages, got %d", len(path))
		}

		if path[0].ID != rootID {
			t.Errorf("expected first ID %v, got %v", rootID, path[0].ID)
		}
		if path[1].ID != childID {
			t.Errorf("expected second ID %v, got %v", childID, path[1].ID)
		}
		if path[2].ID != grandchildID {
			t.Errorf("expected third ID %v, got %v", grandchildID, path[2].ID)
		}
	})

	t.Run("branching with default selection", func(t *testing.T) {
		rootID := uuid.Must(uuid.NewV7())
		branch1ID := uuid.Must(uuid.NewV7())
		branch2ID := uuid.Must(uuid.NewV7())
		convID := uuid.Must(uuid.NewV7())

		messages := []sqlc.Message{
			{
				ID:             rootID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{},
				Role:           sqlc.MessageRoleUser,
				Content:        "Hello",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
			{
				ID:             branch1ID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{UUID: rootID, Valid: true},
				Role:           sqlc.MessageRoleAssistant,
				Content:        "Response 1",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
			{
				ID:             branch2ID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{UUID: rootID, Valid: true},
				Role:           sqlc.MessageRoleAssistant,
				Content:        "Response 2",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
		}

		path := m.buildMessagePath(messages, model.ConversationMetadata{})
		if len(path) != 2 {
			t.Fatalf("expected 2 messages, got %d", len(path))
		}

		// Second message should show it has siblings
		if path[1].SiblingCount != 2 {
			t.Errorf("expected sibling_count 2, got %d", path[1].SiblingCount)
		}

		// Default should be first sibling (index 0)
		if path[1].SiblingIndex != 0 {
			t.Errorf("expected sibling_index 0, got %d", path[1].SiblingIndex)
		}

		if path[1].ID != branch1ID {
			t.Errorf("expected branch1 ID %v, got %v", branch1ID, path[1].ID)
		}
	})

	t.Run("branching with explicit selection", func(t *testing.T) {
		rootID := uuid.Must(uuid.NewV7())
		branch1ID := uuid.Must(uuid.NewV7())
		branch2ID := uuid.Must(uuid.NewV7())
		convID := uuid.Must(uuid.NewV7())

		messages := []sqlc.Message{
			{
				ID:             rootID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{},
				Role:           sqlc.MessageRoleUser,
				Content:        "Hello",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
			{
				ID:             branch1ID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{UUID: rootID, Valid: true},
				Role:           sqlc.MessageRoleAssistant,
				Content:        "Response 1",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
			{
				ID:             branch2ID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{UUID: rootID, Valid: true},
				Role:           sqlc.MessageRoleAssistant,
				Content:        "Response 2",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
		}

		// Select branch2
		metadata := model.ConversationMetadata{
			BranchSelections: map[string]string{
				rootID.String(): branch2ID.String(),
			},
		}

		path := m.buildMessagePath(messages, metadata)
		if len(path) != 2 {
			t.Fatalf("expected 2 messages, got %d", len(path))
		}

		// Should have selected branch2
		if path[1].ID != branch2ID {
			t.Errorf("expected branch2 ID %v, got %v", branch2ID, path[1].ID)
		}

		if path[1].SiblingIndex != 1 {
			t.Errorf("expected sibling_index 1, got %d", path[1].SiblingIndex)
		}
	})

	t.Run("multiple root branches", func(t *testing.T) {
		root1ID := uuid.Must(uuid.NewV7())
		root2ID := uuid.Must(uuid.NewV7())
		convID := uuid.Must(uuid.NewV7())

		messages := []sqlc.Message{
			{
				ID:             root1ID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{},
				Role:           sqlc.MessageRoleUser,
				Content:        "Root 1",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
			{
				ID:             root2ID,
				ConversationID: convID,
				ParentID:       uuid.NullUUID{},
				Role:           sqlc.MessageRoleUser,
				Content:        "Root 2",
				CreatedAt:      pgtype.Timestamptz{Valid: true},
			},
		}

		// Select root2
		metadata := model.ConversationMetadata{
			BranchSelections: map[string]string{
				"root": root2ID.String(),
			},
		}

		path := m.buildMessagePath(messages, metadata)
		if len(path) != 1 {
			t.Fatalf("expected 1 message, got %d", len(path))
		}

		if path[0].ID != root2ID {
			t.Errorf("expected root2 ID %v, got %v", root2ID, path[0].ID)
		}

		if path[0].SiblingCount != 2 {
			t.Errorf("expected sibling_count 2, got %d", path[0].SiblingCount)
		}
	})
}

func TestWSMessageTypes(t *testing.T) {
	// Verify message type constants are defined correctly
	types := []WSMessageType{
		WSTypeConnect,
		WSTypePong,
		WSTypeError,
		WSTypeStreamStart,
		WSTypeStreamDelta,
		WSTypeStreamEnd,
		WSTypeTruncate,
		WSTypePing,
	}

	for _, typ := range types {
		if typ == "" {
			t.Error("message type should not be empty")
		}
	}
}
