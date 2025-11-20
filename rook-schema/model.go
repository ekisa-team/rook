package rookschema

import "time"

// ModelType categorizes models by their primary capability.
type ModelType string

const (
	// ModelTypeLLM represents large language models for text generation.
	ModelTypeLLM ModelType = "llm"

	// ModelTypeSTT represents speech-to-text models.
	ModelTypeSTT ModelType = "stt"

	// ModelTypeTTS represents text-to-speech models.
	ModelTypeTTS ModelType = "tts"

	// ModelTypeNLU represents natural language understanding models.
	ModelTypeNLU ModelType = "nlu"

	// ModelTypeEmbedding represents embedding models.
	ModelTypeEmbedding ModelType = "embedding"

	// ModelTypeVision represents vision/image understanding models.
	ModelTypeVision ModelType = "vision"
)

// ModelStatus is the current loading status of a model.
type ModelStatus string

const (
	// ModelStatusUnloaded indicates that the model is not loaded.
	ModelStatusUnloaded ModelStatus = "unloaded"

	// ModelStatusLoading indicates that the model is being loaded.
	ModelStatusLoading ModelStatus = "loading"

	// ModelStatusLoaded indicates that the model is loaded.
	ModelStatusLoaded ModelStatus = "loaded"

	// ModelStatusFailed indicates that the model failed to load.
	ModelStatusFailed ModelStatus = "failed"

	// ModelStatusUnloading indicates that the model is being unloaded.
	ModelStatusUnloading ModelStatus = "unloading"
)

// ModelConfig holds configuration for a specific model.
type ModelConfig[T any] struct {
	Source  T        `json:"source"  yaml:"source"`
	Type    string   `json:"type"    yaml:"type"`
	Backend string   `json:"backend" yaml:"backend"`
	Tags    []string `json:"tags"    yaml:"tags"`
	Order   int      `json:"order"   yaml:"order"`
}

// ModelInstance represents a loaded model instance.
type ModelInstance[T any] struct {
	Config   *ModelConfig[T] `json:"config"`
	LoadedAt *time.Time      `json:"loaded_at,omitempty"`
	ID       string          `json:"id"`
	Path     string          `json:"-"`
	Status   ModelStatus     `json:"status"`
	Error    string          `json:"error,omitempty"`
}

// NewModelInstance creates a new model instance.
func NewModelInstance[T any](cfg *ModelConfig[T], id, path string) *ModelInstance[T] {
	return &ModelInstance[T]{
		ID:     id,
		Path:   path,
		Config: cfg,
		Status: ModelStatusUnloaded,
	}
}

// SetStatus sets the status of the model instance.
func (mi *ModelInstance[T]) SetStatus(status ModelStatus) {
	mi.Status = status
	if status == ModelStatusLoaded {
		now := time.Now()
		mi.LoadedAt = &now
	}
}

// SetError sets the error associated with the model instance.
func (mi *ModelInstance[T]) SetError(err error) {
	mi.Error = err.Error()
}
