package main

import (
	"context"
	"fmt"
	"log"

	runtd "github.com/ju4n97/runtd/sdk-go"
)

func main() {
	client, err := runtd.NewClient("localhost:50051")
	if err != nil {
		panic(err)
	}
	defer client.Close()

	messages := []runtd.Message{
		runtd.NewSystemMessage("You are a creative storyteller."),
		runtd.NewUserMessage("Tell me a short story about a robot learning to paint."),
	}

	stream := client.GenerateStream(context.Background(), messages,
		runtd.WithProvider("llama.cpp"),
		runtd.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
		runtd.WithParameter("temperature", 0.7),
	)

	for chunk := range stream {
		if chunk.Error != nil {
			log.Fatal(chunk.Error)
		}

		fmt.Print(chunk.Content)
	}
}
