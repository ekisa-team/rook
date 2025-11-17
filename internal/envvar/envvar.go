package envvar

const (
	// RuntdEnv is the environment variable used to determine the environment.
	RuntdEnv = "RUNTD_ENV"

	// RuntdServerHTTPPort is the environment variable used to determine the HTTP port.
	RuntdServerHTTPPort = "RUNTD_SERVER_HTTP_PORT"

	// RuntdServerGRPCPort is the environment variable used to determine the gRPC port.
	RuntdServerGRPCPort = "RUNTD_SERVER_GRPC_PORT"

	// RuntdModelsPath is the environment variable used to determine the path to the models.
	RuntdModelsPath = "RUNTD_MODELS_PATH"

	// RuntdConfigPath is the environment variable used to determine the path to the config.
	RuntdConfigPath = "RUNTD_CONFIG_PATH"
)
