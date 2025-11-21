package chat

import (
	"context"
	"errors"
	"fmt"

	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
	"github.com/ju4n97/rook/rook-go/backend"
	"google.golang.org/protobuf/types/known/structpb"
)

// Service provides access to language model completions.
type Service struct {
	client rookv1.LLMServiceClient
}

// NewService creates a new chat service.
func NewService(client rookv1.LLMServiceClient) *Service {
	return &Service{client: client}
}

// Complete creates a chat completion.
//
// Example:
//
//	resp, err := client.Chat.Complete(ctx,
//	    []rookv1.Message{
//	        {Role: "system", Content: "You are helpful."},
//	        {Role: "user", Content: "Tell me a random useful fact."},
//	    },
//	    backend.WithModel("llama-cpp-qwen2.5-1.5b-instruct"),
//	    backend.WithParameter("temperature", 0.7),
//	)
func (s *Service) Complete(ctx context.Context, messages []*rookv1.Message, opts ...backend.RequestOption) (*rookv1.CompletionResponse, error) {
	if len(messages) == 0 {
		return nil, errors.New("messages are required")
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

	req := &rookv1.CompletionRequest{
		Model:    options.Model,
		Messages: messages,
	}

	paramsStruct, err := structpb.NewStruct(options.Parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to create struct: %w", err)
	}

	req.Options = &rookv1.CompletionOptions{
		Parameters: paramsStruct,
	}

	resp, err := s.client.Complete(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// Stream creates a streaming chat completion.
//
// Example:
//
//	stream, err := client.Chat.Stream(ctx,
//	    []rookv1.Message{
//	        {Role: "user", Content: "Count to 10"},
//	    },
//	    backend.WithModel("llama-cpp-qwen2.5-1.5b-instruct"),
//	)
//	if err != nil {
//	    return err
//	}
//	defer stream.Close()
//
//	for {
//	    chunk, err := stream.Recv()
//	    if err == io.EOF {
//	        break
//	    }
//	    if err != nil {
//	        return err
//	    }
//	    // Handle chunk
//	}
func (s *Service) Stream(ctx context.Context, messages []*rookv1.Message, opts ...backend.RequestOption) (*Stream, error) {
	if len(messages) == 0 {
		return nil, errors.New("messages are required")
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

	req := &rookv1.CompletionRequest{
		Model:    options.Model,
		Messages: messages,
	}

	paramsStruct, err := structpb.NewStruct(options.Parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to create struct: %w", err)
	}

	req.Options = &rookv1.CompletionOptions{
		Parameters: paramsStruct,
	}

	stream, err := s.client.CompleteStream(ctx, req)
	if err != nil {
		return nil, err
	}

	return &Stream{stream: stream}, nil
}
