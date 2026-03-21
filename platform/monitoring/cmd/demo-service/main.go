package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"risk-system/platform/monitoring/package/observability"
	"risk-system/platform/monitoring/package/observability/example"
)

func main() {
	ctx := context.Background()

	cfg := observability.Config{
		ServiceName:  envOrDefault("SERVICE_NAME", "risk-demo-service"),
		Environment:  envOrDefault("APP_ENV", "local"),
		Version:      envOrDefault("APP_VERSION", "0.1.0"),
		TraceEnabled: envOrDefault("TRACE_ENABLED", "true") == "true",
		OTLPEndpoint: envOrDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
	}

	app, err := example.New(ctx, cfg, ":8080")
	if err != nil {
		log.Fatalf("init demo service: %v", err)
	}

	go func() {
		app.Logger.Info("demo service started", "addr", app.Server.Addr)
		if err := app.Server.ListenAndServe(); err != nil && err.Error() != "http: Server closed" {
			log.Fatalf("serve demo service: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown demo service: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
