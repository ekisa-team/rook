package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/ju4n97/rook/internal/envvar"
)

// DefaultHTTPHost returns the default HTTP host.
// Precedence:
// 1. ROOK_SERVER_HTTP_HOST environment variable.
// 2. 127.0.0.1
func DefaultHTTPHost() string {
	if h := os.Getenv(envvar.RookServerHTTPHost); h != "" {
		return h
	}

	return "127.0.0.1"
}

// DefaultGRPCHost returns the default gRPC host.
// Precedence:
// 1. ROOK_SERVER_GRPC_HOST environment variable.
// 2. 127.0.0.1
func DefaultGRPCHost() string {
	if h := os.Getenv(envvar.RookServerGRPCHost); h != "" {
		return h
	}

	return "127.0.0.1"
}

// DefaultHTTPPort returns the default HTTP port.
// Precedence:
// 1. ROOK_SERVER_HTTP_PORT environment variable.
// 2. 8080
func DefaultHTTPPort() int {
	if p := os.Getenv(envvar.RookServerHTTPPort); p != "" {
		value, err := strconv.ParseInt(p, 10, 32)
		if err == nil {
			return int(value)
		}
	}

	return 8080
}

// DefaultGRPCPort returns the default gRPC port.
// Precedence:
// 1. ROOK_SERVER_GRPC_PORT environment variable.
// 2. 50051
func DefaultGRPCPort() int {
	if p := os.Getenv(envvar.RookServerGRPCPort); p != "" {
		value, err := strconv.ParseInt(p, 10, 32)
		if err == nil {
			return int(value)
		}
	}

	return 50051
}

// DefaultConfigPath returns the default path for rook config directory.
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "rook", "config")
	}

	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "AppData", "Roaming", "rook")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "rook")
	default: // Linux, BSD, etc.
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			return filepath.Join(xdg, "rook")
		}
		return filepath.Join(home, ".config", "rook")
	}
}

// DefaultModelsPath returns the default path for rook models directory.
func DefaultModelsPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "rook", "models")
	}

	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "AppData", "Local", "rook", "models")
	case "darwin":
		return filepath.Join(home, "Library", "Caches", "rook", "models")
	default: // Linux, BSD, etc.
		if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
			return filepath.Join(xdg, "rook", "models")
		}
		return filepath.Join(home, ".cache", "rook", "models")
	}
}
