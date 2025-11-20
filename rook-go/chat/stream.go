package chat

import (
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/ju4n97/rook/rook-schema/openai"
	inferencev1 "github.com/ju4n97/rook/rook-schema/pb/inference/v1"
)

// Stream provides access to streaming completion chunks.
type Stream struct {
	stream inferencev1.InferenceService_InferStreamClient
	model  string
	closed bool
}

// Recv receives the next chunk from the stream.
func (s *Stream) Recv() (*openai.CompletionChunk, error) {
	if s.closed {
		return nil, io.EOF
	}

	pbChunk, err := s.stream.Recv()
	if err == io.EOF {
		s.closed = true
		return nil, io.EOF
	}
	if err != nil {
		return nil, err
	}

	content := string(pbChunk.Data)

	return &openai.CompletionChunk{
		ID:      uuid.NewString(),
		Object:  "chat.completion.chunk",
		Created: time.Now().Unix(),
		Model:   s.model,
		Choices: []openai.CompletionChunkChoice{
			{
				Index: 0,
				Delta: openai.MessageDelta{
					Content: content,
				},
			},
		},
	}, nil
}

// Close closes the stream.
func (s *Stream) Close() error {
	if !s.closed {
		s.closed = true
	}
	return nil
}
