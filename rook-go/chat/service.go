package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	inferencev1 "github.com/ju4n97/rook/rook-go/pb/inference/v1"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/ju4n97/rook/rook-schema/openai"
)

// Service provides access to language model completions.
// Use this service for text generation, conversations, and function calling.
type Service struct {
	client inferencev1.InferenceServiceClient
}

// NewService creates a new ChatService instance.
func NewService(client inferencev1.InferenceServiceClient) *Service {
	return &Service{
		client: client,
	}
}

// Complete creates a chat completion.
func (s *Service) Complete(ctx context.Context, messages []openai.Message, opts ...Option) (*openai.CompletionResponse, error) {
	req := &openai.CompletionRequest{
		Messages: messages,
	}

	for _, opt := range opts {
		opt(req)
	}

	if err := validateRequest(req); err != nil {
		return nil, err
	}

	pbReq, err := s.buildRequest(req)
	if err != nil {
		return nil, err
	}

	pbResp, err := s.client.Infer(ctx, pbReq)
	if err != nil {
		return nil, fmt.Errorf("chat completion failed: %w", err)
	}

	return s.parseResponse(pbResp, req.Model)
}

// Stream creates a streaming chat completion.
func (s *Service) Stream(ctx context.Context, messages []openai.Message, opts ...Option) (*Stream, error) {
	req := &openai.CompletionRequest{
		Messages: messages,
	}

	// Apply options
	for _, opt := range opts {
		opt(req)
	}

	stream := true
	req.Stream = &stream

	if err := validateRequest(req); err != nil {
		return nil, err
	}

	pbReq, err := s.buildRequest(req)
	if err != nil {
		return nil, err
	}

	// Create stream
	grpcStream, err := s.client.InferStream(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create stream: %w", err)
	}

	// Send request
	if err := grpcStream.Send(pbReq); err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	if err := grpcStream.CloseSend(); err != nil {
		return nil, fmt.Errorf("failed to close send: %w", err)
	}

	return &Stream{
		stream: grpcStream,
		model:  req.Model,
	}, nil
}

// buildRequest converts CompletionRequest to protobuf.
func (s *Service) buildRequest(req *openai.CompletionRequest) (*inferencev1.InferenceRequest, error) {
	// Marshal messages
	messagesJSON, err := json.Marshal(req.Messages)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal messages: %w", err)
	}

	// Build parameters
	params := map[string]interface{}{
		"messages": string(messagesJSON),
	}

	if req.MaxTokens != nil {
		params["max_tokens"] = *req.MaxTokens
	}
	if req.Temperature != nil {
		params["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		params["top_p"] = *req.TopP
	}
	if len(req.Stop) > 0 {
		params["stop"] = req.Stop
	}
	if req.PresencePenalty != nil {
		params["presence_penalty"] = *req.PresencePenalty
	}
	if req.FrequencyPenalty != nil {
		params["frequency_penalty"] = *req.FrequencyPenalty
	}
	if req.Seed != nil {
		params["seed"] = *req.Seed
	}

	pbParams, err := structpb.NewStruct(params)
	if err != nil {
		return nil, fmt.Errorf("failed to build parameters: %w", err)
	}

	return &inferencev1.InferenceRequest{
		Provider:   "llama.cpp", // TODO: figure out best way to set provider
		ModelId:    req.Model,
		Parameters: pbParams,
		Input:      []byte{},
	}, nil
}

// parseResponse converts protobuf response to CompletionResponse.
func (s *Service) parseResponse(pbResp *inferencev1.InferenceResponse, model string) (*openai.CompletionResponse, error) {
	return &openai.CompletionResponse{
		ID:      uuid.NewString(),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   model,
		Choices: []openai.CompletionChoice{
			{
				Index: 0,
				Message: openai.Message{
					Role:    openai.RoleAssistant,
					Content: string(pbResp.Output),
				},
				FinishReason: openai.FinishReasonStop,
			},
		},
		Usage: openai.Usage{
			// TODO: Parse from response metadata
			PromptTokens:     0,
			CompletionTokens: 0,
			TotalTokens:      0,
		},
	}, nil
}

func validateRequest(req *openai.CompletionRequest) error {
	if len(req.Messages) == 0 {
		return errors.New("messages cannot be empty")
	}
	if req.Model == "" {
		return errors.New("model is required")
	}
	return nil
}
