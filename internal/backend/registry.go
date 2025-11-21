package backend

import (
	"log/slog"
	"sync"
)

// Registry manages backend instances.
type Registry struct {
	backends map[string]Backend
	mu       sync.RWMutex
}

// NewRegistry creates a new backend registry.
func NewRegistry() *Registry {
	return &Registry{
		backends: map[string]Backend{},
	}
}

// Register adds a backend to the registry.
func (r *Registry) Register(b Backend) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.backends[b.Name()]; ok {
		return ErrAlreadyRegistered
	}

	r.backends[b.Name()] = b
	slog.Info("Backend registered", "name", b.Name())

	return nil
}

// Get retrieves a backend by name.
func (r *Registry) Get(name string) (Backend, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	b, ok := r.backends[name]
	return b, ok
}

// List returns all backends.
func (r *Registry) List() []Backend {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]Backend, 0, len(r.backends))
	for _, b := range r.backends {
		list = append(list, b)
	}
	return list
}

// ListLLM returns all backends implementing LLMBackend.
func (r *Registry) ListLLM() []LLMBackend {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := []LLMBackend{}
	for _, b := range r.backends {
		if llm, ok := b.(LLMBackend); ok {
			list = append(list, llm)
		}
	}
	return list
}

// ListSTT returns all backends implementing STTBackend.
func (r *Registry) ListSTT() []STTBackend {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := []STTBackend{}
	for _, b := range r.backends {
		if stt, ok := b.(STTBackend); ok {
			list = append(list, stt)
		}
	}
	return list
}

// ListTTS returns all backends implementing TTSBackend.
func (r *Registry) ListTTS() []TTSBackend {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := []TTSBackend{}
	for _, b := range r.backends {
		if tts, ok := b.(TTSBackend); ok {
			list = append(list, tts)
		}
	}
	return list
}

// Close closes all registered backends.
func (r *Registry) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, b := range r.backends {
		if err := b.Close(); err != nil {
			slog.Error("Failed to close backend", "name", b.Name(), "error", err)
			return err
		}

		slog.Info("Backend closed", "name", b.Name())
	}

	return nil
}
