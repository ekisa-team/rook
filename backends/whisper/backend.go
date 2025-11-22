package whisper

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/ju4n97/rook/internal/backend"
	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
	"google.golang.org/protobuf/encoding/protojson"
)

const (
	// backendName identifies this backend implementation.
	backendName = "whisper.cpp"

	// defaultTimeout for HTTP requests to whisper.cpp server.
	defaultTimeout = 5 * time.Minute
)

// Config contains configuration for the llama.cpp backend.
type Config struct {
	// ServerBinPath is the path to the llama.cpp server binary.
	ServerBinPath string

	// Port is the HTTP port for the llama.cpp server.
	Port int

	// Timeout for HTTP requests to the server.
	Timeout time.Duration
}

// Backend implements backend.StreamingBackend for llama.cpp.
type Backend struct {
	serverManager *backend.ServerManager
	serverBinPath string
	client        *http.Client
	port          int
}

// NewBackend creates a new llama.cpp backend instance.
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

// Close shuts down the llama.cpp server.
func (b *Backend) Close() error {
	return b.serverManager.StopServer(backendName, b.port)
}

// Name returns the backend identifier.
func (b *Backend) Name() string {
	return backendName
}

// Transcribe sends a transcription request to the whisper.cpp server.
func (b *Backend) Transcribe(ctx context.Context, req *rookv1.TranscriptionRequest) (*rookv1.TranscriptionResponse, error) {
	if err := b.ensureServerRunning(req.Model); err != nil {
		return nil, err
	}

	start := time.Now()
	respBody, err := b.doRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	defer respBody.Body.Close()

	bodyBytes, err := io.ReadAll(respBody.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	resp := &rookv1.TranscriptionResponse{}

	unmarshaler := protojson.UnmarshalOptions{DiscardUnknown: true}
	if err := unmarshaler.Unmarshal(bodyBytes, resp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	resp.Metadata = &rookv1.Metadata{
		Backend:         backendName,
		Model:           req.Model,
		DurationSeconds: time.Since(start).Seconds(),
	}

	return resp, nil
}

// ensureServerRunning starts the llama.cpp server if not already running.
func (b *Backend) ensureServerRunning(modelPath string) error {
	return b.serverManager.StartServer(backend.ServerConfig{
		Name:       backendName,
		BinPath:    b.serverBinPath,
		Port:       b.port,
		HealthPath: "/health",
		Args: []string{
			"--model", modelPath,
			"--host", "127.0.0.1",
			"--port", strconv.Itoa(b.port),
		},
	})
}

// doRequest executes a non-streaming HTTP request.
func (b *Backend) doRequest(ctx context.Context, req *rookv1.TranscriptionRequest) (*http.Response, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}
	if _, err := part.Write(req.Audio); err != nil {
		return nil, fmt.Errorf("failed to write audio: %w", err)
	}

	if req.Parameters != nil {
		params := req.Parameters.AsMap()
		for key, value := range params {
			writer.WriteField(key, fmt.Sprint(value))
		}
	}

	writer.Close()

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		fmt.Sprintf("http://localhost:%d/inference", b.port),
		body,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	httpResp, err := b.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("whisper.cpp error (status %d): %s", httpResp.StatusCode, body)
	}

	return httpResp, nil
}
