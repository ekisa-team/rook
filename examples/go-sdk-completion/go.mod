module github.com/rook/examples/go-sdk-completion

go 1.25.4

require (
	github.com/ju4n97/rook/rook-api v0.0.0-00010101000000-000000000000
	github.com/ju4n97/rook/rook-go v0.0.0-20251118062351-776d8a074e9c
)

require (
	golang.org/x/net v0.48.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
	golang.org/x/text v0.32.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20251202230838-ff82c1b0f217 // indirect
	google.golang.org/grpc v1.79.3 // indirect
	google.golang.org/protobuf v1.36.10 // indirect
)

replace github.com/ju4n97/rook/rook-api => ../../rook-api

replace github.com/ju4n97/rook/rook-go => ../../rook-go
