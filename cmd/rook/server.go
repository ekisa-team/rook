package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httplog/v3"
	"github.com/ju4n97/rook/internal/backend"
	"github.com/ju4n97/rook/internal/model"
	rookv1 "github.com/ju4n97/rook/rook-api/rook/v1"
	rookgrpc "github.com/ju4n97/rook/server/grpc"
	rookhttp "github.com/ju4n97/rook/server/http"
	"google.golang.org/grpc"
)

// buildHTTPServer creates and configures the HTTP server.
func buildHTTPServer(cfg *CLIConfig, backends *backend.Registry, models *model.Registry) *http.Server {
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

		rookhttp.NewLLMHandler(api, backends, models)
		rookhttp.NewSTTHandler(api, backends, models)
		rookhttp.NewTTSHandler(api, backends, models)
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
func buildGRPCServer(cfg *CLIConfig, backends *backend.Registry, models *model.Registry) *grpc.Server {
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			unaryLoggingInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			streamLoggingInterceptor(),
		),
	)

	rookServer := rookgrpc.NewServer(backends, models)
	rookv1.RegisterLLMServiceServer(grpcServer, rookServer)
	rookv1.RegisterSTTServiceServer(grpcServer, rookServer)
	rookv1.RegisterTTSServiceServer(grpcServer, rookServer)

	return grpcServer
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
