package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/prodzombie/quintaedizione.api/internal/app"
	"github.com/prodzombie/quintaedizione.api/internal/config"
)

func main() {
	godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("application error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	application, err := app.New(cfg, logger)
	if err != nil {
		return err
	}
	defer application.Close()

	httpServer := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      application.Router(),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	httpListener, err := net.Listen("tcp", httpServer.Addr)
	if err != nil {
		return fmt.Errorf("listen for HTTP: %w", err)
	}
	defer httpListener.Close()
	grpcListener, err := net.Listen("tcp", cfg.Server.GRPCAddr)
	if err != nil {
		return fmt.Errorf("listen for gRPC: %w", err)
	}
	defer grpcListener.Close()
	grpcServer := application.NewGRPCServer()

	shutdown, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 2)
	go func() {
		logger.Info("HTTP server starting", "address", httpListener.Addr().String())
		serverErrors <- httpServer.Serve(httpListener)
	}()
	go func() {
		logger.Info("gRPC server starting", "address", grpcListener.Addr().String())
		serverErrors <- grpcServer.Serve(grpcListener)
	}()

	var serveErr error
	select {
	case serveErr = <-serverErrors:
	case <-shutdown.Done():
		logger.Info("shutdown requested")
	}
	stop()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	grpcDone := make(chan struct{})
	go func() {
		defer close(grpcDone)
		grpcServer.Shutdown(ctx)
	}()
	httpErr := httpServer.Shutdown(ctx)
	if httpErr != nil {
		_ = httpServer.Close()
	}
	<-grpcDone
	return errors.Join(serveErr, httpErr)
}
