package audio

import (
	"context"
	"errors"
	"fmt"
	"io"

	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
	"github.com/ju4n97/rook/rook-go/backend"
	"google.golang.org/protobuf/types/known/structpb"
)

// Service provides access to language model completions.
type Service struct {
	sttClient rookv1.STTServiceClient
	ttsClient rookv1.TTSServiceClient
}

// NewService creates a new chat service.
func NewService(sttClient rookv1.STTServiceClient, ttsClient rookv1.TTSServiceClient) *Service {
	return &Service{
		sttClient: sttClient,
		ttsClient: ttsClient,
	}
}

// Synthesize converts text to audio.
//
// Example:
//
//	resp, err := client.Audio.Synthesize(ctx, "Hello world",
//	    backend.WithModel("piper-en-high"),
//	    backend.WithParameter("speed", 1.2),
//	)
func (s *Service) Synthesize(ctx context.Context, text string, opts ...backend.RequestOption) (*rookv1.SynthesisResponse, error) {
	if text == "" {
		return nil, errors.New("text is required")
	}

	options := &backend.RequestOptions{
		Parameters: map[string]any{},
	}

	for _, opt := range opts {
		opt(options)
	}

	if options.Model == "" {
		return nil, errors.New("model is required (use backend.WithModel)")
	}

	paramsStruct, err := structpb.NewStruct(options.Parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to create parameters struct: %w", err)
	}

	req := &rookv1.SynthesisRequest{
		Model: options.Model,
		Text:  text,
		Options: &rookv1.SynthesisOptions{
			Parameters: paramsStruct,
		},
	}

	return s.ttsClient.Synthesize(ctx, req)
}

// Transcribe converts an entire audio source to text in a single request.
//
// input can be a file, a buffer, or any io.Reader.
//
// Example:
//
//	audio, _ := os.Open("audio.wav")
//	resp, err := client.Audio.Transcribe(ctx, audio,
//	    backend.WithModel("whisper-base"),
//	    backend.WithParameter("language", "en"),
//	)
func (s *Service) Transcribe(ctx context.Context, input io.Reader, opts ...backend.RequestOption) (*rookv1.TranscriptionResponse, error) {
	if input == nil {
		return nil, errors.New("audio input is required")
	}

	options := &backend.RequestOptions{
		Parameters: map[string]any{},
	}

	for _, opt := range opts {
		opt(options)
	}

	if options.Model == "" {
		return nil, errors.New("model is required (use backend.WithModel)")
	}

	data, err := io.ReadAll(input)
	if err != nil {
		return nil, fmt.Errorf("failed to read audio data: %w", err)
	}

	paramsStruct, err := structpb.NewStruct(options.Parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to create parameters struct: %w", err)
	}

	req := &rookv1.TranscriptionRequest{
		Model: options.Model,
		Audio: data,
		Options: &rookv1.TranscriptionOptions{
			Parameters: paramsStruct,
		},
	}

	return s.sttClient.Transcribe(ctx, req)
}
