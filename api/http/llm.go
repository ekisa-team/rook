package http

import (
	"context"
	"io"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/sse"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/ju4n97/rook/backends/llama"
	"github.com/ju4n97/rook/rook-go"
	"github.com/ju4n97/rook/rook-go/backend"
	"github.com/ju4n97/rook/rook-schema/openai"
)

type (
	// CompleteRequestDTO is the request body for the Complete operation.
	CompleteRequestDTO struct {
		ModelID    string           `json:"model_id" minLength:"1"`
		Messages   []openai.Message `json:"messages" minItems:"1"`
		Parameters map[string]any   `json:"parameters,omitempty"`
	}

	// CompleteResponseDTO is the response body for the Complete operation.
	CompleteResponseDTO openai.CompletionResponse
)

type (
	// CompleteInput is the huma input for the Complete operation.
	CompleteInput struct {
		Body CompleteRequestDTO
	}

	// CompleteStreamInput is the huma input for the CompleteStream operation.
	CompleteStreamInput struct {
		Body CompleteRequestDTO
	}

	// CompleteOutput is the huma output for the Complete operation.
	CompleteOutput struct {
		Body CompleteResponseDTO
	}

	// StreamEvent is the huma event for the CompleteStream operation.
	StreamEvent struct {
		Chunk *openai.CompletionChunk `json:"chunk,omitempty"`
		Error string                  `json:"error,omitempty"`
	}
)

// LLMHandler handles HTTP requests for LLM.
type LLMHandler struct {
	client *rook.Client
}

// NewLLMHandler creates a new LLMHandler instance.
func NewLLMHandler(api huma.API, client *rook.Client) *LLMHandler {
	h := &LLMHandler{
		client: client,
	}

	huma.Register(api, huma.Operation{
		OperationID:   "complete",
		Method:        "POST",
		Path:          "/chat/completions",
		Summary:       "Complete text from a chat prompt",
		Tags:          []string{"llm"},
		DefaultStatus: http.StatusOK,
	}, h.handleComplete)

	sse.Register(api, huma.Operation{
		OperationID: "complete-stream",
		Method:      "POST",
		Path:        "/chat/completions/stream",
		Summary:     "Complete stream of text from a chat prompt (SSE)",
		Tags:        []string{"llm"},
	}, map[string]any{
		"message": StreamEvent{},
	}, h.handleCompleteStream)

	return h
}

// handleComplete handles the complete operation.
func (h *LLMHandler) handleComplete(ctx context.Context, input *CompleteInput) (*CompleteOutput, error) {
	provider := llama.BackendName

	resp, err := h.client.Chat.Complete(ctx, input.Body.Messages,
		backend.WithBackend(backend.BackendType(provider)),
		backend.WithModel(input.Body.ModelID),
		backend.WithParameters(input.Body.Parameters),
	)
	if err != nil {
		st, ok := status.FromError(err)
		if !ok {
			return nil, huma.Error500InternalServerError("failed to complete", err)
		}

		switch st.Code() {
		case codes.NotFound:
			return nil, huma.Error404NotFound(st.Message(), err)
		case codes.InvalidArgument:
			return nil, huma.Error400BadRequest(st.Message(), err)
		default:
			return nil, huma.Error500InternalServerError("failed to complete", err)
		}
	}

	return &CompleteOutput{
		Body: CompleteResponseDTO(*resp),
	}, nil
}

// handleCompleteStream handles the complete-stream operation.
func (h *LLMHandler) handleCompleteStream(ctx context.Context, input *CompleteStreamInput, send sse.Sender) {
	provider := llama.BackendName

	stream, err := h.client.Chat.Stream(ctx, input.Body.Messages,
		backend.WithBackend(backend.BackendType(provider)),
		backend.WithModel(input.Body.ModelID),
		backend.WithParameters(input.Body.Parameters),
	)
	if err != nil {
		st, ok := status.FromError(err)
		if !ok {
			send.Data(StreamEvent{
				Error: "failed to complete: " + err.Error(),
			})
			return
		}

		switch st.Code() {
		case codes.NotFound:
			send.Data(StreamEvent{
				Error: "model not found: " + st.Message(),
			})
		case codes.InvalidArgument:
			send.Data(StreamEvent{
				Error: "invalid argument: " + st.Message(),
			})
		default:
			send.Data(StreamEvent{
				Error: "failed to complete: " + st.Message(),
			})
		}
		return
	}
	defer stream.Close()

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			send.Data(StreamEvent{
				Error: "error receiving chunk: " + err.Error(),
			})
			return
		}

		send.Data(StreamEvent{
			Chunk: chunk,
		})
	}
}
