package aimodel

// Provider represents an AI model provider
type Provider string

const (
	ProviderOpenAI    Provider = "openai"
	ProviderAnthropic Provider = "anthropic"
)

// Model represents an AI model
type Model struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Provider Provider `json:"provider"`
}

// Registry holds the available AI models
type Registry struct {
	models map[string]Model
}

// NewRegistry creates a new model registry with default models
func NewRegistry() *Registry {
	r := &Registry{
		models: make(map[string]Model),
	}

	// Register default models
	defaultModels := []Model{
		{
			ID:       "gpt-4o",
			Name:     "GPT-4o",
			Provider: ProviderOpenAI,
		},
		{
			ID:       "gpt-4o-mini",
			Name:     "GPT-4o Mini",
			Provider: ProviderOpenAI,
		},
		{
			ID:       "claude-3-5-sonnet",
			Name:     "Claude 3.5 Sonnet",
			Provider: ProviderAnthropic,
		},
		{
			ID:       "claude-3-5-haiku",
			Name:     "Claude 3.5 Haiku",
			Provider: ProviderAnthropic,
		},
	}

	for _, m := range defaultModels {
		r.models[m.ID] = m
	}

	return r
}

// Get returns a model by ID, or nil if not found
func (r *Registry) Get(id string) *Model {
	m, ok := r.models[id]
	if !ok {
		return nil
	}
	return &m
}

// Exists checks if a model ID exists in the registry
func (r *Registry) Exists(id string) bool {
	_, ok := r.models[id]
	return ok
}

// List returns all available models
func (r *Registry) List() []Model {
	models := make([]Model, 0, len(r.models))
	for _, m := range r.models {
		models = append(models, m)
	}
	return models
}

// ListByProvider returns all models from a specific provider
func (r *Registry) ListByProvider(provider Provider) []Model {
	var models []Model
	for _, m := range r.models {
		if m.Provider == provider {
			models = append(models, m)
		}
	}
	return models
}
