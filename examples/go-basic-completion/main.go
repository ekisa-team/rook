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
		rund.NewSystemMessage("You are a helpful assistant."),
		rund.NewUserMessage("Why do some insects glow at night?"),
	}

	response, err := client.Generate(context.Background(), messages,
		rund.WithProvider("llama.cpp"),
		rund.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
		rund.WithParameter("temperature", 0.7),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(response)
}
