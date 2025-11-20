package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ju4n97/rook/rook-go/backend"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/ju4n97/rook/rook-schema/openai"
	inferencev1 "github.com/ju4n97/rook/rook-schema/pb/inference/v1"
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
func (s *Service) Complete(ctx context.Context, messages []openai.Message, opts ...backend.RequestOption) (*openai.CompletionResponse, error) {
	req := &backend.RequestOptions{}

	for _, opt := range opts {
		opt(req)
	}

	if err := validateRequest(req, messages); err != nil {
		return nil, err
	}

	pbReq, err := s.buildRequest(req, messages)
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
func (s *Service) Stream(ctx context.Context, messages []openai.Message, opts ...backend.RequestOption) (*Stream, error) {
	req := &backend.RequestOptions{}

	for _, opt := range opts {
		opt(req)
	}

	req.Parameters["stream"] = true

	if err := validateRequest(req, messages); err != nil {
		return nil, err
	}

	pbReq, err := s.buildRequest(req, messages)
	if err != nil {
		return nil, err
	}

	grpcStream, err := s.client.InferStream(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create stream: %w", err)
	}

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

// validateRequest checks if the request options and messages are valid.
func validateRequest(req *backend.RequestOptions, messages []openai.Message) error {
	if len(messages) == 0 {
		return errors.New("messages are required")
	}
	if req == nil {
		return errors.New("request is required")
	}
	if req.Backend == "" {
		return errors.New("backend is required")
	}
	if req.Model == "" {
		return errors.New("model is required")
	}

	return nil
}

// buildRequest converts CompletionRequest to protobuf.
func (s *Service) buildRequest(req *backend.RequestOptions, messages []openai.Message) (*inferencev1.InferenceRequest, error) {
	messagesJSON, err := json.Marshal(messages)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal messages: %w", err)
	}

	req.Parameters["messages"] = string(messagesJSON)

	pbParams, err := structpb.NewStruct(req.Parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to build parameters: %w", err)
	}

	return &inferencev1.InferenceRequest{
		Provider:   string(req.Backend),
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
