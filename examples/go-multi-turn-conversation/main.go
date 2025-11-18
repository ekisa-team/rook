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

	conversation := []rund.Message{
		rund.NewSystemMessage("You are a helpful coding assistant."),
	}

	// first question
	question1 := rund.NewUserMessage("How do I read a file in Go?")
	conversation = append(conversation, question1)
	fmt.Println("\nYou:\n", question1.Content)

	// first response
	response1, err := client.Generate(context.Background(), conversation,
		rund.WithProvider("llama.cpp"),
		rund.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\nAssistant:\n", response1)

	// second question
	question2 := rund.NewUserMessage("What about handling errors?")
	conversation = append(conversation, question2)
	fmt.Println("\nYou:\n", question2.Content)

	// second response
	response2, err := client.Generate(context.Background(), conversation,
		rund.WithProvider("llama.cpp"),
		rund.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\nAssistant:\n", response2)
}
