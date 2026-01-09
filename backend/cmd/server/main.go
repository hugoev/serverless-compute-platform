// =============================================================================
// Serverless Compute Platform (SCP) - Main Server Entry Point
// =============================================================================
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/scp/backend/internal/config"
	"github.com/scp/backend/internal/server"
	"github.com/scp/backend/pkg/db"
	"github.com/scp/backend/pkg/k8s"
	"github.com/scp/backend/pkg/storage"
)

const (
	version = "1.0.0"
)

func main() {
	// Setup logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	log.Info().
		Str("version", version).
		Msg("🚀 Starting Serverless Compute Platform (SCP)")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	log.Info().
		Str("grpc_port", fmt.Sprintf("%d", cfg.Server.GRPCPort)).
		Str("http_port", fmt.Sprintf("%d", cfg.Server.HTTPPort)).
		Msg("Configuration loaded")

	// Initialize components
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize MinIO client
	minioClient, err := storage.NewMinIOClient(ctx, &cfg.MinIO)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize MinIO client")
	}
	log.Info().Msg("✅ MinIO client initialized")

	// Initialize Postgres client
	dbClient, err := db.NewPostgresClient(ctx, &cfg.Postgres)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize Postgres client")
	}
	defer dbClient.Close()
	log.Info().Msg("✅ Postgres client initialized")

	// Initialize Kubernetes client
	k8sClient, err := k8s.NewClient(&cfg.Kubernetes)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize Kubernetes client")
	}
	log.Info().Msg("✅ Kubernetes client initialized")

	// Create the gRPC server
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(server.LoggingInterceptor),
		grpc.StreamInterceptor(server.StreamLoggingInterceptor),
	)

	// Initialize and register the platform service
	platformService := server.NewPlatformService(minioClient, dbClient, k8sClient, cfg)
	server.RegisterPlatformServiceServer(grpcServer, platformService)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC server
	grpcListener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create gRPC listener")
	}

	go func() {
		log.Info().Msgf("📡 gRPC server listening on :%d", cfg.Server.GRPCPort)
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatal().Err(err).Msg("gRPC server error")
		}
	}()

	// Start HTTP gateway
	httpServer := server.NewHTTPServer(platformService, cfg.Server.HTTPPort)
	go func() {
		log.Info().Msgf("🌐 HTTP server listening on :%d", cfg.Server.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server error")
		}
	}()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("🛑 Shutting down server...")

	// Graceful shutdown
	grpcServer.GracefulStop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("HTTP server shutdown error")
	}

	log.Info().Msg("👋 Server stopped")
}
