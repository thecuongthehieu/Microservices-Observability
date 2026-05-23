package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/thecuongthehieu/microservices-observability/services/service-c/internal/handler"
	"github.com/thecuongthehieu/microservices-observability/shared/pkg/httpclient"
	"github.com/thecuongthehieu/microservices-observability/shared/pkg/middleware"
	"github.com/thecuongthehieu/microservices-observability/shared/pkg/telemetry"
)

const serviceName = "service-c"

func main() {
	ctx := context.Background()

	shutdown, err := telemetry.Setup(ctx, telemetry.Config{
		ServiceName:    serviceName,
		ServiceVersion: "0.1.0",
		DeploymentEnv:  getEnv("DEPLOYMENT_ENV", "local"),
		OTLPEndpoint:   getEnv("OTEL_COLLECTOR_ENDPOINT", "localhost:4317"),
	})
	if err != nil {
		slog.Error("telemetry setup failed", "error", err)
		os.Exit(1)
	}
	defer shutdown(ctx)

	logger := telemetry.NewLogger(serviceName)
	client := httpclient.New()

	mux := http.NewServeMux()
	handler.New(logger, client, "").Register(mux) // leaf node, no downstream

	srv := &http.Server{
		Addr:    ":" + getEnv("SERVICE_C_PORT", "8083"),
		Handler: middleware.Telemetry(logger)(mux),
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("starting", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	logger.Info("shutting down")
	srv.Shutdown(ctx)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
