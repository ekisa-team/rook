# `rook-go`

[![go.dev reference](https://img.shields.io/badge/go.dev-reference-007d9c)](https://pkg.go.dev/github.com/ju4n97/rook/rook-go)

Go client SDK for interacting with [rook](https://github.com/ju4n97/rook) server.

## Installation

```bash
go get github.com/ju4n97/rook/rook-go
```

## Basic usage

```go
package main

import (
 "context"
 "fmt"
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
  {Role: openai.RoleUser, Content: "Tell me a random useful fact."},
 }

 resp, err := client.Chat.Complete(ctx, messages,
  backend.WithBackend(backend.LlamaCpp),
  backend.WithModel("qwen2.5-1.5b-instruct-q4_k_m"),
  backend.WithParameter("temperature", 0.7),
  backend.WithParameter("repeat_penalty", 1.1),
 )
 if err != nil {
  log.Fatalf("Chat completion failed: %v", err)
 }

 fmt.Println(resp.Choices[0].Message.Content)
 fmt.Printf("Used %d tokens\n", resp.Usage.TotalTokens)
}
```

## More examples

Working demos can be found in the [examples](../examples) directory.

## License

[MIT](../LICENSE)
