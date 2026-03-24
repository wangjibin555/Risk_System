package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"risk-system/apps/risk-system/internal/api/httpapi"
	"risk-system/apps/risk-system/internal/engine"
	"risk-system/apps/risk-system/internal/repository"
	"risk-system/apps/risk-system/internal/service"
	"risk-system/platform/monitoring/package/observability"
	"risk-system/platform/monitoring/package/observability/logging"
	"risk-system/platform/monitoring/package/observability/metrics"
	"risk-system/platform/monitoring/package/observability/tracing"
)

type Application struct {
	Logger          *slog.Logger
	Metrics         *metrics.HTTPMetrics
	DecisionMetrics *metrics.DecisionMetrics
	Server          *http.Server
	stop            func(context.Context) error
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

	profileRepo := repository.NewMockProfileRepository()
	ruleEngine := engine.NewRuleEngine()
	decisionService := service.NewDecisionService(profileRepo, ruleEngine, decisionMetrics)
	handler := httpapi.NewHandler(logger, httpMetrics, decisionService)

	server := &http.Server{
		Addr:              addr,
		Handler:           handler.Routes(),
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
