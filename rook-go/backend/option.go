package backend

import (
	"maps"
)

// RequestOptions contains options for inference requests.
type RequestOptions struct {
	Model      string
	Parameters map[string]any
}

// RequestOption configures an inference request.
type RequestOption func(*RequestOptions)

// WithModel sets the model to use (model ID from rook.yaml).
func WithModel(model string) RequestOption {
	return func(r *RequestOptions) {
		r.Model = model
	}
}

// WithParameter sets a single parameter.
func WithParameter(key string, value any) RequestOption {
	return func(r *RequestOptions) {
		if r.Parameters == nil {
			r.Parameters = map[string]any{}
		}
		r.Parameters[key] = value
	}
}

// WithParameters sets multiple parameters at once.
func WithParameters(params map[string]any) RequestOption {
	return func(r *RequestOptions) {
		if r.Parameters == nil {
			r.Parameters = map[string]any{}
		}
		maps.Copy(r.Parameters, params)
	}
}
