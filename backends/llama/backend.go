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
)

const (
	BackendName = "llama.cpp"
)

// BackendConfig is the configuration for the llama.cpp backend.
type BackendConfig struct {
	BinPath string
	Port    int
	Timeout time.Duration
}

// Backend implements backend.Backend for llama.cpp.
type Backend struct {
	serverManager *backend.ServerManager
	client        *http.Client
	binPath       string
	port          int
}

// NewBackend creates a new Backend instance.
func NewBackend(cfg *BackendConfig, serverManager *backend.ServerManager) (backend.StreamingBackend, error) {
	return &Backend{
		binPath:       cfg.BinPath,
		serverManager: serverManager,
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
		port: cfg.Port,
	}, nil
}

// Close implements backend.Backend.
func (b *Backend) Close() error {
	return b.serverManager.StopServer(BackendName, b.port)
}

// Provider implements backend.Backend.
func (b *Backend) Provider() string {
	return BackendName
}

// Infer implements backend.Backend.
func (b *Backend) Infer(ctx context.Context, req *backend.Request) (*backend.Response, error) {
	if err := b.ensureServerRunning(req.ModelPath); err != nil {
		return nil, err
	}

	prompt, err := io.ReadAll(req.Input)
	if err != nil {
		return nil, fmt.Errorf("failed to read input: %w", err)
	}

	completionReq := b.buildCompletionRequest(req, string(prompt), false)

	jsonData, err := json.Marshal(completionReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx,
		http.MethodPost,
		fmt.Sprintf("http://localhost:%d/v1/chat/completions", b.port),
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	start := time.Now()
	httpResp, err := b.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer httpResp.Body.Close()

	elapsed := time.Since(start).Seconds()

	if httpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("request failed with status %d: %s", httpResp.StatusCode, body)
	}

	var completionResp map[string]any
	if err := json.NewDecoder(httpResp.Body).Decode(&completionResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	content := extractContent(completionResp)

	return &backend.Response{
		Output: bytes.NewReader([]byte(content)),
		Metadata: &backend.ResponseMetadata{
			Provider:        b.Provider(),
			Model:           req.ModelPath,
			Timestamp:       time.Now(),
			DurationSeconds: elapsed,
			OutputSizeBytes: int64(len(content)),
			BackendSpecific: completionResp,
		},
	}, nil
}

// InferStream implements backend.StreamingBackend.
func (b *Backend) InferStream(ctx context.Context, req *backend.Request) (<-chan backend.StreamChunk, error) {
	if err := b.ensureServerRunning(req.ModelPath); err != nil {
		return nil, err
	}

	prompt, err := io.ReadAll(req.Input)
	if err != nil {
		return nil, fmt.Errorf("failed to read input: %w", err)
	}

	completionReq := b.buildCompletionRequest(req, string(prompt), true)

	jsonData, err := json.Marshal(completionReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx,
		http.MethodPost,
		fmt.Sprintf("http://localhost:%d/v1/chat/completions", b.port),
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	httpResp, err := b.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, fmt.Errorf("request failed with status %d: %s", httpResp.StatusCode, body)
	}

	chunksChan := make(chan backend.StreamChunk)
	go b.streamResponse(ctx, httpResp, chunksChan)

	return chunksChan, nil
}

// ensureServerRunning starts the llama.cpp server if not already running.
func (b *Backend) ensureServerRunning(modelPath string) error {
	args := []string{
		"--model", modelPath,
		"--host", "127.0.0.1",
		"--port", strconv.Itoa(b.port),
	}

	return b.serverManager.StartServer(backend.ServerConfig{
		Name:       BackendName,
		BinPath:    b.binPath,
		Args:       args,
		Port:       b.port,
		HealthPath: "/health",
	})
}

// buildCompletionRequest builds a request map that can include any parameters.
func (b *Backend) buildCompletionRequest(req *backend.Request, prompt string, stream bool) map[string]any {
	completionReq := map[string]any{}
	if req.Parameters != nil {
		maps.Copy(completionReq, req.Parameters)
	}

	raw, ok := completionReq["messages"]
	if ok {
		switch v := raw.(type) {

		case string:
			var parsed []map[string]any
			if err := json.Unmarshal([]byte(v), &parsed); err == nil {
				completionReq["messages"] = parsed
			} else {
				completionReq["messages"] = []map[string]any{
					{"role": "user", "content": prompt},
				}
			}

		case []map[string]any:
			completionReq["messages"] = v

		case []any:
			out := make([]map[string]any, 0, len(v))
			for _, item := range v {
				if m, ok := item.(map[string]any); ok {
					out = append(out, m)
				}
			}
			if len(out) > 0 {
				completionReq["messages"] = out
			} else {
				completionReq["messages"] = []map[string]any{
					{"role": "user", "content": prompt},
				}
			}

		default:
			completionReq["messages"] = []map[string]any{
				{"role": "user", "content": prompt},
			}
		}

	} else {
		completionReq["messages"] = []map[string]any{
			{"role": "user", "content": prompt},
		}
	}

	completionReq["stream"] = stream
	return completionReq
}

// streamResponse handles the SSE stream from llama.cpp.
func (b *Backend) streamResponse(ctx context.Context, resp *http.Response, chunks chan<- backend.StreamChunk) {
	defer close(chunks)
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)

	for {
		select {
		case <-ctx.Done():
			chunks <- backend.StreamChunk{Error: ctx.Err(), Done: true}
			return
		default:
		}

		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err != io.EOF {
				chunks <- backend.StreamChunk{Error: err, Done: true}
			} else {
				chunks <- backend.StreamChunk{Done: true}
			}
			return
		}

		line = bytes.TrimSpace(line)
		if len(line) == 0 || !bytes.HasPrefix(line, []byte("data: ")) {
			continue
		}

		data := bytes.TrimPrefix(line, []byte("data: "))
		if bytes.Equal(data, []byte("[DONE]")) {
			chunks <- backend.StreamChunk{Done: true}
			return
		}

		var chunkData map[string]any
		if err := json.Unmarshal(data, &chunkData); err != nil {
			continue
		}

		content := extractStreamContent(chunkData)
		if content != "" {
			chunks <- backend.StreamChunk{
				Data: []byte(content),
				Done: false,
			}
		}

		if isStreamComplete(chunkData) {
			chunks <- backend.StreamChunk{Done: true}
			return
		}
	}
}

// extractStreamContent extracts the content from a completion response.
func extractContent(resp map[string]any) string {
	choices, ok := resp["choices"].([]any)
	if !ok || len(choices) == 0 {
		return ""
	}

	choice, ok := choices[0].(map[string]any)
	if !ok {
		return ""
	}

	message, ok := choice["message"].(map[string]any)
	if !ok {
		return ""
	}

	content, _ := message["content"].(string)
	return content
}

// extractStreamContent extracts the content from a streaming chunk.
func extractStreamContent(chunk map[string]any) string {
	choices, ok := chunk["choices"].([]any)
	if !ok || len(choices) == 0 {
		return ""
	}

	choice, ok := choices[0].(map[string]any)
	if !ok {
		return ""
	}

	delta, ok := choice["delta"].(map[string]any)
	if !ok {
		return ""
	}

	content, _ := delta["content"].(string)
	return content
}

// isStreamComplete checks if the streaming chunk indicates completion.
func isStreamComplete(chunk map[string]any) bool {
	choices, ok := chunk["choices"].([]any)
	if !ok || len(choices) == 0 {
		return false
	}

	choice, ok := choices[0].(map[string]any)
	if !ok {
		return false
	}

	finishReason, exists := choice["finish_reason"]
	return exists && finishReason != nil
}
