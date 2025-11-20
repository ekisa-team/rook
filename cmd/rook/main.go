package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httplog/v3"
	rookgrpc "github.com/ju4n97/rook/api/grpc"
	rookhttp "github.com/ju4n97/rook/api/http"
	"github.com/ju4n97/rook/backends/llama"
	"github.com/ju4n97/rook/backends/piper"
	"github.com/ju4n97/rook/backends/whisper"
	"github.com/ju4n97/rook/internal/backend"
	"github.com/ju4n97/rook/internal/config"
	"github.com/ju4n97/rook/internal/logger"
	"github.com/ju4n97/rook/internal/model"
	"github.com/ju4n97/rook/rook-go"
	inferencev1 "github.com/ju4n97/rook/rook-schema/pb/inference/v1"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// CLIConfig holds the CLI configuration.
type CLIConfig struct {
	HTTPHost   string
	GRPCHost   string
	HTTPPort   int
	GRPCPort   int
	ConfigPath string
	SchemaPath string
	LlamaBin   string
	WhisperBin string
	PiperBin   string
}

// buildHTTPServer creates and configures the HTTP server.
func buildHTTPServer(cfg *CLIConfig, models *model.Registry) *http.Server {
	router := buildHTTPRouter()

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("rook HTTP service is running."))
	})

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	router.Route("/v1", func(r chi.Router) {
		humaCfg := huma.DefaultConfig("rook", "1.0.0")
		humaCfg.Servers = []*huma.Server{{URL: "/v1"}}
		api := humachi.New(r, humaCfg)

		grpcAddr := net.JoinHostPort(cfg.GRPCHost, fmt.Sprint(cfg.GRPCPort))
		rookClient, err := rook.NewClient(grpcAddr)
		if err != nil {
			slog.Error("Failed to create rook client for HTTP handlers", "error", err)
			os.Exit(1)
		}

		rookhttp.NewLLMHandler(api, rookClient)
		// rookhttp.NewSTTHandler(api, stt)
		// rookhttp.NewTTSHandler(api, tts)
	})

	return &http.Server{
		Addr:    net.JoinHostPort(cfg.HTTPHost, fmt.Sprint(cfg.HTTPPort)),
		Handler: router,
	}
}

// buildHTTPRouter creates and configures the HTTP router with middleware.
func buildHTTPRouter() *chi.Mux {
	router := chi.NewMux()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"*"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	router.Use(
		middleware.RequestID,
		middleware.RealIP,
		httplog.RequestLogger(slog.Default(), &httplog.Options{
			Level:         slog.LevelInfo,
			Schema:        httplog.SchemaECS,
			RecoverPanics: true,
			LogExtraAttrs: func(req *http.Request, reqBody string, respStatus int) []slog.Attr {
				reqID := middleware.GetReqID(req.Context())
				realIP := req.RemoteAddr

				return []slog.Attr{
					slog.String("request_id", reqID),
					slog.String("real_ip", realIP),
				}
			},
		}),
		middleware.Recoverer,
		middleware.Compress(5),
		middleware.Timeout(60*time.Second),
	)

	return router
}

// runHTTPServer starts the HTTP server and handles graceful shutdown.
func runHTTPServer(ctx context.Context, server *http.Server) error {
	go func() {
		<-ctx.Done()
		slog.Info("Shutting down HTTP server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("Error shutting down HTTP server", "error", err)
		}
	}()

	slog.Info("Server starting",
		"protocol", "HTTP",
		"address", fmt.Sprintf("http://%s", server.Addr),
		"docs_v1", fmt.Sprintf("http://%s/v1/docs", server.Addr),
	)

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		if ctx.Err() == nil {
			return fmt.Errorf("HTTP server error: %w", err)
		}
	}

	return nil
}

// buildGRPCServer creates and configures the gRPC server.
func buildGRPCServer(backends *backend.Registry, models *model.Registry) *grpc.Server {
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			unaryLoggingInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			streamLoggingInterceptor(),
		),
	)

	inferenceServer := rookgrpc.NewInferenceServer(backends, models)
	inferencev1.RegisterInferenceServiceServer(server, inferenceServer)
	reflection.Register(server)

	return server
}

// runGRPCServer starts the gRPC server and handles graceful shutdown.
func runGRPCServer(ctx context.Context, server *grpc.Server, host string, port int) error {
	addr := net.JoinHostPort(host, fmt.Sprint(port))

	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	go func() {
		<-ctx.Done()
		slog.Info("Gracefully shutting down gRPC server...")
		server.GracefulStop()
	}()

	slog.Info("Server starting",
		"protocol", "gRPC",
		"address", fmt.Sprintf("http://%s:%d", host, port),
	)

	if err := server.Serve(listener); err != nil {
		if ctx.Err() == nil {
			return fmt.Errorf("gRPC server error: %w", err)
		}
	}

	return nil
}

// unaryLoggingInterceptor logs unary RPC calls.
func unaryLoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)

		if err != nil {
			slog.ErrorContext(ctx, "gRPC unary call failed",
				"method", info.FullMethod,
				"duration", duration,
				"error", err,
			)
		} else {
			slog.InfoContext(ctx, "gRPC unary call",
				"method", info.FullMethod,
				"duration", duration,
			)
		}

		return resp, err
	}
}

// streamLoggingInterceptor logs streaming RPC calls.
func streamLoggingInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()
		err := handler(srv, ss)
		duration := time.Since(start)

		if err != nil {
			slog.ErrorContext(ss.Context(), "gRPC stream call failed",
				"method", info.FullMethod,
				"duration", duration,
				"is_client_stream", info.IsClientStream,
				"is_server_stream", info.IsServerStream,
				"error", err,
			)
		} else {
			slog.InfoContext(ss.Context(), "gRPC stream call",
				"method", info.FullMethod,
				"duration", duration,
				"is_client_stream", info.IsClientStream,
				"is_server_stream", info.IsServerStream,
			)
		}

		return err
	}
}

// registerBackends registers all backends with the backend registry.
func registerBackends(cfg *CLIConfig, backends *backend.Registry, serverManager *backend.ServerManager) error {
	backendLlama, err := llama.NewBackend(&llama.BackendConfig{
		BinPath: cfg.LlamaBin,
		Port:    8100,            // TODO: make configurable
		Timeout: 2 * time.Minute, // TODO: make configurable
	}, serverManager)
	if err != nil {
		return fmt.Errorf("failed to create Llama backend: %w", err)
	}
	if err := backends.Register(backendLlama); err != nil {
		return fmt.Errorf("failed to register Llama backend: %w", err)
	}

	backendWhisper, err := whisper.NewBackend(cfg.ConfigPath, serverManager)
	if err != nil {
		return fmt.Errorf("failed to create Whisper backend: %w", err)
	}
	if err := backends.Register(backendWhisper); err != nil {
		return fmt.Errorf("failed to register Whisper backend: %w", err)
	}

	backendPiper, err := piper.NewBackend(cfg.PiperBin)
	if err != nil {
		return fmt.Errorf("failed to create Piper backend: %w", err)
	}
	if err := backends.Register(backendPiper); err != nil {
		return fmt.Errorf("failed to register Piper backend: %w", err)
	}

	return nil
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

	httpServer := buildHTTPServer(cfg, modelManager.Registry())
	grpcServer := buildGRPCServer(backends, modelManager.Registry())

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
	flag.StringVar(&cfg.LlamaBin, "llama-bin", ".rook/backends/llama-cpu/llama-server", "Path to llama binary")
	flag.StringVar(&cfg.WhisperBin, "whisper-bin", ".rook/backends/whisper-cpu/whisper-server", "Path to whisper binary")
	flag.StringVar(&cfg.PiperBin, "piper-bin", ".rook/backends/piper-cpu/piper", "Path to piper binary")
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
