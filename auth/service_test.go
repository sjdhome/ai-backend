package auth

import (
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/sjdhome/ai-backend/config"
)

func newTestModule() *Module {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg := config.DefaultAuthConfig("test-secret-key-at-least-32-chars")
	return &Module{
		config: cfg,
		logger: logger,
	}
}

func TestHashPassword(t *testing.T) {
	m := newTestModule()

	t.Run("generates valid hash", func(t *testing.T) {
		hash, err := m.HashPassword("testpassword123")
		if err != nil {
			t.Fatalf("HashPassword failed: %v", err)
		}

		if hash == "" {
			t.Fatal("hash should not be empty")
		}

		// Check hash format: $argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>
		if !strings.HasPrefix(hash, "$argon2id$") {
			t.Errorf("hash should start with $argon2id$, got: %s", hash)
		}

		parts := strings.Split(hash, "$")
		if len(parts) != 6 {
			t.Errorf("hash should have 6 parts, got %d", len(parts))
		}
	})

	t.Run("generates different hashes for same password", func(t *testing.T) {
		hash1, _ := m.HashPassword("samepassword")
		hash2, _ := m.HashPassword("samepassword")

		if hash1 == hash2 {
			t.Error("hashes should be different due to random salt")
		}
	})

	t.Run("handles empty password", func(t *testing.T) {
		hash, err := m.HashPassword("")
		if err != nil {
			t.Fatalf("HashPassword failed: %v", err)
		}

		if hash == "" {
			t.Fatal("hash should not be empty even for empty password")
		}
	})
}

func TestVerifyPassword(t *testing.T) {
	m := newTestModule()

	t.Run("verifies correct password", func(t *testing.T) {
		password := "correctpassword123"
		hash, err := m.HashPassword(password)
		if err != nil {
			t.Fatalf("HashPassword failed: %v", err)
		}

		valid, err := m.VerifyPassword(password, hash)
		if err != nil {
			t.Fatalf("VerifyPassword failed: %v", err)
		}

		if !valid {
			t.Error("password should be valid")
		}
	})

	t.Run("rejects wrong password", func(t *testing.T) {
		hash, _ := m.HashPassword("correctpassword")

		valid, err := m.VerifyPassword("wrongpassword", hash)
		if err != nil {
			t.Fatalf("VerifyPassword failed: %v", err)
		}

		if valid {
			t.Error("wrong password should not be valid")
		}
	})

	t.Run("rejects invalid hash format", func(t *testing.T) {
		_, err := m.VerifyPassword("password", "invalid-hash")
		if err == nil {
			t.Error("should return error for invalid hash format")
		}
	})

	t.Run("rejects unsupported algorithm", func(t *testing.T) {
		_, err := m.VerifyPassword("password", "$bcrypt$v=19$m=65536,t=3,p=4$salt$hash")
		if err == nil {
			t.Error("should return error for unsupported algorithm")
		}
	})

	t.Run("handles empty password verification", func(t *testing.T) {
		hash, _ := m.HashPassword("")

		valid, err := m.VerifyPassword("", hash)
		if err != nil {
			t.Fatalf("VerifyPassword failed: %v", err)
		}

		if !valid {
			t.Error("empty password should match its hash")
		}
	})
}

func TestGenerateRandomBytes(t *testing.T) {
	t.Run("generates correct length", func(t *testing.T) {
		bytes, err := GenerateRandomBytes(32)
		if err != nil {
			t.Fatalf("GenerateRandomBytes failed: %v", err)
		}

		if len(bytes) != 32 {
			t.Errorf("expected 32 bytes, got %d", len(bytes))
		}
	})

	t.Run("generates different bytes each time", func(t *testing.T) {
		bytes1, _ := GenerateRandomBytes(32)
		bytes2, _ := GenerateRandomBytes(32)

		same := true
		for i := range bytes1 {
			if bytes1[i] != bytes2[i] {
				same = false
				break
			}
		}

		if same {
			t.Error("random bytes should be different each time")
		}
	})

	t.Run("handles zero length", func(t *testing.T) {
		bytes, err := GenerateRandomBytes(0)
		if err != nil {
			t.Fatalf("GenerateRandomBytes failed: %v", err)
		}

		if len(bytes) != 0 {
			t.Errorf("expected 0 bytes, got %d", len(bytes))
		}
	})
}
