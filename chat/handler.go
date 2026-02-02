package chat

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v5"

	"github.com/sjdhome/ai-backend/auth"
	"github.com/sjdhome/ai-backend/db/sqlc"
	"github.com/sjdhome/ai-backend/model"
)

// handleListModels returns the list of available AI models
func (m *Module) handleListModels(c *echo.Context) error {
	models := m.registry.List()
	return c.JSON(http.StatusOK, models)
}

// handleCreateConversation creates a new conversation
func (m *Module) handleCreateConversation(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	var req CreateConversationRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Use default model if not specified
	if req.Model == "" {
		req.Model = m.config.DefaultModel
	}

	// Validate model
	if !m.registry.Exists(req.Model) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid model")
	}

	// Validate title length
	if len(req.Title) > m.config.MaxTitleLength {
		return echo.NewHTTPError(http.StatusBadRequest, "title too long")
	}

	// Default title
	if req.Title == "" {
		req.Title = "New Conversation"
	}

	ctx := c.Request().Context()
	now := time.Now()

	conv, err := m.queries.CreateConversationWithUser(ctx, sqlc.CreateConversationWithUserParams{
		ID:        uuid.Must(uuid.NewV7()),
		Title:     req.Title,
		Model:     req.Model,
		Metadata:  model.ConversationMetadata{},
		CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
		UpdatedAt: pgtype.Timestamptz{Time: now, Valid: true},
		UserID:    uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to create conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusCreated, ConversationResponse{
		ID:        conv.ID,
		Title:     conv.Title,
		Model:     conv.Model,
		CreatedAt: conv.CreatedAt.Time,
		UpdatedAt: conv.UpdatedAt.Time,
	})
}

// handleListConversations lists conversations for the authenticated user
func (m *Module) handleListConversations(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	// Parse pagination parameters
	page := 1
	pageSize := m.config.DefaultPageSize

	if p := c.QueryParam("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}

	if ps := c.QueryParam("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v > 0 {
			pageSize = v
			if pageSize > m.config.MaxPageSize {
				pageSize = m.config.MaxPageSize
			}
		}
	}

	offset := (page - 1) * pageSize

	ctx := c.Request().Context()

	// Get conversations
	conversations, err := m.queries.ListConversationsByUser(ctx, sqlc.ListConversationsByUserParams{
		UserID: uuid.NullUUID{UUID: userID, Valid: true},
		Limit:  int32(pageSize),
		Offset: int32(offset),
	})
	if err != nil {
		m.logger.Error("failed to list conversations", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Get total count
	total, err := m.queries.CountConversationsByUser(ctx, uuid.NullUUID{UUID: userID, Valid: true})
	if err != nil {
		m.logger.Error("failed to count conversations", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Convert to response format
	convResponses := make([]ConversationResponse, len(conversations))
	for i, conv := range conversations {
		var activeLeafID *uuid.UUID
		if conv.ActiveLeafID.Valid {
			activeLeafID = &conv.ActiveLeafID.UUID
		}

		convResponses[i] = ConversationResponse{
			ID:           conv.ID,
			Title:        conv.Title,
			Model:        conv.Model,
			CreatedAt:    conv.CreatedAt.Time,
			UpdatedAt:    conv.UpdatedAt.Time,
			ActiveLeafID: activeLeafID,
		}
	}

	return c.JSON(http.StatusOK, ConversationListResponse{
		Conversations: convResponses,
		Total:         total,
		Page:          page,
		PageSize:      pageSize,
	})
}

// handleGetConversation gets a single conversation
func (m *Module) handleGetConversation(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	convIDStr := c.Param("id")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid conversation id")
	}

	ctx := c.Request().Context()

	conv, err := m.queries.GetConversationByUser(ctx, sqlc.GetConversationByUserParams{
		ID:     convID,
		UserID: uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "conversation not found")
		}
		m.logger.Error("failed to get conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	var activeLeafID *uuid.UUID
	if conv.ActiveLeafID.Valid {
		activeLeafID = &conv.ActiveLeafID.UUID
	}

	return c.JSON(http.StatusOK, ConversationResponse{
		ID:           conv.ID,
		Title:        conv.Title,
		Model:        conv.Model,
		CreatedAt:    conv.CreatedAt.Time,
		UpdatedAt:    conv.UpdatedAt.Time,
		ActiveLeafID: activeLeafID,
	})
}

// handleUpdateConversation updates a conversation
func (m *Module) handleUpdateConversation(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	convIDStr := c.Param("id")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid conversation id")
	}

	var req UpdateConversationRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate that at least one field is being updated
	if req.Title == nil && req.Model == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "no fields to update")
	}

	ctx := c.Request().Context()

	// Get the existing conversation to verify ownership
	conv, err := m.queries.GetConversationByUser(ctx, sqlc.GetConversationByUserParams{
		ID:     convID,
		UserID: uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "conversation not found")
		}
		m.logger.Error("failed to get conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Apply updates
	title := conv.Title
	modelID := conv.Model

	if req.Title != nil {
		if len(*req.Title) > m.config.MaxTitleLength {
			return echo.NewHTTPError(http.StatusBadRequest, "title too long")
		}
		title = *req.Title
	}

	if req.Model != nil {
		if !m.registry.Exists(*req.Model) {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid model")
		}
		modelID = *req.Model
	}

	// Update the conversation
	updatedConv, err := m.queries.UpdateConversation(ctx, sqlc.UpdateConversationParams{
		ID:       convID,
		Title:    title,
		Model:    modelID,
		Metadata: conv.Metadata,
	})
	if err != nil {
		m.logger.Error("failed to update conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	var activeLeafID *uuid.UUID
	if updatedConv.ActiveLeafID.Valid {
		activeLeafID = &updatedConv.ActiveLeafID.UUID
	}

	return c.JSON(http.StatusOK, ConversationResponse{
		ID:           updatedConv.ID,
		Title:        updatedConv.Title,
		Model:        updatedConv.Model,
		CreatedAt:    updatedConv.CreatedAt.Time,
		UpdatedAt:    updatedConv.UpdatedAt.Time,
		ActiveLeafID: activeLeafID,
	})
}

// handleDeleteConversation soft deletes a conversation
func (m *Module) handleDeleteConversation(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	convIDStr := c.Param("id")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid conversation id")
	}

	ctx := c.Request().Context()

	// Verify ownership
	_, err = m.queries.GetConversationByUser(ctx, sqlc.GetConversationByUserParams{
		ID:     convID,
		UserID: uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "conversation not found")
		}
		m.logger.Error("failed to get conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Soft delete
	if err := m.queries.SoftDeleteConversation(ctx, convID); err != nil {
		m.logger.Error("failed to delete conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "conversation deleted"})
}

// handleGetMessages returns the current message path for a conversation
func (m *Module) handleGetMessages(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	convIDStr := c.Param("id")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid conversation id")
	}

	ctx := c.Request().Context()

	// Verify ownership and get conversation
	conv, err := m.queries.GetConversationByUser(ctx, sqlc.GetConversationByUserParams{
		ID:     convID,
		UserID: uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "conversation not found")
		}
		m.logger.Error("failed to get conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Get all messages for the conversation
	messages, err := m.queries.ListMessagesByConversation(ctx, convID)
	if err != nil {
		m.logger.Error("failed to list messages", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Build the current message path based on branch selections
	path := m.buildMessagePath(messages, conv.Metadata)

	return c.JSON(http.StatusOK, MessagesResponse{
		ConversationID: convID,
		Messages:       path,
	})
}

// parentKey returns the key for branch selections map
func parentKey(parentID uuid.NullUUID) string {
	if !parentID.Valid {
		return "root"
	}
	return parentID.UUID.String()
}

// buildMessagePath builds the current conversation path based on branch selections
func (m *Module) buildMessagePath(messages []sqlc.Message, metadata model.ConversationMetadata) []MessagePathItem {
	if len(messages) == 0 {
		return []MessagePathItem{}
	}

	// Group messages by parent_id
	childrenByParent := make(map[string][]sqlc.Message)
	for _, msg := range messages {
		key := parentKey(msg.ParentID)
		childrenByParent[key] = append(childrenByParent[key], msg)
	}

	// Build the path by following branch selections
	var path []MessagePathItem
	currentParentKey := "root"

	for {
		siblings := childrenByParent[currentParentKey]
		if len(siblings) == 0 {
			break
		}

		// Find the selected message for this parent
		var selectedMsg *sqlc.Message
		selectedIndex := 0

		if metadata.BranchSelections != nil {
			if selectedID, ok := metadata.BranchSelections[currentParentKey]; ok {
				for i, msg := range siblings {
					if msg.ID.String() == selectedID {
						selectedMsg = &siblings[i]
						selectedIndex = i
						break
					}
				}
			}
		}

		// Default to first sibling if no selection or selection not found
		if selectedMsg == nil {
			selectedMsg = &siblings[0]
			selectedIndex = 0
		}

		var parentID *uuid.UUID
		if selectedMsg.ParentID.Valid {
			parentID = &selectedMsg.ParentID.UUID
		}

		path = append(path, MessagePathItem{
			ID:           selectedMsg.ID,
			ParentID:     parentID,
			Role:         string(selectedMsg.Role),
			Content:      selectedMsg.Content,
			CreatedAt:    selectedMsg.CreatedAt.Time,
			SiblingCount: len(siblings),
			SiblingIndex: selectedIndex,
		})

		// Move to the next level
		currentParentKey = selectedMsg.ID.String()
	}

	return path
}

// handleSwitchBranch switches to a different branch in the conversation
func (m *Module) handleSwitchBranch(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	convIDStr := c.Param("id")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid conversation id")
	}

	var req SwitchBranchRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	ctx := c.Request().Context()

	// Verify ownership and get conversation
	conv, err := m.queries.GetConversationByUser(ctx, sqlc.GetConversationByUserParams{
		ID:     convID,
		UserID: uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "conversation not found")
		}
		m.logger.Error("failed to get conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Get the reference message to find its siblings
	refMsg, err := m.queries.GetMessage(ctx, req.MessageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "message not found")
		}
		m.logger.Error("failed to get message", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	if refMsg.ConversationID != convID {
		return echo.NewHTTPError(http.StatusBadRequest, "message does not belong to conversation")
	}

	// Get all messages to find siblings
	messages, err := m.queries.ListMessagesByConversation(ctx, convID)
	if err != nil {
		m.logger.Error("failed to list messages", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Find siblings (messages with same parent_id)
	pKey := parentKey(refMsg.ParentID)
	var siblings []sqlc.Message
	for _, msg := range messages {
		if parentKey(msg.ParentID) == pKey {
			siblings = append(siblings, msg)
		}
	}

	// Validate sibling_index
	if req.SiblingIndex < 0 || req.SiblingIndex >= len(siblings) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid sibling_index")
	}

	// Get the target message at the specified index
	targetMsg := siblings[req.SiblingIndex]

	// Update branch selections
	metadata := conv.Metadata
	if metadata.BranchSelections == nil {
		metadata.BranchSelections = make(map[string]string)
	}

	metadata.BranchSelections[pKey] = targetMsg.ID.String()

	// Update the conversation metadata
	_, err = m.queries.UpdateConversation(ctx, sqlc.UpdateConversationParams{
		ID:       convID,
		Title:    conv.Title,
		Model:    conv.Model,
		Metadata: metadata,
	})
	if err != nil {
		m.logger.Error("failed to update conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Return the updated message path (reuse messages from above)
	path := m.buildMessagePath(messages, metadata)

	return c.JSON(http.StatusOK, MessagesResponse{
		ConversationID: convID,
		Messages:       path,
	})
}

// handleSendMessage sends a new message in a conversation
func (m *Module) handleSendMessage(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	convIDStr := c.Param("id")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid conversation id")
	}

	var req SendMessageRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "content is required")
	}

	if len(req.Content) > m.config.MaxMessageLength {
		return echo.NewHTTPError(http.StatusBadRequest, "content too long")
	}

	ctx := c.Request().Context()

	// Verify conversation ownership
	_, err = m.queries.GetConversationByUser(ctx, sqlc.GetConversationByUserParams{
		ID:     convID,
		UserID: uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "conversation not found")
		}
		m.logger.Error("failed to get conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Validate parent message if provided
	var parentID uuid.NullUUID
	if req.ParentID != nil {
		parentMsg, err := m.queries.GetMessage(ctx, *req.ParentID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return echo.NewHTTPError(http.StatusBadRequest, "parent message not found")
			}
			m.logger.Error("failed to get parent message", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
		}

		if parentMsg.ConversationID != convID {
			return echo.NewHTTPError(http.StatusBadRequest, "parent message does not belong to conversation")
		}

		parentID = uuid.NullUUID{UUID: *req.ParentID, Valid: true}
	}

	// Create the message
	now := time.Now()
	msg, err := m.queries.CreateMessage(ctx, sqlc.CreateMessageParams{
		ID:             uuid.Must(uuid.NewV7()),
		ConversationID: convID,
		ParentID:       parentID,
		Role:           sqlc.MessageRoleUser,
		Content:        req.Content,
		Metadata:       model.MessageMetadata{},
		CreatedAt:      pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to create message", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Update active_leaf_id
	_, err = m.queries.UpdateConversationActiveLeaf(ctx, sqlc.UpdateConversationActiveLeafParams{
		ID:           convID,
		ActiveLeafID: uuid.NullUUID{UUID: msg.ID, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to update active leaf", "error", err)
		// Don't fail the request for this
	}

	var msgParentID *uuid.UUID
	if msg.ParentID.Valid {
		msgParentID = &msg.ParentID.UUID
	}

	return c.JSON(http.StatusCreated, MessageResponse{
		ID:             msg.ID,
		ConversationID: msg.ConversationID,
		ParentID:       msgParentID,
		Role:           string(msg.Role),
		Content:        msg.Content,
		CreatedAt:      msg.CreatedAt.Time,
	})
}

// handleEditMessage edits a message by creating a new branch
func (m *Module) handleEditMessage(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	convIDStr := c.Param("id")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid conversation id")
	}

	messageIDStr := c.Param("messageId")
	messageID, err := uuid.Parse(messageIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid message id")
	}

	var req EditMessageRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "content is required")
	}

	if len(req.Content) > m.config.MaxMessageLength {
		return echo.NewHTTPError(http.StatusBadRequest, "content too long")
	}

	ctx := c.Request().Context()

	// Verify conversation ownership
	_, err = m.queries.GetConversationByUser(ctx, sqlc.GetConversationByUserParams{
		ID:     convID,
		UserID: uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "conversation not found")
		}
		m.logger.Error("failed to get conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Get the original message
	originalMsg, err := m.queries.GetMessage(ctx, messageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "message not found")
		}
		m.logger.Error("failed to get message", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	if originalMsg.ConversationID != convID {
		return echo.NewHTTPError(http.StatusBadRequest, "message does not belong to conversation")
	}

	// Create a new message as a sibling (same parent as original)
	now := time.Now()
	newMsg, err := m.queries.CreateMessage(ctx, sqlc.CreateMessageParams{
		ID:             uuid.Must(uuid.NewV7()),
		ConversationID: convID,
		ParentID:       originalMsg.ParentID,
		Role:           originalMsg.Role,
		Content:        req.Content,
		Metadata:       model.MessageMetadata{},
		CreatedAt:      pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to create message", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Update active_leaf_id
	_, err = m.queries.UpdateConversationActiveLeaf(ctx, sqlc.UpdateConversationActiveLeafParams{
		ID:           convID,
		ActiveLeafID: uuid.NullUUID{UUID: newMsg.ID, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to update active leaf", "error", err)
		// Don't fail the request for this
	}

	var msgParentID *uuid.UUID
	if newMsg.ParentID.Valid {
		msgParentID = &newMsg.ParentID.UUID
	}

	return c.JSON(http.StatusCreated, MessageResponse{
		ID:             newMsg.ID,
		ConversationID: newMsg.ConversationID,
		ParentID:       msgParentID,
		Role:           string(newMsg.Role),
		Content:        newMsg.Content,
		CreatedAt:      newMsg.CreatedAt.Time,
	})
}

// handleRegenerate regenerates an assistant message by creating a new sibling
func (m *Module) handleRegenerate(c *echo.Context) error {
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	convIDStr := c.Param("id")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid conversation id")
	}

	var req RegenerateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	ctx := c.Request().Context()

	// Verify conversation ownership and get conversation
	conv, err := m.queries.GetConversationByUser(ctx, sqlc.GetConversationByUserParams{
		ID:     convID,
		UserID: uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "conversation not found")
		}
		m.logger.Error("failed to get conversation", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Get the original message
	originalMsg, err := m.queries.GetMessage(ctx, req.MessageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "message not found")
		}
		m.logger.Error("failed to get message", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	if originalMsg.ConversationID != convID {
		return echo.NewHTTPError(http.StatusBadRequest, "message does not belong to conversation")
	}

	// Only assistant messages can be regenerated
	if originalMsg.Role != sqlc.MessageRoleAssistant {
		return echo.NewHTTPError(http.StatusBadRequest, "only assistant messages can be regenerated")
	}

	// Create a new assistant message as a sibling (same parent as original)
	// Content is empty initially, will be filled by AI streaming
	now := time.Now()
	newMsg, err := m.queries.CreateMessage(ctx, sqlc.CreateMessageParams{
		ID:             uuid.Must(uuid.NewV7()),
		ConversationID: convID,
		ParentID:       originalMsg.ParentID,
		Role:           sqlc.MessageRoleAssistant,
		Content:        "", // Empty, will be streamed
		Metadata:       model.MessageMetadata{},
		CreatedAt:      pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to create message", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	// Update branch selection to point to new message
	metadata := conv.Metadata
	if metadata.BranchSelections == nil {
		metadata.BranchSelections = make(map[string]string)
	}
	pKey := parentKey(originalMsg.ParentID)
	metadata.BranchSelections[pKey] = newMsg.ID.String()

	_, err = m.queries.UpdateConversation(ctx, sqlc.UpdateConversationParams{
		ID:       convID,
		Title:    conv.Title,
		Model:    conv.Model,
		Metadata: metadata,
	})
	if err != nil {
		m.logger.Error("failed to update conversation metadata", "error", err)
		// Don't fail the request for this
	}

	// Update active_leaf_id
	_, err = m.queries.UpdateConversationActiveLeaf(ctx, sqlc.UpdateConversationActiveLeafParams{
		ID:           convID,
		ActiveLeafID: uuid.NullUUID{UUID: newMsg.ID, Valid: true},
	})
	if err != nil {
		m.logger.Error("failed to update active leaf", "error", err)
		// Don't fail the request for this
	}

	// TODO: Trigger AI generation via WebSocket
	// This will send truncate notification and stream the new response

	var msgParentID *uuid.UUID
	if newMsg.ParentID.Valid {
		msgParentID = &newMsg.ParentID.UUID
	}

	return c.JSON(http.StatusCreated, MessageResponse{
		ID:             newMsg.ID,
		ConversationID: newMsg.ConversationID,
		ParentID:       msgParentID,
		Role:           string(newMsg.Role),
		Content:        newMsg.Content,
		CreatedAt:      newMsg.CreatedAt.Time,
	})
}
