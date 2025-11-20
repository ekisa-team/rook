package envvar

const (
	// RookServerHTTPHost is the environment variable used to determine the HTTP host.
	RookServerHTTPHost = "ROOK_SERVER_HTTP_HOST"

	// RookServerGRPCHost is the environment variable used to determine the gRPC host.
	RookServerGRPCHost = "ROOK_SERVER_GRPC_HOST"

	// RookServerHTTPPort is the environment variable used to determine the HTTP port.
	RookServerHTTPPort = "ROOK_SERVER_HTTP_PORT"

	// RookServerGRPCPort is the environment variable used to determine the gRPC port.
	RookServerGRPCPort = "ROOK_SERVER_GRPC_PORT"

	// RookModelsPath is the environment variable used to determine the path to the models.
	RookModelsPath = "ROOK_MODELS_PATH"

	// RookConfigPath is the environment variable used to determine the path to the config.
	RookConfigPath = "ROOK_CONFIG_PATH"
)
