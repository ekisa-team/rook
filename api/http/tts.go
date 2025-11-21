package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/ju4n97/rook/internal/backend"
	"github.com/ju4n97/rook/internal/model"
	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
)

type (
	// SynthesisDTO is the DTO for the complete operation.
	SynthesisDTO struct {
		Model   string               `json:"model" required:"true" doc:"Model identifier as defined in rook.yaml"`
		Text    string               `json:"text" required:"true" doc:"Text to synthesize"`
		Options *SynthesisOptionsDTO `json:"options,omitempty" doc:"Optional backend-specific generation parameters"`
	}

	// SynthesisOptionsDTO is the DTO for the complete options.
	SynthesisOptionsDTO struct {
		Parameters map[string]any `json:"parameters,omitempty" doc:"Backend-specific parameters"`
	}
)

// toProtoRequest converts the SynthesisDTO to a protobuf request (rookv1.SynthesisRequest).
func (dto *SynthesisDTO) toProtoSynthesisRequest() (*rookv1.SynthesisRequest, error) {
	req := &rookv1.SynthesisRequest{
		Model: dto.Model,
		Text:  dto.Text,
	}

	if dto.Options != nil && len(dto.Options.Parameters) > 0 {
		paramsStruct, err := structpb.NewStruct(dto.Options.Parameters)
		if err != nil {
			return nil, fmt.Errorf("failed to create structpb: %w", err)
		}

		req.Options = &rookv1.SynthesisOptions{
			Parameters: paramsStruct,
		}
	}

	return req, nil
}

type (
	// SynthesisInput is the huma input for the Synthesis operation.
	SynthesisInput struct {
		Body SynthesisDTO
	}

	// SynthesisOutput is the huma output for the Synthesis operation.
	SynthesisOutput struct {
		Body *rookv1.SynthesisResponse
	}
)

// TTSHandler handles HTTP requests for TTS.
type TTSHandler struct {
	backends *backend.Registry
	models   *model.Registry
}

// NewTTSHandler creates a new TTSHandler instance.
func NewTTSHandler(api huma.API, backends *backend.Registry, models *model.Registry) *TTSHandler {
	h := &TTSHandler{
		backends: backends,
		models:   models,
	}

	huma.Register(api, huma.Operation{
		OperationID:   "synthesize",
		Method:        "POST",
		Path:          "/audio/speech",
		Summary:       "Synthesize text to speech",
		Tags:          []string{"tts"},
		DefaultStatus: http.StatusOK,
	}, h.handleSynthesize)

	return h
}

// handleSynthesize handles the synthesize operation.
func (h *TTSHandler) handleSynthesize(ctx context.Context, input *SynthesisInput) (*SynthesisOutput, error) {
	protoReq, err := input.Body.toProtoSynthesisRequest()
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

	ttsBackend, ok := backendReq.(backend.TTSBackend)
	if !ok {
		return nil, huma.Error405MethodNotAllowed("backend does not support TTS", nil)
	}

	protoReq.Model = modelReq.Path

	resp, err := ttsBackend.Synthesize(ctx, protoReq)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to synthesize", err)
	}

	return &SynthesisOutput{Body: resp}, nil
}
