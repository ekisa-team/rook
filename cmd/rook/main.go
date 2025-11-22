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

	"github.com/ju4n97/rook/internal/backend"
	"github.com/ju4n97/rook/internal/config"
	"github.com/ju4n97/rook/internal/logger"
	"github.com/ju4n97/rook/internal/model"
	"golang.org/x/sync/errgroup"
)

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

	httpServer := buildHTTPServer(cfg, backends, modelManager.Registry())
	grpcServer := buildGRPCServer(cfg, backends, modelManager.Registry())

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		slog.Info("Starting HTTP server", "port", cfg.HTTPPort)
		return runHTTPServer(ctx, httpServer)
	})

	g.Go(func() error {
		slog.Info("Starting gRPC server", "port", cfg.GRPCPort)
		return runGRPCServer(ctx, grpcServer, cfg.GRPCHost, cfg.GRPCPort)
	})

	return g.Wait()
}

func main() {
	cfg := &CLIConfig{}

	flag.StringVar(&cfg.HTTPHost, "http-host", config.DefaultHTTPHost(), "HTTP host to bind to")
	flag.StringVar(&cfg.GRPCHost, "grpc-host", config.DefaultGRPCHost(), "gRPC host to bind to")
	flag.IntVar(&cfg.HTTPPort, "http-port", config.DefaultHTTPPort(), "HTTP port to listen on")
	flag.IntVar(&cfg.GRPCPort, "grpc-port", config.DefaultGRPCPort(), "gRPC port to listen on")
	flag.StringVar(&cfg.ConfigPath, "config", path.Join(config.DefaultConfigPath(), "rook.yaml"), "Path to config file")
	flag.StringVar(&cfg.SchemaPath, "schema", path.Join(config.DefaultConfigPath(), "rook.v1.schema.json"), "Path to schema file")
	flag.StringVar(&cfg.BackendSources.LlamaServerBin, "llamacpp-server-bin", ".rook/backends/llama-cpu/llama-server", "Path to llama.cpp server binary")
	flag.StringVar(&cfg.BackendSources.WhisperServerBin, "whispercpp-server-bin", ".rook/backends/whisper-cpu/whisper-server", "Path to whisper.cpp server binary")
	flag.StringVar(&cfg.BackendSources.PiperServerBin, "piper-server-bin", ".rook/backends/piper-cpu/piper-server", "Path to piper server binary")
	flag.Parse()

	slog.SetDefault(
		logger.New(
			logger.WithLogToFile(true),
			logger.WithLogFile("logs/rook.log"),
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
