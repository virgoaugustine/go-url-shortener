package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/virgoaugustine/go-url-shortener/internal/config"
	"github.com/virgoaugustine/go-url-shortener/internal/logger"
	"github.com/virgoaugustine/go-url-shortener/internal/rest"
	"github.com/virgoaugustine/go-url-shortener/internal/store"
)

func main() {
	log := logger.NewLogger(os.Stdout, slog.LevelInfo, false)
	cfg := config.LoadConfig()
	storage := store.NewMemorystore()
	routes := rest.NewHandler(log, storage)
	mux := http.NewServeMux()
	mux.Handle("/hello", rest.Make(routes.Hello, log))
	mux.Handle("/shorten", rest.Make(routes.ShortenURL, log))
	mux.Handle("/", rest.Make(routes.RedirectURL, log))
	handler := rest.Chain(
		mux,
		rest.WithRequestID,
	)
	server := &http.Server{
		Handler:      handler,
		Addr:         cfg.Addr,
		IdleTimeout:  30 * time.Second,
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  5 * time.Second,
	}

	go func() {
		log.Info("Starting Server")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("Failed to start server", "error", err)
			return
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("Error shutting down server gracefully", "error", err)
	}
	log.Info("Server shutdown gracefully")
}
