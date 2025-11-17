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
		runtd.NewSystemMessage("You are a helpful assistant."),
		runtd.NewUserMessage("Why do some insects glow at night?"),
	}

	response, err := client.Generate(context.Background(), messages,
		runtd.WithProvider("llama.cpp"),
		runtd.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
		runtd.WithParameter("temperature", 0.7),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(response)
}
