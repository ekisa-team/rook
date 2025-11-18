package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/ju4n97/rund/internal/envvar"
)

// DefaultHTTPPort returns the default HTTP port.
// Precedence:
// 1. RUND_SERVER_HTTP_PORT environment variable.
// 2. 8080.
func DefaultHTTPPort() int {
	if p := os.Getenv(envvar.RundServerHTTPPort); p != "" {
		value, err := strconv.ParseInt(p, 10, 32)
		if err == nil {
			return int(value)
		}
	}

	return 8080
}

// DefaultGRPCPort returns the default gRPC port.
// Precedence:
// 1. RUND_SERVER_GRPC_PORT environment variable.
// 2. 50051.
func DefaultGRPCPort() int {
	if p := os.Getenv(envvar.RundServerGRPCPort); p != "" {
		value, err := strconv.ParseInt(p, 10, 32)
		if err == nil {
			return int(value)
		}
	}

	return 50051
}

// DefaultConfigPath returns the default path for RUND config directory.
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "rund", "config")
	}

	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "AppData", "Roaming", "rund")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "rund")
	default: // Linux, BSD, etc.
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			return filepath.Join(xdg, "rund")
		}
		return filepath.Join(home, ".config", "rund")
	}
}

// DefaultModelsPath returns the default path for RUND models directory.
func DefaultModelsPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "rund", "models")
	}

	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "AppData", "Local", "rund", "models")
	case "darwin":
		return filepath.Join(home, "Library", "Caches", "rund", "models")
	default: // Linux, BSD, etc.
		if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
			return filepath.Join(xdg, "rund", "models")
		}
		return filepath.Join(home, ".cache", "rund", "models")
	}
}
