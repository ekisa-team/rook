// Package main demonstrates non-streaming chat completion using Rook.
//
// This example shows how to:
//   - Connect to a Rook server
//   - Send a single completion request
//   - Receive the full response at once
//   - Access usage statistics and metadata
//
// Non-streaming is ideal for:
//   - Batch processing
//   - API integrations where you need the complete response
//   - Cases where latency is not critical

package main

import (
	"context"
	"fmt"
	"log"

	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
	rook "github.com/ju4n97/rook/rook-go"
	"github.com/ju4n97/rook/rook-go/backend"
)

func main() {
	client, err := rook.NewClient("localhost:50051")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	ctx := context.Background()

	messages := []*rookv1.Message{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "Tell me a short, random, useful fact."},
	}

	resp, err := client.Chat.Complete(ctx, messages,
		backend.WithModel("qwen2.5-1.5b-instruct-q4_k_m"),
		backend.WithParameter("temperature", 0.7),
		backend.WithParameter("max_tokens", 150),
	)
	if err != nil {
		log.Fatal(err)
	}

	// print the response
	fmt.Println(resp.Choices[0].Message.Content)
	fmt.Println()

	// print usage statistics
	fmt.Printf("Token Usage:\n")
	fmt.Printf("   Input:  %d tokens\n", resp.Usage.PromptTokens)
	fmt.Printf("   Output: %d tokens\n", resp.Usage.CompletionTokens)
	fmt.Printf("   Total:  %d tokens\n", resp.Usage.TotalTokens)
	fmt.Println()
	fmt.Printf("Total duration (request + inference): %.3f seconds\n", resp.Metadata.DurationSeconds)
	fmt.Printf("Backend:  %s\n", resp.Metadata.Backend)
	fmt.Printf("Model:    %s\n", resp.Metadata.Model)
}
