package backend

import (
	"github.com/ju4n97/rook/rook-go/chat"
	"github.com/ju4n97/rook/rook-schema/openai"
)

// LlamaCppOptions contains llama.cpp-specific configuration.
type LlamaCppOptions struct {
	// MaxTokens limits the length of the generated response.
	MaxTokens int

	// Temperature controls randomness (0.0 to 2.0).
	Temperature float64

	// TopP controls diversity via nucleus sampling (0.0 to 1.0).
	TopP float64

	// TopK limits the number of highest probability tokens to consider.
	TopK int

	// RepeatPenalty penalizes repetition (1.0 = no penalty).
	RepeatPenalty float64

	// PresencePenalty penalizes tokens based on presence (-2.0 to 2.0).
	PresencePenalty float64

	// FrequencyPenalty penalizes tokens based on frequency (-2.0 to 2.0).
	FrequencyPenalty float64

	// Stop sequences where generation should stop.
	Stop []string

	// Seed for deterministic sampling.
	Seed *int64

	// SystemPrompt overrides the system message.
	SystemPrompt string
}

// WithLlamaCpp configures the request to use a llama.cpp backend.
// This provides type-safe configuration specific to llama.cpp.
//
// Example:
//
//	resp, err := client.Chat.Complete(ctx, messages,
//	    rook.WithLlamaCpp("qwen2.5-1.5b", rook.LlamaCppOptions{
//	        Temperature:   0.7,
//	        MaxTokens:     150,
//	        RepeatPenalty: 1.1,
//	    }),
//	)
func WithLlamaCpp(modelID string, opts LlamaCppOptions) chat.Option {
	return func(r *openai.CompletionRequest) {
		r.Model = modelID

		if opts.MaxTokens > 0 {
			r.MaxTokens = &opts.MaxTokens
		}
		if opts.Temperature > 0 {
			r.Temperature = &opts.Temperature
		}
		if opts.TopP > 0 {
			r.TopP = &opts.TopP
		}
		if opts.PresencePenalty != 0 {
			r.PresencePenalty = &opts.PresencePenalty
		}
		if opts.FrequencyPenalty != 0 {
			r.FrequencyPenalty = &opts.FrequencyPenalty
		}
		if len(opts.Stop) > 0 {
			r.Stop = opts.Stop
		}
		if opts.Seed != nil {
			r.Seed = opts.Seed
		}

		// TODO: figure out TopK, RepeatPenalty, SystemPrompt
	}
}
