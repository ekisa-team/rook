package chat

import "github.com/ju4n97/rook/rook-schema/openai"

// Option configures a completion request.
type Option func(*openai.CompletionRequest)

// WithModel sets the model to use.
func WithModel(model string) Option {
	return func(r *openai.CompletionRequest) {
		r.Model = model
	}
}

// WithMaxTokens sets the maximum number of tokens.
func WithMaxTokens(n int) Option {
	return func(r *openai.CompletionRequest) {
		r.MaxTokens = &n
	}
}

// WithTemperature sets the sampling temperature.
func WithTemperature(t float64) Option {
	return func(r *openai.CompletionRequest) {
		r.Temperature = &t
	}
}

// WithTopP sets nucleus sampling probability.
func WithTopP(p float64) Option {
	return func(r *openai.CompletionRequest) {
		r.TopP = &p
	}
}

// WithStop sets stop sequences.
func WithStop(sequences ...string) Option {
	return func(r *openai.CompletionRequest) {
		r.Stop = sequences
	}
}

// WithPresencePenalty sets the presence penalty.
func WithPresencePenalty(p float64) Option {
	return func(r *openai.CompletionRequest) {
		r.PresencePenalty = &p
	}
}

// WithFrequencyPenalty sets the frequency penalty.
func WithFrequencyPenalty(p float64) Option {
	return func(r *openai.CompletionRequest) {
		r.FrequencyPenalty = &p
	}
}

// WithSeed enables deterministic sampling.
func WithSeed(seed int64) Option {
	return func(r *openai.CompletionRequest) {
		r.Seed = &seed
	}
}
