package whispercpp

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
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	// backendName identifies this backend implementation.
	backendName = "whisper.cpp"

	// defaultTimeout for HTTP requests to whisper.cpp server.
	defaultTimeout = 5 * time.Minute
)

// Config contains configuration for the llama.cpp backend.
type Config struct {
	// BinPath is the path to the llama.cpp server binary.
	BinPath string

	// Port is the HTTP port for the llama.cpp server.
	Port int

	// Timeout for HTTP requests to the server.
	Timeout time.Duration
}

// Backend implements backend.StreamingBackend for llama.cpp.
type Backend struct {
	serverManager *backend.ServerManager
	client        *http.Client
	binPath       string
	port          int
}

// NewBackend creates a new llama.cpp backend instance.
func NewBackend(cfg *Config, serverManager *backend.ServerManager) (*Backend, error) {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}

	return &Backend{
		binPath:       cfg.BinPath,
		port:          cfg.Port,
		serverManager: serverManager,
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

	var resp rookv1.TranscriptionResponse
	if err := protojson.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	resp.Metadata = &rookv1.Metadata{
		Backend:         backendName,
		Model:           req.Model,
		Timestamp:       timestamppb.New(start),
		DurationSeconds: time.Since(start).Seconds(),
	}

	return &resp, nil
}

// TranscribeStream sends a streaming transcription request to the whisper.cpp server.
func (b *Backend) TranscribeStream(ctx context.Context, audioStream <-chan *rookv1.AudioChunk) (*rookv1.TranscriptionResponse, error) {
	// buffering all audio chunks before processing since whisper.cpp does not support streaming input
	var audioBuffer bytes.Buffer
	for chunk := range audioStream {
		if _, err := audioBuffer.Write(chunk.Data); err != nil {
			return nil, fmt.Errorf("failed to buffer audio chunk: %w", err)
		}
	}

	req := &rookv1.TranscriptionRequest{
		Audio: audioBuffer.Bytes(),
	}

	return b.Transcribe(ctx, req)
}

// ensureServerRunning starts the llama.cpp server if not already running.
func (b *Backend) ensureServerRunning(modelPath string) error {
	return b.serverManager.StartServer(backend.ServerConfig{
		Name:       backendName,
		BinPath:    b.binPath,
		Port:       b.port,
		HealthPath: "/health",
		Args: []string{
			"--model", modelPath,
			"--host", "127.0.0.1",
			"--port", strconv.Itoa(b.port),
		},
	})
}

func (b *Backend) doRequest(ctx context.Context, req *rookv1.TranscriptionRequest) ([]byte, error) {
	// build multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// add audio file
	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}
	if _, err := part.Write(req.Audio); err != nil {
		return nil, fmt.Errorf("failed to write audio: %w", err)
	}

	// add optional parameters
	if req.Options != nil && req.Options.Parameters != nil {
		params := req.Options.Parameters.AsMap()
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
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("whisper.cpp error (status %d): %s", httpResp.StatusCode, respBody)
	}

	return respBody, nil
}
