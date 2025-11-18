package envvar

const (
	// RundEnv is the environment variable used to determine the environment.
	RundEnv = "RUND_ENV"

	// RundServerHTTPPort is the environment variable used to determine the HTTP port.
	RundServerHTTPPort = "RUND_SERVER_HTTP_PORT"

	// RundServerGRPCPort is the environment variable used to determine the gRPC port.
	RundServerGRPCPort = "RUND_SERVER_GRPC_PORT"

	// RundModelsPath is the environment variable used to determine the path to the models.
	RundModelsPath = "RUND_MODELS_PATH"

	// RundConfigPath is the environment variable used to determine the path to the config.
	RundConfigPath = "RUND_CONFIG_PATH"
)
