package example

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"risk-system/platform/monitoring/package/observability"
	"risk-system/platform/monitoring/package/observability/logging"
	"risk-system/platform/monitoring/package/observability/metrics"
	"risk-system/platform/monitoring/package/observability/middleware"
	"risk-system/platform/monitoring/package/observability/tracing"

	"go.opentelemetry.io/otel"
)

type App struct {
	Logger  *slog.Logger
	Metrics *metrics.HTTPMetrics
	Server  *http.Server
	stop    func(context.Context) error
}

func New(ctx context.Context, cfg observability.Config, addr string) (*App, error) {
	logger := logging.New(logging.Config{
		ServiceName: cfg.ServiceName,
		Environment: cfg.Environment,
		Version:     cfg.Version,
	})

	stop, err := tracing.Init(ctx, cfg)
	if err != nil {
		return nil, err
	}

	httpMetrics := metrics.NewHTTPMetrics(metrics.Config{
		Namespace: "risk",
		Subsystem: "demo",
	})

	mux := http.NewServeMux()
	mux.Handle("/metrics", httpMetrics.Handler())
	mux.Handle("/healthz", middleware.WithObservability("/healthz", logger, httpMetrics, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})))
	mux.Handle("/hello", middleware.WithObservability("/hello", logger, httpMetrics, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tracer := otel.Tracer("risk-system/demo-service")
		_, span := tracer.Start(r.Context(), "demo.hello")
		defer span.End()

		reqLogger := logging.FromContext(r.Context())
		reqLogger.Info("processing hello request")

		time.Sleep(25 * time.Millisecond)
		_, _ = w.Write([]byte(fmt.Sprintf("hello from %s\n", cfg.ServiceName)))
	})))

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{
		Logger:  logger,
		Metrics: httpMetrics,
		Server:  server,
		stop:    stop,
	}, nil
}

func (a *App) Shutdown(ctx context.Context) error {
	var serverErr error
	if a.Server != nil {
		serverErr = a.Server.Shutdown(ctx)
	}
	if a.stop != nil {
		if err := a.stop(ctx); err != nil && serverErr == nil {
			serverErr = err
		}
	}
	return serverErr
}
