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
		{Role: "user", Content: "Tell me a random useful fact."},
	}

	stream, err := client.Chat.Stream(ctx, messages,
		backend.WithModel("qwen2.5-1.5b-instruct-q4_k_m"),
		backend.WithParameter("temperature", 0.7),
		backend.WithParameter("max_tokens", 150),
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
			fmt.Print(c.Data.Content)
		case *rookv1.CompletionChunk_Complete:
			fmt.Println("\n--- Complete ---")
			fmt.Printf("Finish reason: %s\n", c.Complete.FinishReason)
		case *rookv1.CompletionChunk_Error:
			log.Printf("Error: %s\n", c.Error.Message)
		}
	}
}
