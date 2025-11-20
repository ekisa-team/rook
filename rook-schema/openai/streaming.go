package openai

// CompletionChunk represents a streaming chunk.
type CompletionChunk struct {
	ID      string                  `json:"id"`
	Object  string                  `json:"object"`
	Created int64                   `json:"created"`
	Model   string                  `json:"model"`
	Choices []CompletionChunkChoice `json:"choices"`
}

// CompletionChunkChoice represents a streaming choice.
type CompletionChunkChoice struct {
	Index        int           `json:"index"`
	Delta        MessageDelta  `json:"delta"`
	FinishReason *FinishReason `json:"finish_reason,omitempty"`
}

// MessageDelta represents an incremental update.
type MessageDelta struct {
	Role    MessageRole `json:"role,omitempty"`
	Content string      `json:"content,omitempty"`
}
