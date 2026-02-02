package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestGenerateAccessToken(t *testing.T) {
	m := newTestModule()
	userID := uuid.New()
	username := "testuser"

	t.Run("generates valid token", func(t *testing.T) {
		token, expiresAt, err := m.GenerateAccessToken(userID, username)
		if err != nil {
			t.Fatalf("GenerateAccessToken failed: %v", err)
		}

		if token == "" {
			t.Error("token should not be empty")
		}

		if expiresAt.Before(time.Now()) {
			t.Error("expiresAt should be in the future")
		}

		// Token should expire around 15 minutes from now (default config)
		expectedExpiry := time.Now().Add(15 * time.Minute)
		if expiresAt.Sub(expectedExpiry) > time.Second {
			t.Errorf("expiresAt should be around 15 minutes from now, got: %v", expiresAt)
		}
	})

	t.Run("generates different tokens for different users", func(t *testing.T) {
		userID2 := uuid.New()
		token1, _, _ := m.GenerateAccessToken(userID, username)
		token2, _, _ := m.GenerateAccessToken(userID2, "otheruser")

		if token1 == token2 {
			t.Error("tokens should be different for different users")
		}
	})
}

func TestValidateAccessToken(t *testing.T) {
	m := newTestModule()
	userID := uuid.New()
	username := "testuser"

	t.Run("validates correct token", func(t *testing.T) {
		token, _, err := m.GenerateAccessToken(userID, username)
		if err != nil {
			t.Fatalf("GenerateAccessToken failed: %v", err)
		}

		claims, err := m.ValidateAccessToken(token)
		if err != nil {
			t.Fatalf("ValidateAccessToken failed: %v", err)
		}

		if claims.UserID != userID {
			t.Errorf("expected user ID %v, got %v", userID, claims.UserID)
		}

		if claims.Username != username {
			t.Errorf("expected username %s, got %s", username, claims.Username)
		}
	})

	t.Run("rejects invalid token", func(t *testing.T) {
		_, err := m.ValidateAccessToken("invalid.token.here")
		if err == nil {
			t.Error("should return error for invalid token")
		}
	})

	t.Run("rejects token with wrong secret", func(t *testing.T) {
		// Generate token with one secret
		token, _, _ := m.GenerateAccessToken(userID, username)

		// Try to validate with different secret
		m2 := newTestModule()
		m2.config.JWTSecret = "different-secret-key-at-least-32"

		_, err := m2.ValidateAccessToken(token)
		if err == nil {
			t.Error("should return error for token with wrong secret")
		}
	})

	t.Run("rejects expired token", func(t *testing.T) {
		// Create module with very short expiry
		m2 := newTestModule()
		m2.config.AccessTokenExpiry = -time.Hour // Already expired

		token, _, _ := m2.GenerateAccessToken(userID, username)

		_, err := m2.ValidateAccessToken(token)
		if err == nil {
			t.Error("should return error for expired token")
		}
	})

	t.Run("rejects empty token", func(t *testing.T) {
		_, err := m.ValidateAccessToken("")
		if err == nil {
			t.Error("should return error for empty token")
		}
	})
}

func TestGenerateRefreshToken(t *testing.T) {
	m := newTestModule()

	t.Run("generates valid token and hash", func(t *testing.T) {
		rawToken, tokenHash, err := m.GenerateRefreshToken()
		if err != nil {
			t.Fatalf("GenerateRefreshToken failed: %v", err)
		}

		if rawToken == "" {
			t.Error("raw token should not be empty")
		}

		if tokenHash == "" {
			t.Error("token hash should not be empty")
		}

		// Hash should be 64 characters (SHA-256 hex)
		if len(tokenHash) != 64 {
			t.Errorf("token hash should be 64 characters, got %d", len(tokenHash))
		}
	})

	t.Run("generates different tokens each time", func(t *testing.T) {
		rawToken1, hash1, _ := m.GenerateRefreshToken()
		rawToken2, hash2, _ := m.GenerateRefreshToken()

		if rawToken1 == rawToken2 {
			t.Error("raw tokens should be different each time")
		}

		if hash1 == hash2 {
			t.Error("token hashes should be different each time")
		}
	})
}

func TestHashRefreshToken(t *testing.T) {
	m := newTestModule()

	t.Run("hash matches generated hash", func(t *testing.T) {
		rawToken, expectedHash, err := m.GenerateRefreshToken()
		if err != nil {
			t.Fatalf("GenerateRefreshToken failed: %v", err)
		}

		computedHash, err := HashRefreshToken(rawToken)
		if err != nil {
			t.Fatalf("HashRefreshToken failed: %v", err)
		}

		if computedHash != expectedHash {
			t.Errorf("hashes should match: expected %s, got %s", expectedHash, computedHash)
		}
	})

	t.Run("same token produces same hash", func(t *testing.T) {
		rawToken, _, _ := m.GenerateRefreshToken()

		hash1, _ := HashRefreshToken(rawToken)
		hash2, _ := HashRefreshToken(rawToken)

		if hash1 != hash2 {
			t.Error("same token should produce same hash")
		}
	})

	t.Run("different tokens produce different hashes", func(t *testing.T) {
		rawToken1, _, _ := m.GenerateRefreshToken()
		rawToken2, _, _ := m.GenerateRefreshToken()

		hash1, _ := HashRefreshToken(rawToken1)
		hash2, _ := HashRefreshToken(rawToken2)

		if hash1 == hash2 {
			t.Error("different tokens should produce different hashes")
		}
	})

	t.Run("rejects invalid base64", func(t *testing.T) {
		_, err := HashRefreshToken("not-valid-base64!!!")
		if err == nil {
			t.Error("should return error for invalid base64")
		}
	})
}
