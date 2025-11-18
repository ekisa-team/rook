package main

import (
	"fmt"

	"github.com/ju4n97/runtd/backends/llama"
	"github.com/ju4n97/runtd/backends/piper"
	"github.com/ju4n97/runtd/backends/whisper"
	"github.com/ju4n97/runtd/internal/backend"
)

// registerBackends registers all backends with the backend registry.
func registerBackends(cfg *CLIConfig, backends *backend.Registry, serverManager *backend.ServerManager) error {
	backendLlama, err := llama.NewBackend(cfg.LlamaBin, serverManager)
	if err != nil {
		return fmt.Errorf("failed to create Llama backend: %w", err)
	}
	if err := backends.Register(backendLlama); err != nil {
		return fmt.Errorf("failed to register Llama backend: %w", err)
	}

	backendWhisper, err := whisper.NewBackend(cfg.ConfigPath, serverManager)
	if err != nil {
		return fmt.Errorf("failed to create Whisper backend: %w", err)
	}
	if err := backends.Register(backendWhisper); err != nil {
		return fmt.Errorf("failed to register Whisper backend: %w", err)
	}

	backendPiper, err := piper.NewBackend(cfg.PiperBin)
	if err != nil {
		return fmt.Errorf("failed to create Piper backend: %w", err)
	}
	if err := backends.Register(backendPiper); err != nil {
		return fmt.Errorf("failed to register Piper backend: %w", err)
	}

	return nil
}
