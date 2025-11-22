package main

import (
	"fmt"
	"time"

	"github.com/ju4n97/rook/backends/llama"
	"github.com/ju4n97/rook/backends/piper"
	"github.com/ju4n97/rook/backends/whisper"
	"github.com/ju4n97/rook/internal/backend"
)

// registerBackends registers all backends in the backend registry.
func registerBackends(cfg *CLIConfig, backends *backend.Registry, serverManager *backend.ServerManager) error {
	if err := registerLLM(cfg, backends, serverManager); err != nil {
		return err
	}

	if err := registerSTT(cfg, backends, serverManager); err != nil {
		return err
	}

	if err := registerTTS(cfg, backends, serverManager); err != nil {
		return err
	}

	return nil
}

// registerLLM registers LLM backends in the backend registry.
func registerLLM(cfg *CLIConfig, backends *backend.Registry, serverManager *backend.ServerManager) error {
	backendLlama, err := llama.NewBackend(&llama.Config{
		ServerBinPath: cfg.BackendSources.LlamaServerBin,
		Port:          8100,            // TODO: make configurable
		Timeout:       2 * time.Minute, // TODO: make configurable
	}, serverManager)
	if err != nil {
		return fmt.Errorf("failed to create Llama backend: %w", err)
	}
	if err := backends.Register(backendLlama); err != nil {
		return fmt.Errorf("failed to register Llama backend: %w", err)
	}

	return nil
}

// registerSTT registers STT backends in the backend registry.
func registerSTT(cfg *CLIConfig, backends *backend.Registry, serverManager *backend.ServerManager) error {
	backendWhisper, err := whisper.NewBackend(&whisper.Config{
		ServerBinPath: cfg.BackendSources.WhisperServerBin,
		Port:          8200,            // TODO: make configurable
		Timeout:       5 * time.Minute, // TODO: make configurable
	}, serverManager)
	if err != nil {
		return fmt.Errorf("failed to create Whisper backend: %w", err)
	}
	if err := backends.Register(backendWhisper); err != nil {
		return fmt.Errorf("failed to register Whisper backend: %w", err)
	}

	return nil
}

// registerTTS registers TTS backends in the backend registry.
func registerTTS(cfg *CLIConfig, backends *backend.Registry, serverManager *backend.ServerManager) error {
	backendPiper, err := piper.NewBackend(&piper.Config{
		ServerBinPath: cfg.BackendSources.PiperServerBin,
		Port:          8300,            // TODO: make configurable
		Timeout:       5 * time.Minute, // TODO: make configurable
	}, serverManager)
	if err != nil {
		return fmt.Errorf("failed to create Piper backend: %w", err)
	}
	if err := backends.Register(backendPiper); err != nil {
		return fmt.Errorf("failed to register Piper backend: %w", err)
	}

	return nil
}
