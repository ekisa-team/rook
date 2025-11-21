package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/sse"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/ju4n97/rook/internal/backend"
	"github.com/ju4n97/rook/internal/model"
	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
)

type (
	// CompletionDTO is the DTO for the complete operation.
	CompletionDTO struct {
		Model    string                `json:"model" required:"true" doc:"Model identifier as defined in rook.yaml"`
		Messages []*rookv1.Message     `json:"messages" minItems:"1" doc:"Conversation messages in chronological order"`
		Options  *CompletionOptionsDTO `json:"options,omitempty" doc:"Optional backend-specific generation parameters"`
	}

	// CompletionOptionsDTO is the DTO for the complete options.
	CompletionOptionsDTO struct {
		Parameters map[string]any `json:"parameters,omitempty" doc:"Backend-specific parameters"`
	}
)

// toProtoRequest converts the CompletionDTO to a protobuf request (rookv1.CompletionRequest).
func (dto *CompletionDTO) toProtoCompletionRequest() (*rookv1.CompletionRequest, error) {
	req := &rookv1.CompletionRequest{
		Model:    dto.Model,
		Messages: dto.Messages,
	}

	if dto.Options != nil && len(dto.Options.Parameters) > 0 {
		paramsStruct, err := structpb.NewStruct(dto.Options.Parameters)
		if err != nil {
			return nil, fmt.Errorf("failed to create structpb: %w", err)
		}

		req.Options = &rookv1.CompletionOptions{
			Parameters: paramsStruct,
		}
	}

	return req, nil
}

type (
	// CompletionInput is the huma input for the Complete operation.
	CompletionInput struct {
		Body CompletionDTO
	}

	// CompletionStreamInput is the huma input for the CompleteStream operation.
	CompletionStreamInput struct {
		Body CompletionDTO
	}

	// CompletionOutput is the huma output for the Complete operation.
	CompletionOutput struct {
		Body *rookv1.CompletionResponse
	}
)

// LLMHandler handles HTTP requests for LLM.
type LLMHandler struct {
	backends *backend.Registry
	models   *model.Registry
}

// NewLLMHandler creates a new LLMHandler instance.
func NewLLMHandler(api huma.API, backends *backend.Registry, models *model.Registry) *LLMHandler {
	h := &LLMHandler{
		backends: backends,
		models:   models,
	}

	huma.Register(api, huma.Operation{
		OperationID:   "complete",
		Method:        "POST",
		Path:          "/chat/completions",
		Summary:       "Create a chat completion",
		Tags:          []string{"llm"},
		DefaultStatus: http.StatusOK,
	}, h.handleComplete)

	sse.Register(api, huma.Operation{
		OperationID: "complete-stream",
		Method:      "POST",
		Path:        "/chat/completions/stream",
		Summary:     "Create a streaming chat completion",
		Tags:        []string{"llm"},
	}, map[string]any{
		"chunk": rookv1.CompletionChunk{},
	}, h.handleCompleteStream)

	return h
}

// handleComplete handles the complete operation.
func (h *LLMHandler) handleComplete(ctx context.Context, input *CompletionInput) (*CompletionOutput, error) {
	protoReq, err := input.Body.toProtoCompletionRequest()
	if err != nil {
		return nil, huma.Error400BadRequest("invalid parameters: " + err.Error())
	}

	modelReq, ok := h.models.Get(protoReq.Model)
	if !ok {
		return nil, huma.Error404NotFound("model not found", nil)
	}

	backendReq, ok := h.backends.Get(modelReq.Config.Backend)
	if !ok {
		return nil, huma.Error404NotFound("backend not found", nil)
	}

	llmBackend, ok := backendReq.(backend.LLMBackend)
	if !ok {
		return nil, huma.Error405MethodNotAllowed("backend does not support LLM", nil)
	}

	protoReq.Model = modelReq.Path

	resp, err := llmBackend.Complete(ctx, protoReq)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to complete", err)
	}

	return &CompletionOutput{Body: resp}, nil
}

// handleCompleteStream handles the complete-stream operation.
func (h *LLMHandler) handleCompleteStream(ctx context.Context, input *CompletionStreamInput, send sse.Sender) {
	protoReq, err := input.Body.toProtoCompletionRequest()
	if err != nil {
		send.Data(map[string]any{"error": "invalid parameters: " + err.Error()})
		return
	}

	modelReq, ok := h.models.Get(protoReq.Model)
	if !ok {
		send.Data(map[string]any{"error": "model not found: " + protoReq.Model})
		return
	}

	backendReq, ok := h.backends.Get(modelReq.Config.Backend)
	if !ok {
		send.Data(map[string]any{"error": "backend not found: " + modelReq.Config.Backend})
		return
	}

	llmBackend, ok := backendReq.(backend.LLMBackend)
	if !ok {
		send.Data(map[string]any{"error": "backend does not support LLM: " + modelReq.Config.Backend})
		return
	}

	protoReq.Model = modelReq.Path

	chunksCh, err := llmBackend.CompleteStream(ctx, protoReq)
	if err != nil {
		send.Data(map[string]any{"error": err.Error()})
		return
	}

	marshaler := protojson.MarshalOptions{
		UseProtoNames:   true,  // use proto field names (snake_case)
		EmitUnpopulated: false, // don't send zero values
	}

	for chunk := range chunksCh {
		// marshal the entire chunk with proper JSON field names
		jsonBytes, err := marshaler.Marshal(chunk)
		if err != nil {
			send.Data(map[string]any{"error": "failed to marshal chunk: " + err.Error()})
			return
		}

		// unmarshal back to map for SSE sending
		var chunkMap map[string]any
		if err := json.Unmarshal(jsonBytes, &chunkMap); err != nil {
			send.Data(map[string]any{"error": "failed to process chunk: " + err.Error()})
			return
		}

		send.Data(chunkMap)

		if _, isComplete := chunk.Chunk.(*rookv1.CompletionChunk_Complete); isComplete {
			return
		}
		if _, isError := chunk.Chunk.(*rookv1.CompletionChunk_Error); isError {
			return
		}
	}
}
