package main

// CLIConfig holds the CLI configuration.
type CLIConfig struct {
	HTTPHost       string
	GRPCHost       string
	HTTPPort       int
	GRPCPort       int
	ConfigPath     string
	SchemaPath     string
	BackendSources CLIBackendSources
}

// CLIBackendSources holds the paths to the backend binaries.
type CLIBackendSources struct {
	LlamaServerBin   string
	WhisperServerBin string
	PiperServerBin   string
}
