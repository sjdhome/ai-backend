package chat

import "errors"

var (
	// ErrConversationNotFound indicates the conversation was not found
	ErrConversationNotFound = errors.New("conversation not found")

	// ErrMessageNotFound indicates the message was not found
	ErrMessageNotFound = errors.New("message not found")

	// ErrInvalidModel indicates the model ID is invalid
	ErrInvalidModel = errors.New("invalid model")

	// ErrInvalidRequest indicates the request body is invalid
	ErrInvalidRequest = errors.New("invalid request")

	// ErrContentTooLong indicates the message content exceeds the maximum length
	ErrContentTooLong = errors.New("content too long")

	// ErrTitleTooLong indicates the title exceeds the maximum length
	ErrTitleTooLong = errors.New("title too long")

	// ErrUnauthorized indicates the request is not authorized
	ErrUnauthorized = errors.New("unauthorized")

	// ErrForbidden indicates the user does not have permission
	ErrForbidden = errors.New("forbidden")

	// ErrMessageNotInConversation indicates the message does not belong to the conversation
	ErrMessageNotInConversation = errors.New("message does not belong to conversation")

	// ErrInvalidParent indicates the parent message is invalid
	ErrInvalidParent = errors.New("invalid parent message")

	// ErrWSClosed indicates the WebSocket connection is closed
	ErrWSClosed = errors.New("websocket connection closed")

	// ErrWSAuthFailed indicates WebSocket authentication failed
	ErrWSAuthFailed = errors.New("websocket authentication failed")
)
