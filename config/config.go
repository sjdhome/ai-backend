package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all application configuration
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Auth     AuthConfig     `mapstructure:"auth"`
	Chat     ChatConfig     `mapstructure:"chat"`
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Address string `mapstructure:"address"`
}

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	URL             string        `mapstructure:"url"`
	MaxConns        int32         `mapstructure:"max_conns"`
	MinConns        int32         `mapstructure:"min_conns"`
	MaxConnLifetime time.Duration `mapstructure:"max_conn_lifetime"`
	MaxConnIdleTime time.Duration `mapstructure:"max_conn_idle_time"`
}

// AuthConfig holds authentication configuration
type AuthConfig struct {
	// JWTSecret is the secret key used to sign JWT tokens
	JWTSecret string `mapstructure:"jwt_secret"`

	// AccessTokenExpiry is the duration before access tokens expire
	AccessTokenExpiry time.Duration `mapstructure:"access_token_expiry"`

	// RefreshTokenExpiry is the duration before refresh tokens expire
	RefreshTokenExpiry time.Duration `mapstructure:"refresh_token_expiry"`

	// Argon2 parameters for password hashing
	Argon2Memory      uint32 `mapstructure:"argon2_memory"`
	Argon2Iterations  uint32 `mapstructure:"argon2_iterations"`
	Argon2Parallelism uint8  `mapstructure:"argon2_parallelism"`
	Argon2SaltLength  uint32 `mapstructure:"argon2_salt_length"`
	Argon2KeyLength   uint32 `mapstructure:"argon2_key_length"`
}

// ChatConfig holds chat module configuration
type ChatConfig struct {
	// DefaultModel is the default AI model to use for new conversations
	DefaultModel string `mapstructure:"default_model"`

	// MaxMessageLength is the maximum allowed message content length
	MaxMessageLength int `mapstructure:"max_message_length"`

	// MaxTitleLength is the maximum allowed conversation title length
	MaxTitleLength int `mapstructure:"max_title_length"`

	// DefaultPageSize is the default number of items per page for list operations
	DefaultPageSize int `mapstructure:"default_page_size"`

	// MaxPageSize is the maximum allowed page size
	MaxPageSize int `mapstructure:"max_page_size"`

	// WebSocket configuration
	WSPingInterval    time.Duration `mapstructure:"ws_ping_interval"`
	WSPongTimeout     time.Duration `mapstructure:"ws_pong_timeout"`
	WSWriteTimeout    time.Duration `mapstructure:"ws_write_timeout"`
	WSMaxMessageSize  int64         `mapstructure:"ws_max_message_size"`
	WSReadBufferSize  int           `mapstructure:"ws_read_buffer_size"`
	WSWriteBufferSize int           `mapstructure:"ws_write_buffer_size"`
}

// Load loads configuration from file and environment variables.
// Priority: environment variables > config file > defaults
//
// Environment variables use the prefix "APP_" and nested keys are separated by "_".
// For example: APP_DATABASE_URL, APP_AUTH_JWT_SECRET
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// Set defaults
	setDefaults(v)

	// Configure config file
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("./config")
		v.AddConfigPath("/etc/ai-backend")
	}

	// Read config file (optional - don't fail if not found)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Configure environment variables
	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Unmarshal configuration
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Validate validates that all required configuration fields are set
// and values are within acceptable ranges
func (c *Config) Validate() error {
	// Required fields
	if c.Database.URL == "" {
		return fmt.Errorf("database.url is required (set via config file or APP_DATABASE_URL environment variable)")
	}

	if c.Auth.JWTSecret == "" {
		return fmt.Errorf("auth.jwt_secret is required (set via config file or APP_AUTH_JWT_SECRET environment variable)")
	}

	if len(c.Auth.JWTSecret) < 32 {
		return fmt.Errorf("auth.jwt_secret must be at least 32 characters")
	}

	// Database constraints
	if c.Database.MaxConns < 1 {
		return fmt.Errorf("database.max_conns must be at least 1")
	}

	if c.Database.MinConns < 0 {
		return fmt.Errorf("database.min_conns must be non-negative")
	}

	if c.Database.MinConns > c.Database.MaxConns {
		return fmt.Errorf("database.min_conns cannot exceed database.max_conns")
	}

	// Auth constraints
	if c.Auth.AccessTokenExpiry <= 0 {
		return fmt.Errorf("auth.access_token_expiry must be positive")
	}

	if c.Auth.RefreshTokenExpiry <= 0 {
		return fmt.Errorf("auth.refresh_token_expiry must be positive")
	}

	if c.Auth.RefreshTokenExpiry <= c.Auth.AccessTokenExpiry {
		return fmt.Errorf("auth.refresh_token_expiry must be greater than auth.access_token_expiry")
	}

	// Chat constraints
	if c.Chat.MaxMessageLength <= 0 {
		return fmt.Errorf("chat.max_message_length must be positive")
	}

	if c.Chat.MaxTitleLength <= 0 {
		return fmt.Errorf("chat.max_title_length must be positive")
	}

	if c.Chat.DefaultPageSize <= 0 {
		return fmt.Errorf("chat.default_page_size must be positive")
	}

	if c.Chat.MaxPageSize < c.Chat.DefaultPageSize {
		return fmt.Errorf("chat.max_page_size must be at least chat.default_page_size")
	}

	return nil
}

// DefaultAuthConfig returns an AuthConfig with sensible defaults.
// Useful for testing or when creating a config programmatically.
func DefaultAuthConfig(jwtSecret string) AuthConfig {
	return AuthConfig{
		JWTSecret:          jwtSecret,
		AccessTokenExpiry:  15 * time.Minute,
		RefreshTokenExpiry: 30 * 24 * time.Hour,
		Argon2Memory:       64 * 1024, // 64 MB
		Argon2Iterations:   3,
		Argon2Parallelism:  4,
		Argon2SaltLength:   16,
		Argon2KeyLength:    32,
	}
}

// DefaultChatConfig returns a ChatConfig with sensible defaults.
// Useful for testing or when creating a config programmatically.
func DefaultChatConfig() ChatConfig {
	return ChatConfig{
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

// DefaultDatabaseConfig returns a DatabaseConfig with sensible defaults.
// Useful for testing or when creating a config programmatically.
func DefaultDatabaseConfig(url string) DatabaseConfig {
	return DatabaseConfig{
		URL:             url,
		MaxConns:        25,
		MinConns:        5,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
	}
}

func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.address", ":8080")

	// Database defaults
	v.SetDefault("database.max_conns", 25)
	v.SetDefault("database.min_conns", 5)
	v.SetDefault("database.max_conn_lifetime", time.Hour)
	v.SetDefault("database.max_conn_idle_time", 30*time.Minute)

	// Auth defaults
	v.SetDefault("auth.access_token_expiry", 15*time.Minute)
	v.SetDefault("auth.refresh_token_expiry", 30*24*time.Hour)
	v.SetDefault("auth.argon2_memory", 64*1024) // 64 MB
	v.SetDefault("auth.argon2_iterations", 3)
	v.SetDefault("auth.argon2_parallelism", 4)
	v.SetDefault("auth.argon2_salt_length", 16)
	v.SetDefault("auth.argon2_key_length", 32)

	// Chat defaults
	v.SetDefault("chat.default_model", "gpt-4o")
	v.SetDefault("chat.max_message_length", 100000)
	v.SetDefault("chat.max_title_length", 200)
	v.SetDefault("chat.default_page_size", 20)
	v.SetDefault("chat.max_page_size", 100)
	v.SetDefault("chat.ws_ping_interval", 30*time.Second)
	v.SetDefault("chat.ws_pong_timeout", 60*time.Second)
	v.SetDefault("chat.ws_write_timeout", 10*time.Second)
	v.SetDefault("chat.ws_max_message_size", 512*1024) // 512KB
	v.SetDefault("chat.ws_read_buffer_size", 1024)
	v.SetDefault("chat.ws_write_buffer_size", 1024)
}
