package envvar

const (
	// RookEnv is the environment variable used to determine the environment.
	RookEnv = "ROOK_ENV"

	// RookServerHTTPPort is the environment variable used to determine the HTTP port.
	RookServerHTTPPort = "ROOK_SERVER_HTTP_PORT"

	// RookServerGRPCPort is the environment variable used to determine the gRPC port.
	RookServerGRPCPort = "ROOK_SERVER_GRPC_PORT"

	// RookModelsPath is the environment variable used to determine the path to the models.
	RookModelsPath = "ROOK_MODELS_PATH"

	// RookConfigPath is the environment variable used to determine the path to the config.
	RookConfigPath = "ROOK_CONFIG_PATH"
)
