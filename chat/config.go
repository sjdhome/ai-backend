package chat

import "time"

// Config holds chat module configuration
type Config struct {
	// DefaultModel is the default AI model to use for new conversations
	DefaultModel string

	// MaxMessageLength is the maximum allowed message content length
	MaxMessageLength int

	// MaxTitleLength is the maximum allowed conversation title length
	MaxTitleLength int

	// DefaultPageSize is the default number of items per page for list operations
	DefaultPageSize int

	// MaxPageSize is the maximum allowed page size
	MaxPageSize int

	// WebSocket configuration
	WSPingInterval    time.Duration
	WSPongTimeout     time.Duration
	WSWriteTimeout    time.Duration
	WSMaxMessageSize  int64
	WSReadBufferSize  int
	WSWriteBufferSize int
}

// DefaultConfig returns a Config with sensible defaults
func DefaultConfig() Config {
	return Config{
		DefaultModel:      "gpt-4o",
		MaxMessageLength:  100000,
		MaxTitleLength:    200,
		DefaultPageSize:   20,
		MaxPageSize:       100,
		WSPingInterval:    30 * time.Second,
		WSPongTimeout:     60 * time.Second,
		WSWriteTimeout:    10 * time.Second,
		WSMaxMessageSize:  512 * 1024, // 512KB
		WSReadBufferSize:  1024,
		WSWriteBufferSize: 1024,
	}
}
