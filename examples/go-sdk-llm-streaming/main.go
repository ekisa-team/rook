package main

import (
	"context"
	"fmt"
	"io"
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
		{Role: openai.RoleSystem, Content: "You are a helpful assistant."},
		{Role: openai.RoleUser, Content: "Count from one to ten in Spanish."},
	}

	stream, err := client.Chat.Stream(ctx, messages,
		backend.WithBackend(backend.LlamaCpp),
		backend.WithModel("qwen2.5-1.5b-instruct-q4_k_m"),
		backend.WithParameter("temperature", 0.7),
		backend.WithParameter("repeat_penalty", 1.1),
	)
	if err != nil {
		log.Fatalf("failed to create chat stream: %v", err)
	}
	defer stream.Close()

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			log.Fatalf("error receiving chunk: %v", err)
		}

		fmt.Print(chunk.Choices[0].Delta.Content)
	}
}
