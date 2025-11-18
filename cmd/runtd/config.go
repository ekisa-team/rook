package main

import (
	"flag"
	"path"

	"github.com/ju4n97/runtd/internal/config"
)

// CLIConfig holds the CLI configuration.
type CLIConfig struct {
	HTTPPort   int
	GRPCPort   int
	ConfigPath string
	SchemaPath string
	LlamaBin   string
	WhisperBin string
	PiperBin   string
}

// parseFlags parses command line flags and returns a CLIConfig.
func parseFlags() *CLIConfig {
	cfg := &CLIConfig{}

	flag.IntVar(&cfg.HTTPPort, "http-port", config.DefaultHTTPPort(), "HTTP port to listen on")
	flag.IntVar(&cfg.GRPCPort, "grpc-port", config.DefaultGRPCPort(), "gRPC port to listen on")
	flag.StringVar(&cfg.ConfigPath, "config", path.Join(config.DefaultConfigPath(), "config.yaml"), "Path to config file")
	flag.StringVar(&cfg.SchemaPath, "schema", path.Join(config.DefaultConfigPath(), "runtd.v1.schema.json"), "Path to schema file")
	flag.StringVar(&cfg.LlamaBin, "llama-bin", "./bin/llama-server-cuda", "Path to llama binary")
	flag.StringVar(&cfg.WhisperBin, "whisper-bin", "./bin/whisper-server-cuda", "Path to whisper binary")
	flag.StringVar(&cfg.PiperBin, "piper-bin", "./bin/piper-cpu/piper", "Path to piper binary")

	flag.Parse()

	return cfg
}
