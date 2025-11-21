// Package main demonstrates streaming chat completion using Rook.
//
// This example shows how to:
//   - Connect to a Rook server
//   - Send a streaming completion request
//   - Process chunks as they arrive in real-time
//   - Handle different chunk types (data, complete, error)
//   - Display usage statistics after completion
//
// Streaming is ideal for:
//   - Interactive chat applications
//   - Real-time user interfaces
//   - Cases where you want to show progressive output
//   - Improving perceived latency
//
// Rook's streaming uses typed chunk wrappers instead of raw SSE events,
// making it easier to handle different event types in a type-safe way.

package main

import (
	"context"
	"fmt"
	"io"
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
		{Role: "user", Content: "Count from 1 to 10 in Spanish in list format."},
	}

	stream, err := client.Chat.Stream(ctx, messages,
		backend.WithModel("qwen2.5-1.5b-instruct-q4_k_m"),
		backend.WithParameter("temperature", 0.2),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}

		// handle different chunk types
		switch c := chunk.Chunk.(type) {
		case *rookv1.CompletionChunk_Data:
			// stream content as it arrives
			fmt.Print(c.Data.Choices[0].Delta.Content)

		case *rookv1.CompletionChunk_Complete:
			// show completion metadata
			fmt.Println()
			fmt.Println()
			fmt.Println("Stream completed")
			fmt.Println()
			fmt.Printf("Token Usage:\n")
			fmt.Printf("   Input:  %d tokens\n", c.Complete.Usage.PromptTokens)
			fmt.Printf("   Output: %d tokens\n", c.Complete.Usage.CompletionTokens)
			fmt.Printf("   Total:  %d tokens\n", c.Complete.Usage.TotalTokens)
			fmt.Println()
			fmt.Printf("Total duration (request + inference): %.3f seconds\n", c.Complete.Metadata.DurationSeconds)
			fmt.Printf("Backend:  %s\n", c.Complete.Metadata.Backend)
			fmt.Printf("Model:    %s\n", c.Complete.Metadata.Model)

		case *rookv1.CompletionChunk_Error:
			// handle errors gracefully
			fmt.Println()
			log.Printf("- Error: %s\n", c.Error.Message)
		}
	}
}
