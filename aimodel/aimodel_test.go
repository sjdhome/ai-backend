package aimodel

import (
	"testing"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()

	if r == nil {
		t.Fatal("NewRegistry returned nil")
	}

	models := r.List()
	if len(models) != 4 {
		t.Errorf("expected 4 models, got %d", len(models))
	}
}

func TestRegistryGet(t *testing.T) {
	r := NewRegistry()

	t.Run("returns model when exists", func(t *testing.T) {
		m := r.Get("gpt-4o")
		if m == nil {
			t.Fatal("expected model, got nil")
		}

		if m.ID != "gpt-4o" {
			t.Errorf("expected id 'gpt-4o', got '%s'", m.ID)
		}

		if m.Name != "GPT-4o" {
			t.Errorf("expected name 'GPT-4o', got '%s'", m.Name)
		}

		if m.Provider != ProviderOpenAI {
			t.Errorf("expected provider 'openai', got '%s'", m.Provider)
		}
	})

	t.Run("returns nil when not exists", func(t *testing.T) {
		m := r.Get("nonexistent")
		if m != nil {
			t.Errorf("expected nil, got %v", m)
		}
	})
}

func TestRegistryExists(t *testing.T) {
	r := NewRegistry()

	t.Run("returns true for existing model", func(t *testing.T) {
		if !r.Exists("gpt-4o") {
			t.Error("expected gpt-4o to exist")
		}

		if !r.Exists("claude-3-5-sonnet") {
			t.Error("expected claude-3-5-sonnet to exist")
		}
	})

	t.Run("returns false for non-existing model", func(t *testing.T) {
		if r.Exists("nonexistent") {
			t.Error("expected nonexistent to not exist")
		}
	})
}

func TestRegistryList(t *testing.T) {
	r := NewRegistry()

	models := r.List()

	// Check that all expected models are present
	expectedIDs := map[string]bool{
		"gpt-4o":            false,
		"gpt-4o-mini":       false,
		"claude-3-5-sonnet": false,
		"claude-3-5-haiku":  false,
	}

	for _, m := range models {
		if _, ok := expectedIDs[m.ID]; ok {
			expectedIDs[m.ID] = true
		}
	}

	for id, found := range expectedIDs {
		if !found {
			t.Errorf("expected model '%s' not found in list", id)
		}
	}
}

func TestRegistryListByProvider(t *testing.T) {
	r := NewRegistry()

	t.Run("lists OpenAI models", func(t *testing.T) {
		models := r.ListByProvider(ProviderOpenAI)

		if len(models) != 2 {
			t.Errorf("expected 2 OpenAI models, got %d", len(models))
		}

		for _, m := range models {
			if m.Provider != ProviderOpenAI {
				t.Errorf("expected provider 'openai', got '%s'", m.Provider)
			}
		}
	})

	t.Run("lists Anthropic models", func(t *testing.T) {
		models := r.ListByProvider(ProviderAnthropic)

		if len(models) != 2 {
			t.Errorf("expected 2 Anthropic models, got %d", len(models))
		}

		for _, m := range models {
			if m.Provider != ProviderAnthropic {
				t.Errorf("expected provider 'anthropic', got '%s'", m.Provider)
			}
		}
	})

	t.Run("returns empty for unknown provider", func(t *testing.T) {
		models := r.ListByProvider("unknown")

		if len(models) != 0 {
			t.Errorf("expected 0 models for unknown provider, got %d", len(models))
		}
	})
}
