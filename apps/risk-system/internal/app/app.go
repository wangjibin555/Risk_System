package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"risk-system/platform/monitoring/package/observability"
	"risk-system/platform/monitoring/package/observability/logging"
	"risk-system/platform/monitoring/package/observability/metrics"
	"risk-system/platform/monitoring/package/observability/middleware"
	"risk-system/platform/monitoring/package/observability/tracing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type Application struct {
	Logger          *slog.Logger
	Metrics         *metrics.HTTPMetrics
	DecisionMetrics *metrics.DecisionMetrics
	Server          *http.Server
	stop            func(context.Context) error
}

type decisionResponse struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

func New(ctx context.Context, cfg observability.Config, addr string) (*Application, error) {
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
		Subsystem: "system",
	})
	decisionMetrics := httpMetrics.NewDecisionMetrics("system")

	mux := http.NewServeMux()
	mux.Handle("/metrics", httpMetrics.Handler())
	mux.Handle("/healthz", middleware.WithObservability("/healthz", logger, httpMetrics, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})))
	mux.Handle("/decision", middleware.WithObservability("/decision", logger, httpMetrics, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			middleware.WriteJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only POST is allowed")
			return
		}

		tracer := otel.Tracer("risk-system/api")
		ctx, span := tracer.Start(r.Context(), "risk.decision")
		defer span.End()

		requestLogger := logging.FromContext(ctx)
		requestLogger.Info("evaluating risk decision", "channel", "demo")

		start := time.Now()
		time.Sleep(40 * time.Millisecond)
		decision := "review"
		reason := "demo_observability_validation"
		decisionMetrics.Observe(decision, reason, time.Since(start))
		span.SetAttributes(
			attribute.String("risk.channel", "demo"),
			attribute.String("risk.decision", decision),
		)

		middleware.WriteJSON(w, http.StatusOK, decisionResponse{
			Decision: decision,
			Reason:   reason,
		})
	})))

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &Application{
		Logger:          logger,
		Metrics:         httpMetrics,
		DecisionMetrics: decisionMetrics,
		Server:          server,
		stop:            stop,
	}, nil
}

func (a *Application) Shutdown(ctx context.Context) error {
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
