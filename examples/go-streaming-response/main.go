package main

import (
	"context"
	"fmt"
	"log"

	rund "github.com/ju4n97/rund/rund-go"
)

func main() {
	client, err := rund.NewClient("localhost:50051")
	if err != nil {
		panic(err)
	}
	defer client.Close()

	messages := []rund.Message{
		rund.NewSystemMessage("You are a creative storyteller."),
		rund.NewUserMessage("Tell me a short story about a robot learning to paint."),
	}

	stream := client.GenerateStream(context.Background(), messages,
		rund.WithProvider("llama.cpp"),
		rund.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
		rund.WithParameter("temperature", 0.7),
	)

	for chunk := range stream {
		if chunk.Error != nil {
			log.Fatal(chunk.Error)
		}

		fmt.Print(chunk.Content)
	}
}
