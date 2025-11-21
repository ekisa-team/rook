package chat

import (
	"io"

	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
)

// Stream provides access to streaming completion chunks.
type Stream struct {
	stream rookv1.LLMService_CompleteStreamClient
	closed bool
}

// Recv receives the next chunk from the stream.
// Returns io.EOF when the stream is complete.
func (s *Stream) Recv() (*rookv1.CompletionChunk, error) {
	if s.closed {
		return nil, io.EOF
	}

	chunk, err := s.stream.Recv()
	if err == io.EOF {
		s.closed = true
		return nil, io.EOF
	}
	if err != nil {
		return nil, err
	}

	return chunk, nil
}

// Close closes the stream.
func (s *Stream) Close() error {
	if !s.closed {
		s.closed = true
	}
	return nil
}
