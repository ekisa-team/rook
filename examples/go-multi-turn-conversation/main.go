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

	conversation := []runtd.Message{
		runtd.NewSystemMessage("You are a helpful coding assistant."),
	}

	// first question
	question1 := runtd.NewUserMessage("How do I read a file in Go?")
	conversation = append(conversation, question1)
	fmt.Println("\nYou:\n", question1.Content)

	// first response
	response1, err := client.Generate(context.Background(), conversation,
		runtd.WithProvider("llama.cpp"),
		runtd.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\nAssistant:\n", response1)

	// second question
	question2 := runtd.NewUserMessage("What about handling errors?")
	conversation = append(conversation, question2)
	fmt.Println("\nYou:\n", question2.Content)

	// second response
	response2, err := client.Generate(context.Background(), conversation,
		runtd.WithProvider("llama.cpp"),
		runtd.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\nAssistant:\n", response2)
}
