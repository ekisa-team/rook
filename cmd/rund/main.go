package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path"
	"syscall"

	"github.com/ju4n97/rund/internal/backend"
	"github.com/ju4n97/rund/internal/config"
	"github.com/ju4n97/rund/internal/logger"
	"github.com/ju4n97/rund/internal/model"
	"golang.org/x/sync/errgroup"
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

// run starts the application with the given configuration.
func run(ctx context.Context, cfg *CLIConfig) error {
	modelManager := model.NewManager()

	watcher, err := config.NewWatcher(cfg.ConfigPath, cfg.SchemaPath, func(appCfg *config.Config, err error) {
		if err != nil {
			slog.Error("Failed to reload config", "error", err)
			return
		}

		if err := modelManager.LoadModelsFromConfig(ctx, appCfg); err != nil {
			slog.Error("Failed to load models from config", "error", err)
			return
		}
	})
	if err != nil {
		return fmt.Errorf("failed to create config watcher: %w", err)
	}

	appCfg := watcher.Snapshot()
	if err := modelManager.LoadModelsFromConfig(ctx, appCfg); err != nil {
		return fmt.Errorf("failed to load models from config: %w", err)
	}

	slog.Info("Config loaded successfully", "config", cfg.ConfigPath, "schema", cfg.SchemaPath)

	backends := backend.NewRegistry()
	defer func() {
		if err := backends.Close(); err != nil {
			slog.Error("Failed to close backends", "error", err)
		}
	}()

	serverManager := backend.NewServerManager()
	defer serverManager.StopAll()

	if err := registerBackends(cfg, backends, serverManager); err != nil {
		return fmt.Errorf("failed to register backends: %w", err)
	}

	httpServer := buildHTTPServer(cfg.HTTPPort, backends, modelManager.Registry())
	grpcServer := buildGRPCServer(backends, modelManager.Registry())

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		slog.Info("Starting HTTP server", "port", cfg.HTTPPort)
		return runHTTPServer(ctx, httpServer)
	})

	g.Go(func() error {
		slog.Info("Starting gRPC server", "port", cfg.GRPCPort)
		return runGRPCServer(ctx, grpcServer, cfg.GRPCPort)
	})

	return g.Wait()
}

func main() {
	cfg := &CLIConfig{}

	flag.IntVar(&cfg.HTTPPort, "http-port", config.DefaultHTTPPort(), "HTTP port to listen on")
	flag.IntVar(&cfg.GRPCPort, "grpc-port", config.DefaultGRPCPort(), "gRPC port to listen on")
	flag.StringVar(&cfg.ConfigPath, "config", path.Join(config.DefaultConfigPath(), "rund.yaml"), "Path to config file")
	flag.StringVar(&cfg.SchemaPath, "schema", path.Join(config.DefaultConfigPath(), "rund.v1.schema.json"), "Path to schema file")
	flag.StringVar(&cfg.LlamaBin, "llama-bin", "./bin/llama-cpu/llama-server", "Path to llama binary")
	flag.StringVar(&cfg.WhisperBin, "whisper-bin", "./bin/whisper-cpu/whisper-server", "Path to whisper binary")
	flag.StringVar(&cfg.PiperBin, "piper-bin", "./bin/piper-cpu/piper", "Path to piper binary")
	flag.Parse()

	slog.SetDefault(
		logger.New(
			logger.WithLogToFile(true),
			logger.WithLogFile("logs/rund.log"),
		),
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, cfg); err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}

	slog.Info("Shutting down gracefully")
}
