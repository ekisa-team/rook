// Package main shows a streaming chat request using Rook. Messages are
// returned in small chunks you can print as they arrive. Handy for chat
// UIs, anything interactive, or when you want the output to feel faster.
// Rook wraps each chunk with a concrete type, so you can handle data,
// completion, and errors without dealing with raw SSE events.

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
