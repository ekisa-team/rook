package backend

import "maps"

// RequestOptions contains options for a completion request.
type RequestOptions struct {
	Backend    BackendType
	Model      string
	Parameters map[string]any
}

// RequestOption configures a completion request.
type RequestOption func(*RequestOptions)

// WithBackend sets the backend to use.
func WithBackend(backend BackendType) RequestOption {
	return func(r *RequestOptions) {
		r.Backend = backend
	}
}

// WithModel sets the model to use.
func WithModel(model string) RequestOption {
	return func(r *RequestOptions) {
		r.Model = model
	}
}

// WithParameter sets a custom parameter for the completion request.
func WithParameter(key string, value any) RequestOption {
	return func(r *RequestOptions) {
		if r.Parameters == nil {
			r.Parameters = map[string]any{}
		}
		r.Parameters[key] = value
	}
}

// WithParameters sets multiple custom parameters for the completion request.
func WithParameters(params map[string]any) RequestOption {
	return func(r *RequestOptions) {
		if r.Parameters == nil {
			r.Parameters = map[string]any{}
		}
		maps.Copy(r.Parameters, params)
	}
}
