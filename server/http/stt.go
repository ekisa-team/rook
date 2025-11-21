package http

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/ju4n97/rook/internal/backend"
	"github.com/ju4n97/rook/internal/model"
	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
)

type (
	// TranscriptionDTO is the DTO for the complete operation.
	TranscriptionDTO struct {
		Model     string                   `json:"model" required:"true" doc:"Model identifier as defined in rook.yaml"`
		AudioFile huma.FormFile            `contentType:"audio/*,application/octet-stream" form:"audio_file" required:"true" doc:"Audio file to transcribe"`
		Options   *TranscriptionOptionsDTO `json:"options,omitempty" doc:"Optional backend-specific generation parameters"`
	}

	// TranscriptionOptionsDTO is the DTO for the complete options.
	TranscriptionOptionsDTO struct {
		Parameters map[string]any `json:"parameters,omitempty" doc:"Backend-specific parameters"`
	}
)

// toProtoTranscriptionRequest converts the TranscriptionDTO to a protobuf request (rookv1.TranscriptionRequest).
func (dto *TranscriptionDTO) toProtoTranscriptionRequest() (*rookv1.TranscriptionRequest, error) {
	audioBytes, err := io.ReadAll(dto.AudioFile)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to read audio file", err)
	}

	req := &rookv1.TranscriptionRequest{
		Model: dto.Model,
		Audio: audioBytes,
	}

	if dto.Options != nil && len(dto.Options.Parameters) > 0 {
		paramsStruct, err := structpb.NewStruct(dto.Options.Parameters)
		if err != nil {
			return nil, fmt.Errorf("failed to create structpb: %w", err)
		}

		req.Options = &rookv1.TranscriptionOptions{
			Parameters: paramsStruct,
		}
	}

	return req, nil
}

type (
	// TranscriptionInput is the huma input for the Transcription operation.
	TranscriptionInput struct {
		Body TranscriptionDTO
	}

	// TranscriptionOutput is the huma output for the Transcription operation.
	TranscriptionOutput struct {
		Body *rookv1.TranscriptionResponse
	}
)

// STTHandler handles HTTP requests for STT.
type STTHandler struct {
	backends *backend.Registry
	models   *model.Registry
}

// NewSTTHandler creates a new STTHandler instance.
func NewSTTHandler(api huma.API, backends *backend.Registry, models *model.Registry) *STTHandler {
	h := &STTHandler{
		backends: backends,
		models:   models,
	}

	huma.Register(api, huma.Operation{
		OperationID:   "transcribe",
		Method:        "POST",
		Path:          "/audio/transcriptions",
		Summary:       "Transcribe audio to text",
		Tags:          []string{"stt"},
		DefaultStatus: http.StatusOK,
	}, h.handleTranscribe)

	return h
}

// handleTranscribe handles the transcribe operation.
func (h *STTHandler) handleTranscribe(ctx context.Context, input *TranscriptionInput) (*TranscriptionOutput, error) {
	protoReq, err := input.Body.toProtoTranscriptionRequest()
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

	sttBackend, ok := backendReq.(backend.STTBackend)
	if !ok {
		return nil, huma.Error405MethodNotAllowed("backend does not support STT", nil)
	}

	protoReq.Model = modelReq.Path

	resp, err := sttBackend.Transcribe(ctx, protoReq)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to transcribe", err)
	}

	return &TranscriptionOutput{Body: resp}, nil
}
