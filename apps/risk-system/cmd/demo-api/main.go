package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"risk-system/apps/risk-system/internal/app"
	"risk-system/platform/monitoring/package/observability"
)

func main() {
	ctx := context.Background()

	cfg := observability.Config{
		ServiceName:  envOrDefault("SERVICE_NAME", "risk-system-demo"),
		Environment:  envOrDefault("APP_ENV", "local"),
		Version:      envOrDefault("APP_VERSION", "0.1.0"),
		TraceEnabled: envOrDefault("TRACE_ENABLED", "true") == "true",
		OTLPEndpoint: envOrDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4317"),
	}

	application, err := app.New(ctx, cfg, ":8080")
	if err != nil {
		log.Fatalf("init risk-system app: %v", err)
	}

	go func() {
		application.Logger.Info("risk system demo started", "addr", application.Server.Addr)
		if err := application.Server.ListenAndServe(); err != nil && err.Error() != "http: Server closed" {
			log.Fatalf("serve risk-system demo: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := application.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown risk-system demo: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
