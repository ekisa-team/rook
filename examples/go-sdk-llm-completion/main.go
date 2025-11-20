package main

import (
	"context"
	"fmt"
	"log"

	rook "github.com/ju4n97/rook/rook-go"
	"github.com/ju4n97/rook/rook-go/backend"
	"github.com/ju4n97/rook/rook-schema/openai"
)

func main() {
	client, err := rook.NewClient("localhost:50051")
	if err != nil {
		panic(err)
	}
	defer client.Close()

	ctx := context.Background()

	messages := []openai.Message{
		{Role: openai.RoleSystem, Content: "You are a helpful assistant. Keep your answers very short."},
		{Role: openai.RoleUser, Content: "Why do some insects glow at night?"},
	}

	resp, err := client.Chat.Complete(ctx, messages,
		backend.WithBackend(backend.LlamaCpp),
		backend.WithModel("qwen2.5-1.5b-instruct-q4_k_m"),
		backend.WithParameter("temperature", 0.7),
		backend.WithParameter("repeat_penalty", 1.1),
	)
	if err != nil {
		log.Fatalf("Chat completion failed: %v", err)
	}

	fmt.Println(resp.Choices[0].Message.Content)
	fmt.Printf("Used %d tokens\n", resp.Usage.TotalTokens)
}
