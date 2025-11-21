package grpc

import (
	"context"
	"errors"
	"log/slog"

	"github.com/ju4n97/rook/internal/backend"
	"github.com/ju4n97/rook/internal/model"
	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server implements all Rook gRPC services.
type Server struct {
	rookv1.UnimplementedLLMServiceServer
	rookv1.UnimplementedSTTServiceServer
	rookv1.UnimplementedTTSServiceServer

	backends *backend.Registry
	models   *model.Registry
}

// NewServer creates a new gRPC server instance.
func NewServer(backends *backend.Registry, models *model.Registry) *Server {
	return &Server{
		backends: backends,
		models:   models,
	}
}

// Complete handles a CompletionRequest and returns a CompletionResponse.
func (s *Server) Complete(ctx context.Context, req *rookv1.CompletionRequest) (*rookv1.CompletionResponse, error) {
	if err := validateCompletionRequest(req); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	reqModel, ok := s.models.Get(req.Model)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "model not found: %s", req.Model)
	}

	reqBackend, ok := s.backends.Get(reqModel.Config.Backend)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "backend not found: %s", reqModel.Config.Backend)
	}

	llmBackend, ok := reqBackend.(backend.LLMBackend)
	if !ok {
		return nil, status.Errorf(codes.FailedPrecondition, "backend %s does not support LLM", reqModel.Config.Backend)
	}

	req.Model = reqModel.Path

	resp, err := llmBackend.Complete(ctx, req)
	if err != nil {
		slog.Error("Completion request failed", "error", err)
		return nil, status.Errorf(codes.Internal, "completion failed: %v", err)
	}

	slog.Debug("Completion request processed",
		"model", req.Model,
		"backend", reqModel.Config.Backend,
	)

	return resp, nil
}

// CompleteStream handles a CompletionRequest and returns a stream of CompletionResponse.
func (s *Server) CompleteStream(req *rookv1.CompletionRequest, stream rookv1.LLMService_CompleteStreamServer) error {
	if err := validateCompletionRequest(req); err != nil {
		return status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	reqModel, ok := s.models.Get(req.Model)
	if !ok {
		return status.Errorf(codes.NotFound, "model not found: %s", req.Model)
	}

	reqBackend, ok := s.backends.Get(reqModel.Config.Backend)
	if !ok {
		return status.Errorf(codes.NotFound, "backend not found: %s", reqModel.Config.Backend)
	}

	llmBackend, ok := reqBackend.(backend.LLMBackend)
	if !ok {
		return status.Errorf(codes.FailedPrecondition, "backend %s does not support LLM", reqModel.Config.Backend)
	}

	req.Model = reqModel.Path

	chunkStream, err := llmBackend.CompleteStream(stream.Context(), req)
	if err != nil {
		slog.Error("Streaming completion request failed", "error", err)
		return status.Errorf(codes.Internal, "streaming completion failed: %v", err)
	}

	slog.Debug("Streaming completion request started",
		"model", req.Model,
		"backend", reqModel.Config.Backend,
	)

	for chunk := range chunkStream {
		if err := stream.Send(chunk); err != nil {
			slog.Error("Failed to send completion chunk", "error", err)
			return status.Errorf(codes.Internal, "failed to send chunk: %v", err)
		}
	}

	slog.Debug("Streaming completion request completed",
		"model", req.Model,
		"backend", reqModel.Config.Backend,
	)

	return nil
}

// Transcribe handles a TranscriptionRequest and returns a TranscriptionResponse.
func (s *Server) Transcribe(ctx context.Context, req *rookv1.TranscriptionRequest) (*rookv1.TranscriptionResponse, error) {
	if err := validateTranscriptionRequest(req); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	reqModel, ok := s.models.Get(req.Model)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "model not found: %s", req.Model)
	}

	reqBackend, ok := s.backends.Get(reqModel.Config.Backend)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "backend not found: %s", reqModel.Config.Backend)
	}

	sttBackend, ok := reqBackend.(backend.STTBackend)
	if !ok {
		return nil, status.Errorf(codes.FailedPrecondition, "backend %s does not support STT", reqModel.Config.Backend)
	}

	req.Model = reqModel.Path

	resp, err := sttBackend.Transcribe(ctx, req)
	if err != nil {
		slog.Error("Transcription request failed", "error", err)
		return nil, status.Errorf(codes.Internal, "transcription failed: %v", err)
	}

	slog.Debug("Transcription request processed",
		"model", req.Model,
		"backend", reqModel.Config.Backend,
	)

	return resp, nil
}

// TranscribeStream handles a streaming TranscriptionRequest and returns a TranscriptionResponse.
func (s *Server) TranscribeStream(stream rookv1.STTService_TranscribeStreamServer) error {
	firstChunk, err := stream.Recv()
	if err != nil {
		return status.Errorf(codes.InvalidArgument, "failed to receive audio chunk: %v", err)
	}

	// TODO: extract model from first chunk metadata (need to adjust this in AudioChunk)
	audioChunksCh := make(chan *rookv1.AudioChunk, 10)
	go func() {
		defer close(audioChunksCh)
		audioChunksCh <- firstChunk

		for {
			chunk, err := stream.Recv()
			if err != nil {
				if errors.Is(err, context.Canceled) {
					slog.Info("Transcription stream canceled by client")
					return
				}
				slog.Error("Failed to receive audio chunk", "error", err)
				return
			}

			audioChunksCh <- chunk
			if chunk.Last {
				return
			}
		}
	}()

	// TODO: need model identifier in stream. This needs proto adjustment
	return status.Error(codes.Unimplemented, "streaming transcription requires model identification in stream")
}

// Synthesize handles a SynthesisRequest and returns a SynthesisResponse.
func (s *Server) Synthesize(ctx context.Context, req *rookv1.SynthesisRequest) (*rookv1.SynthesisResponse, error) {
	if err := validateSynthesisRequest(req); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	reqModel, ok := s.models.Get(req.Model)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "model not found: %s", req.Model)
	}

	reqBackend, ok := s.backends.Get(reqModel.Config.Backend)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "backend not found: %s", reqModel.Config.Backend)
	}

	ttsBackend, ok := reqBackend.(backend.TTSBackend)
	if !ok {
		return nil, status.Errorf(codes.FailedPrecondition, "backend %s does not support TTS", reqModel.Config.Backend)
	}

	req.Model = reqModel.Path

	resp, err := ttsBackend.Synthesize(ctx, req)
	if err != nil {
		slog.Error("Synthesis request failed", "error", err)
		return nil, status.Errorf(codes.Internal, "synthesis failed: %v", err)
	}

	slog.Debug("Synthesis request processed",
		"model", req.Model,
		"backend", reqModel.Config.Backend,
	)

	return resp, nil
}

// ValidateCompletionRequest validates a CompletionRequest.
func validateCompletionRequest(req *rookv1.CompletionRequest) error {
	if req.Model == "" {
		return errors.New("model is required")
	}
	if len(req.Messages) == 0 {
		return errors.New("messages are required")
	}
	return nil
}

// ValidateTranscriptionRequest validates a TranscriptionRequest.
func validateTranscriptionRequest(req *rookv1.TranscriptionRequest) error {
	if req.Model == "" {
		return errors.New("model is required")
	}
	if len(req.Audio) == 0 {
		return errors.New("audio is required")
	}
	return nil
}

// ValidateSynthesisRequest validates a SynthesisRequest.
func validateSynthesisRequest(req *rookv1.SynthesisRequest) error {
	if req.Model == "" {
		return errors.New("model is required")
	}
	if req.Text == "" {
		return errors.New("text is required")
	}
	return nil
}
