package rook

import (
	"context"
	"time"

	"github.com/ju4n97/rook/rook-go/chat"
	inferencev1 "github.com/ju4n97/rook/rook-schema/pb/inference/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Client is a client for rook inference services.
type Client struct {
	conn            *grpc.ClientConn
	cfg             *clientConfig
	timeout         time.Duration
	inferenceClient inferencev1.InferenceServiceClient

	Chat *chat.Service
	// Audio  *audio.Service
	// Models *models.Service
}

// clientConfig holds configuration for the Client.
type clientConfig struct {
	timeout  time.Duration
	dialOpts []grpc.DialOption
}

// ClientOption configures a Client.
type ClientOption func(*clientConfig)

// WithTimeout sets the default timeout for all operations.
// Individual operations can override this by using context.WithTimeout.
//
// Default: 30 seconds
func WithTimeout(d time.Duration) ClientOption {
	return func(c *clientConfig) {
		c.timeout = d
	}
}

// WithDialOptions adds custom gRPC dial options.
// Useful for configuring TLS, keepalive, interceptors, etc.
func WithDialOptions(opts ...grpc.DialOption) ClientOption {
	return func(c *clientConfig) {
		c.dialOpts = append(c.dialOpts, opts...)
	}
}

// NewClient creates a new rook client connected to the specified gRPC server address.
// The server address should be in the form "host:port" (e.g., "localhost:50051").
//
// Example:
//
//	client, err := rook.NewClient("localhost:50051",
//	    rook.WithTimeout(60*time.Second),
//	)
//	if err != nil {
//	    return err
//	}
//	defer client.Close()
func NewClient(addr string, opts ...ClientOption) (*Client, error) {
	cfg := &clientConfig{
		timeout: 30 * time.Second,
		dialOpts: []grpc.DialOption{
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		},
	}

	for _, opt := range opts {
		opt(cfg)
	}

	conn, err := grpc.NewClient(addr, cfg.dialOpts...)
	if err != nil {
		return nil, err
	}

	inferenceClient := inferencev1.NewInferenceServiceClient(conn)

	client := &Client{
		conn:            conn,
		cfg:             cfg,
		inferenceClient: inferenceClient,
	}

	client.Chat = chat.NewService(inferenceClient)
	// client.Audio = audio.NewAudioService(inferenceClient)
	// client.Models = models.NewModelsService(inferenceClient)

	return client, nil
}

// Close closes the connection to rook inference services.
func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// Ping checks if the rook server is reachable.
// Returns nil if the server responds, error otherwise.
func (c *Client) Ping(ctx context.Context) error {
	// TODO: Implement healthcheck RPC
	return nil
}
