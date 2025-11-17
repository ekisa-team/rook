package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/ju4n97/runtd/internal/envvar"
)

// DefaultHTTPPort returns the default HTTP port.
// Precedence:
// 1. RUNTD_SERVER_HTTP_PORT environment variable.
// 2. 8080.
func DefaultHTTPPort() int {
	if p := os.Getenv(envvar.RuntdServerHTTPPort); p != "" {
		value, err := strconv.ParseInt(p, 10, 32)
		if err == nil {
			return int(value)
		}
	}

	return 8080
}

// DefaultGRPCPort returns the default gRPC port.
// Precedence:
// 1. RUNTD_SERVER_GRPC_PORT environment variable.
// 2. 50051.
func DefaultGRPCPort() int {
	if p := os.Getenv(envvar.RuntdServerGRPCPort); p != "" {
		value, err := strconv.ParseInt(p, 10, 32)
		if err == nil {
			return int(value)
		}
	}

	return 50051
}

// DefaultConfigPath returns the default path for RUNTD config directory.
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "runtd", "config")
	}

	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "AppData", "Roaming", "runtd")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "runtd")
	default: // Linux, BSD, etc.
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			return filepath.Join(xdg, "runtd")
		}
		return filepath.Join(home, ".config", "runtd")
	}
}

// DefaultModelsPath returns the default path for RUNTD models directory.
func DefaultModelsPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "runtd", "models")
	}

	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "AppData", "Local", "runtd", "models")
	case "darwin":
		return filepath.Join(home, "Library", "Caches", "runtd", "models")
	default: // Linux, BSD, etc.
		if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
			return filepath.Join(xdg, "runtd", "models")
		}
		return filepath.Join(home, ".cache", "runtd", "models")
	}
}
