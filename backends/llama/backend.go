package llama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strconv"
	"time"

	"github.com/ju4n97/rook/internal/backend"
	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
	"google.golang.org/protobuf/encoding/protojson"
)

const (
	// backendName identifies this backend implementation.
	backendName = "llama.cpp"

	// defaultTimeout for HTTP requests to llama.cpp server.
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

// Complete constructs and sends a completion request to the llama.cpp server.
func (b *Backend) Complete(ctx context.Context, req *rookv1.CompletionRequest) (*rookv1.CompletionResponse, error) {
	if err := b.ensureServerRunning(req.Model); err != nil {
		return nil, err
	}

	reqBody, err := b.buildRequestBody(req, false)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	start := time.Now()
	respBody, err := b.doRequest(ctx, jsonData)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer respBody.Body.Close()

	bodyBytes, err := io.ReadAll(respBody.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	resp := &rookv1.CompletionResponse{}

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

// CompleteStream sends a streaming completion request to the llama.cpp server.
func (b *Backend) CompleteStream(ctx context.Context, req *rookv1.CompletionRequest) (<-chan *rookv1.CompletionChunk, error) {
	if err := b.ensureServerRunning(req.Model); err != nil {
		return nil, err
	}

	reqBody, err := b.buildRequestBody(req, true)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpResp, err := b.doStreamRequest(ctx, jsonData)
	if err != nil {
		return nil, fmt.Errorf("streaming request failed: %w", err)
	}

	chunksCh := make(chan *rookv1.CompletionChunk, 10)
	go b.streamResponse(ctx, httpResp, req.Model, chunksCh)

	return chunksCh, nil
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

// buildRequest constructs an OpenAI-compatible request for llama.cpp.
func (b *Backend) buildRequestBody(req *rookv1.CompletionRequest, stream bool) (map[string]any, error) {
	llamaReq := map[string]any{
		"model":  req.Model,
		"stream": stream,
	}

	messages := make([]map[string]any, len(req.Messages))
	for i, msg := range req.Messages {
		m := map[string]any{
			"role":    msg.Role,
			"content": msg.Content,
		}
		if msg.Name != "" {
			m["name"] = msg.Name
		}
		messages[i] = m
	}
	llamaReq["messages"] = messages

	if req.Parameters != nil {
		maps.Copy(llamaReq, req.Parameters.AsMap())
	}

	return llamaReq, nil
}

// doRequest executes a non-streaming HTTP request.
func (b *Backend) doRequest(ctx context.Context, jsonData []byte) (*http.Response, error) {
	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		fmt.Sprintf("http://localhost:%d/v1/chat/completions", b.port),
		bytes.NewReader(jsonData),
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
		return nil, fmt.Errorf("llama.cpp error (status %d): %s", httpResp.StatusCode, body)
	}

	return httpResp, nil
}

// doStreamRequest initiates a streaming HTTP request.
func (b *Backend) doStreamRequest(ctx context.Context, jsonData []byte) (*http.Response, error) {
	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		fmt.Sprintf("http://localhost:%d/v1/chat/completions", b.port),
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	httpResp, err := b.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, fmt.Errorf("llama.cpp error (status %d): %s", httpResp.StatusCode, body)
	}

	return httpResp, nil
}

// streamResponse consumes the SSE output from llama.cpp and emits
// structured CompletionChunk messages.
//
// llama.cpp sends JSON lines prefixed with "data:". Regular lines contain
// incremental text. A final line includes a finish_reason. The literal
// "[DONE]" marks the end of the stream.
//
// Rook maps these events to protobuf types:
//   - ChunkData: incremental output
//   - ChunkComplete: end of stream with metadata
//   - ChunkError: error information
//
// This removes the need for string checks against "[DONE]" and provides
// a consistent event shape for callers.
func (b *Backend) streamResponse(ctx context.Context, httpResp *http.Response, model string, chunksCh chan<- *rookv1.CompletionChunk) {
	defer close(chunksCh)
	defer httpResp.Body.Close()

	reader := bufio.NewReader(httpResp.Body)
	start := time.Now()

	var extractedFinishReason string
	var extractedUsage *rookv1.Usage

	for {
		select {
		case <-ctx.Done():
			chunksCh <- &rookv1.CompletionChunk{
				Chunk: &rookv1.CompletionChunk_Error{
					Error: &rookv1.ChunkError{Message: ctx.Err().Error()},
				},
			}
			return
		default:
		}

		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err != io.EOF {
				chunksCh <- &rookv1.CompletionChunk{
					Chunk: &rookv1.CompletionChunk_Error{
						Error: &rookv1.ChunkError{Message: fmt.Sprintf("read error: %v", err)},
					},
				}
			}
			return
		}

		line = bytes.TrimSpace(line)
		if len(line) == 0 || !bytes.HasPrefix(line, []byte("data: ")) {
			continue
		}

		data := bytes.TrimPrefix(line, []byte("data: "))

		if bytes.Equal(data, []byte("[DONE]")) {
			chunksCh <- &rookv1.CompletionChunk{
				Chunk: &rookv1.CompletionChunk_Complete{
					Complete: &rookv1.ChunkComplete{
						FinishReason: extractedFinishReason,
						Usage:        extractedUsage,
						Metadata: &rookv1.Metadata{
							Backend:         backendName,
							Model:           model,
							DurationSeconds: time.Since(start).Seconds(),
						},
					},
				},
			}
			return
		}

		var rawChunk struct {
			rookv1.ChunkData
			Timings *struct {
				CacheN     int32 `json:"cache_n"`
				PromptN    int32 `json:"prompt_n"`
				PredictedN int32 `json:"predicted_n"`
			} `json:"timings"`
		}

		if err := json.Unmarshal(data, &rawChunk); err != nil {
			continue
		}

		// extract finish_reason from choices
		if len(rawChunk.Choices) > 0 && rawChunk.Choices[0].FinishReason != "" {
			extractedFinishReason = rawChunk.Choices[0].FinishReason
		}

		// extract usage from timings
		if rawChunk.Timings != nil {
			promptTokens := rawChunk.Timings.CacheN + rawChunk.Timings.PromptN

			extractedUsage = &rookv1.Usage{
				PromptTokens:     promptTokens,
				CompletionTokens: rawChunk.Timings.PredictedN,
				TotalTokens:      promptTokens + rawChunk.Timings.PredictedN,
			}
		}

		hasContent := len(rawChunk.Choices) > 0 &&
			rawChunk.Choices[0].Delta != nil &&
			(rawChunk.Choices[0].Delta.Content != "" || rawChunk.Choices[0].Delta.Role != "")

		if hasContent {
			chunksCh <- &rookv1.CompletionChunk{
				Chunk: &rookv1.CompletionChunk_Data{
					Data: &rawChunk.ChunkData,
				},
			}
		}

	}
}
