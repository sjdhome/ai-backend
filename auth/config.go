package auth

import "time"

// Config holds authentication configuration
type Config struct {
	// JWTSecret is the secret key used to sign JWT tokens
	JWTSecret string

	// AccessTokenExpiry is the duration before access tokens expire
	AccessTokenExpiry time.Duration

	// RefreshTokenExpiry is the duration before refresh tokens expire
	RefreshTokenExpiry time.Duration

	// Argon2 parameters
	Argon2Memory      uint32
	Argon2Iterations  uint32
	Argon2Parallelism uint8
	Argon2SaltLength  uint32
	Argon2KeyLength   uint32
}

// DefaultConfig returns a Config with sensible defaults
func DefaultConfig(jwtSecret string) Config {
	return Config{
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
