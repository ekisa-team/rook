// Package main shows a small example of sending an audio file to a Rook
// server and printing the transcription. It loads the file, picks a
// model, runs the request, and prints either a simple version or a verbose
// version with timestamps. Works well for voice notes, recordings,
// meetings, or any feature that needs quick speech-to-text.

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	rook "github.com/ju4n97/rook/rook-go"
	"github.com/ju4n97/rook/rook-go/backend"
)

func main() {
	client, err := rook.NewClient("localhost:50051")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	ctx := context.Background()

	audioFile, err := os.Open(getAudioPath())
	if err != nil {
		log.Fatal(err)
	}
	defer audioFile.Close()

	fmt.Println("=== SIMPLE TRANSCRIPTION ===")
	if err := transcribeSimple(ctx, client, audioFile); err != nil {
		log.Fatal(err)
	}

	// re-open because the reader is consumed
	audioFile.Seek(0, 0)

	fmt.Println("\n=== VERBOSE TRANSCRIPTION ===")
	if err := transcribeVerbose(ctx, client, audioFile); err != nil {
		log.Fatal(err)
	}
}

// transcribeSimple sends a request to the server and prints the result.
func transcribeSimple(ctx context.Context, client *rook.Client, audio *os.File) error {
	resp, err := client.Audio.Transcribe(ctx, audio,
		backend.WithModel("whisper-tiny"),
		backend.WithParameter("language", "en"),
	)
	if err != nil {
		return err
	}

	fmt.Println(resp.Text)

	fmt.Printf("Total duration (request + inference): %.3f seconds\n", resp.Metadata.DurationSeconds)
	fmt.Printf("Language: %s\n", resp.Language)
	fmt.Printf("Backend:  %s\n", resp.Metadata.Backend)
	fmt.Printf("Model:    %s\n", resp.Metadata.Model)
	return nil
}

// transcribeVerbose sends a request to the server and prints the result with verbose output.
func transcribeVerbose(ctx context.Context, client *rook.Client, audio *os.File) error {
	resp, err := client.Audio.Transcribe(ctx, audio,
		backend.WithModel("whisper-tiny"),
		backend.WithParameter("language", "en"),
		backend.WithParameter("response_format", "verbose_json"),
	)
	if err != nil {
		return err
	}

	fmt.Println(resp.Text)

	fmt.Printf("Total duration (request + inference): %.3f seconds\n", resp.Metadata.DurationSeconds)
	fmt.Printf("Language: %s\n", resp.Language)
	fmt.Printf("Confidence: %.3f\n", resp.DetectedLanguageProbability)
	fmt.Printf("Backend:  %s\n", resp.Metadata.Backend)
	fmt.Printf("Model:    %s\n", resp.Metadata.Model)

	if len(resp.Segments) > 0 {
		fmt.Println("\nSegments:")
		for _, s := range resp.Segments {
			fmt.Printf(" - [%.2fs → %.2fs] %s\n", s.Start, s.End, s.Text)
		}
	}

	return nil
}

func getAudioPath() string {
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	return filepath.Join(dir, "audio.wav")
}
