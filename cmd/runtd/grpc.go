package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	runtdgrpc "github.com/ju4n97/runtd/api/grpc"
	"github.com/ju4n97/runtd/internal/backend"
	"github.com/ju4n97/runtd/internal/model"
	inferencev1 "github.com/ju4n97/runtd/sdk-go/pb/inference/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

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

	inferenceServer := runtdgrpc.NewInferenceServer(backends, models)
	inferencev1.RegisterInferenceServiceServer(server, inferenceServer)
	reflection.Register(server)

	return server
}

// runGRPCServer starts the gRPC server and handles graceful shutdown.
func runGRPCServer(ctx context.Context, server *grpc.Server, port int) error {
	addr := fmt.Sprintf(":%d", port)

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
		"address", "grpc://localhost"+addr,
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
