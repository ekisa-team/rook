package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	runtd "github.com/ju4n97/runtd/sdk-go"
)

func main() {
	client, err := runtd.NewClient("localhost:50051")
	if err != nil {
		panic(err)
	}
	defer client.Close()

	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	audioPath := filepath.Join(dir, "audio.mp3")
	audioData, err := os.ReadFile(audioPath)
	if err != nil {
		panic(err)
	}

	transcript, err := client.TranscribeAudio(context.Background(), audioData,
		runtd.WithProvider("whisper.cpp"),
		runtd.WithModelID("whisper-cpp-tiny"),
		runtd.WithParameter("language", "en"),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(transcript)
}
