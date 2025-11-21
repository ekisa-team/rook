package backend

import (
	"context"

	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
)

// Backend defines the interface for inference backends.
type Backend interface {
	Name() string
	Close() error
}

// LLMBackend defines the interface for language model backends.
type LLMBackend interface {
	Backend
	Complete(ctx context.Context, req *rookv1.CompletionRequest) (*rookv1.CompletionResponse, error)
	CompleteStream(ctx context.Context, req *rookv1.CompletionRequest) (<-chan *rookv1.CompletionChunk, error)
}

// STTBackend defines the interface for speech-to-text backends.
type STTBackend interface {
	Backend
	Transcribe(ctx context.Context, req *rookv1.TranscriptionRequest) (*rookv1.TranscriptionResponse, error)
	TranscribeStream(ctx context.Context, audioStream <-chan *rookv1.AudioChunk) (*rookv1.TranscriptionResponse, error)
}

// TTSBackend defines the interface for text-to-speech backends.
type TTSBackend interface {
	Backend
	Synthesize(ctx context.Context, req *rookv1.SynthesisRequest) (*rookv1.SynthesisResponse, error)
}
