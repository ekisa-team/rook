package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/ju4n97/rook/rook-schema/openai"
)

func main() {
	ctx := context.Background()

	messages := []openai.Message{
		{Role: openai.RoleSystem, Content: "You are a helpful assistant. Keep your answers very short."},
		{Role: openai.RoleUser, Content: "Why do some insects glow at night?"},
	}

	completionReq := map[string]any{
		"model_id": "qwen2.5-1.5b-instruct-q4_k_m",
		"parameters": map[string]any{
			"messages":       messages,
			"temperature":    0.7,
			"repeat_penalty": 1.1,
		},
		"prompt": " ",
	}

	jsonData, err := json.Marshal(completionReq)
	if err != nil {
		log.Fatalf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx,
		http.MethodPost,
		"http://localhost:8080/v1/llm",
		bytes.NewReader(jsonData),
	)
	if err != nil {
		log.Fatalf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("failed to execute request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("request failed with status %d and detail: %s", resp.StatusCode, body)
	}

	var completionResp openai.CompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&completionResp); err != nil {
		log.Fatalf("failed to decode response: %v", err)
	}

	log.Println("Response:", completionResp.Choices[0].Message.Content)
	log.Printf("Used %d tokens\n", completionResp.Usage.TotalTokens)
}
