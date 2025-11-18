package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	rund "github.com/ju4n97/rund/rund-go"
)

func main() {
	client, err := rund.NewClient("localhost:50051")
	if err != nil {
		panic(err)
	}
	defer client.Close()

	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)

	conversation := []rund.Message{
		rund.NewSystemMessage("You are a helpful voice assistant. Keep responses under 20 words and natural."),
	}

	audioInputPath := filepath.Join(dir, "user_input.wav")
	audioInput, err := os.ReadFile(audioInputPath)
	if err != nil {
		panic(err)
	}

	// 1. transcribe user's voice
	transcript, err := client.TranscribeAudio(context.Background(), audioInput,
		rund.WithProvider("whisper.cpp"),
		rund.WithModelID("whisper-cpp-tiny"),
		rund.WithParameter("language", "en"),
	)
	if err != nil {
		log.Fatal(err)
	}
	conversation = append(conversation, rund.NewUserMessage(transcript))
	fmt.Println("You:\n", transcript)

	// 2. generate AI response
	response, err := client.Generate(context.Background(), conversation,
		rund.WithProvider("llama.cpp"),
		rund.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
		rund.WithParameter("max_tokens", 150),
	)
	if err != nil {
		log.Fatal(err)
	}
	conversation = append(conversation, rund.NewAssistantMessage(response))
	fmt.Println("Assistant:\n", response)

	// 3. synthesize AI response
	audioOutput, err := client.SynthesizeSpeech(context.Background(), response,
		rund.WithProvider("piper"),
		rund.WithModelID("piper-en-us-lessac-high"),
	)
	if err != nil {
		log.Fatal(err)
	}

	audioOutputPath := filepath.Join(dir, "assistant_output.wav")
	if err := os.WriteFile(audioOutputPath, audioOutput, 0644); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nGenerated %d bytes of audio saved to %s\n", len(audioOutput), audioOutputPath)
}
