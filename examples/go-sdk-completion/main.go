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
		{Role: "user", Content: "Tell me a random useful fact."},
	}

	resp, err := client.Chat.Complete(ctx, messages,
		backend.WithModel("qwen2.5-1.5b-instruct-q4_k_m"),
		backend.WithParameter("temperature", 0.7),
		backend.WithParameter("max_tokens", 150),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(resp.Choices[0].Message.Content)
	fmt.Printf(" - Used %d tokens\n", resp.Usage.TotalTokens)
	fmt.Printf(" - Request took %f seconds\n", resp.Metadata.DurationSeconds)
}
