package rook

import (
	"context"
	"time"

	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
	"github.com/ju4n97/rook/rook-go/audio"
	"github.com/ju4n97/rook/rook-go/chat"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Client is a client for Rook inference services.
type Client struct {
	conn    *grpc.ClientConn
	timeout time.Duration

	Chat  *chat.Service
	Audio *audio.Service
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

// NewClient creates a new Rook client connected to the specified gRPC server.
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

	llmClient := rookv1.NewLLMServiceClient(conn)
	sttClient := rookv1.NewSTTServiceClient(conn)
	ttsClient := rookv1.NewTTSServiceClient(conn)

	return &Client{
		conn:    conn,
		timeout: cfg.timeout,
		Chat:    chat.NewService(llmClient),
		Audio:   audio.NewService(sttClient, ttsClient),
	}, nil
}

// Close closes the connection to Rook server.
func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// Ping checks if the Rook server is reachable.
func (c *Client) Ping(ctx context.Context) error {
	// TODO: Implement health check
	return nil
}
