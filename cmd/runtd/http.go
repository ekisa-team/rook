package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httplog/v3"
	runtdhttp "github.com/ju4n97/runtd/api/http"
	"github.com/ju4n97/runtd/internal/backend"
	"github.com/ju4n97/runtd/internal/model"
	"github.com/ju4n97/runtd/internal/service"
)

// buildHTTPServer creates and configures the HTTP server.
func buildHTTPServer(port int, backends *backend.Registry, models *model.Registry) *http.Server {
	router := buildHTTPRouter()

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("runtd HTTP service is running."))
	})

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	router.Route("/v1", func(r chi.Router) {
		cfg := huma.DefaultConfig("RUNTD", "1.0.0")
		cfg.Servers = []*huma.Server{{URL: "/v1"}}
		api := humachi.New(r, cfg)

		llm := service.NewLLM(backends, models)
		stt := service.NewSTT(backends, models)
		tts := service.NewTTS(backends, models)

		runtdhttp.NewLLMHandler(api, llm)
		runtdhttp.NewSTTHandler(api, stt)
		runtdhttp.NewTTSHandler(api, tts)
	})

	return &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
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
		"address", "http://localhost"+server.Addr,
		"docs_v1", fmt.Sprintf("http://localhost%s/v1/docs", server.Addr),
	)

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		if ctx.Err() == nil {
			return fmt.Errorf("HTTP server error: %w", err)
		}
	}

	return nil
}
