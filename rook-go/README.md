[![go.dev reference](https://img.shields.io/badge/go.dev-reference-007d9c?style=plastic)](https://pkg.go.dev/github.com/ju4n97/rook/rook-go)

# `rook-go`

Go client for [rook](https://github.com/ju4n97/rook).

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
)

func main() {
 client, err := rook.NewClient("localhost:50051")
 if err != nil {
  panic(err)
 }
 defer client.Close()

 messages := []rook.Message{
  rook.NewSystemMessage("You are a helpful assistant."),
  rook.NewUserMessage("Why do some insects glow at night?"),
 }

 response, err := client.Generate(context.Background(), messages,
  rook.WithProvider("llama.cpp"),
  rook.WithModelID("llama-cpp-qwen2.5-1.5b-instruct-q4_k_m"),
  rook.WithParameter("temperature", 0.7),
 )
 if err != nil {
  log.Fatal(err)
 }

 fmt.Println(response)
}
```

## License

[MIT](../LICENSE)
