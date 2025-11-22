package piper

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/ju4n97/rook/internal/backend"
	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
)

const (
	// backendName identifies this backend implementation.
	backendName = "piper"

	// defaultTimeout for HTTP requests to piper server.
	defaultTimeout = 5 * time.Minute
)

// Config contains configuration for the piper backend.
type Config struct {
	// ServerBinPath is the path to the Python server script or uvicorn.
	ServerBinPath string

	// Port is the HTTP port for the piper server.
	Port int

	// Timeout for HTTP requests to the server.
	Timeout time.Duration
}

// Backend implements backend.StreamingBackend for piper.
type Backend struct {
	serverManager *backend.ServerManager
	serverBinPath string
	client        *http.Client
	port          int
}

// synthesisRequest matches the Python Pydantic model.
type synthesisRequest struct {
	Text           string  `json:"text"`
	ModelPath      string  `json:"model_path"`
	UseCUDA        bool    `json:"use_cuda"`
	Volume         float64 `json:"volume"`
	LengthScale    float64 `json:"length_scale"`
	NoiseScale     float64 `json:"noise_scale"`
	NoiseWScale    float64 `json:"noise_w_scale"`
	NormalizeAudio bool    `json:"normalize_audio"`
}

// NewBackend creates a new piper backend instance.
func NewBackend(cfg *Config, serverManager *backend.ServerManager) (*Backend, error) {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}

	return &Backend{
		serverManager: serverManager,
		serverBinPath: cfg.ServerBinPath,
		port:          cfg.Port,
		client:        &http.Client{Timeout: timeout},
	}, nil
}

// Close shuts down the piper server.
func (b *Backend) Close() error {
	return b.serverManager.StopServer(backendName, b.port)
}

// Name returns the backend identifier.
func (b *Backend) Name() string {
	return backendName
}

// Synthesize sends a text-to-speech synthesis request to the piper server.
func (b *Backend) Synthesize(ctx context.Context, req *rookv1.SynthesisRequest) (*rookv1.SynthesisResponse, error) {
	if err := b.ensureServerRunning(); err != nil {
		return nil, err
	}

	start := time.Now()
	respBody, err := b.doRequest(ctx, req, false)
	if err != nil {
		return nil, err
	}
	defer respBody.Body.Close()

	audioBytes, err := io.ReadAll(respBody.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	resp := &rookv1.SynthesisResponse{
		Audio: audioBytes,
		Metadata: &rookv1.Metadata{
			Backend:         backendName,
			Model:           req.Model,
			DurationSeconds: time.Since(start).Seconds(),
		},
	}

	return resp, nil
}

// SynthesizeStream sends a streaming text-to-speech synthesis request.
func (b *Backend) SynthesizeStream(ctx context.Context, req *rookv1.SynthesisRequest) (io.ReadCloser, error) {
	if err := b.ensureServerRunning(); err != nil {
		return nil, err
	}

	respBody, err := b.doRequest(ctx, req, true)
	if err != nil {
		return nil, err
	}

	return respBody.Body, nil
}

// ensureServerRunning starts the piper server if not already running.
func (b *Backend) ensureServerRunning() error {
	return b.serverManager.StartServer(backend.ServerConfig{
		Name:       backendName,
		BinPath:    b.serverBinPath,
		Port:       b.port,
		HealthPath: "/health",
		Args: []string{
			"--host", "0.0.0.0",
			"--port", strconv.Itoa(b.port),
		},
	})
}

// doRequest executes an HTTP request to the piper server.
func (b *Backend) doRequest(ctx context.Context, req *rookv1.SynthesisRequest, stream bool) (*http.Response, error) {
	endpoint := "/synthesize"
	if stream {
		endpoint = "/synthesize/stream"
	}

	synthReq := synthesisRequest{
		Text:           req.Text,
		ModelPath:      req.Model,
		UseCUDA:        false,
		Volume:         1.0,
		LengthScale:    1.0,
		NoiseScale:     0.5,
		NoiseWScale:    0.96,
		NormalizeAudio: true,
	}

	if req.Parameters != nil {
		params := req.Parameters.AsMap()
		if v, ok := params["use_cuda"].(bool); ok {
			synthReq.UseCUDA = v
		}
		if v, ok := params["volume"].(float64); ok {
			synthReq.Volume = v
		}
		if v, ok := params["length_scale"].(float64); ok {
			synthReq.LengthScale = v
		}
		if v, ok := params["noise_scale"].(float64); ok {
			synthReq.NoiseScale = v
		}
		if v, ok := params["noise_w_scale"].(float64); ok {
			synthReq.NoiseWScale = v
		}
		if v, ok := params["normalize_audio"].(bool); ok {
			synthReq.NormalizeAudio = v
		}
	}

	bodyBytes, err := json.Marshal(synthReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		fmt.Sprintf("http://localhost:%d%s", b.port, endpoint),
		bytes.NewReader(bodyBytes),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := b.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, fmt.Errorf("piper server error (status %d): %s", httpResp.StatusCode, body)
	}

	return httpResp, nil
}
