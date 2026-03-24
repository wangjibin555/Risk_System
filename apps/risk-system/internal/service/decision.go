package service

import (
	"context"
	"errors"
	"time"

	"risk-system/apps/risk-system/internal/domain"
	"risk-system/apps/risk-system/internal/engine"
	"risk-system/apps/risk-system/internal/repository"
	"risk-system/platform/monitoring/package/observability/logging"
	"risk-system/platform/monitoring/package/observability/metrics"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

var ErrMissingUserID = errors.New("user_id is required")

type DecisionService struct {
	repository      repository.ProfileRepository
	engine          engine.DecisionEngine
	decisionMetrics *metrics.DecisionMetrics
}

func NewDecisionService(repo repository.ProfileRepository, decisionEngine engine.DecisionEngine, decisionMetrics *metrics.DecisionMetrics) *DecisionService {
	return &DecisionService{
		repository:      repo,
		engine:          decisionEngine,
		decisionMetrics: decisionMetrics,
	}
}

func (s *DecisionService) Decide(ctx context.Context, req domain.DecisionRequest) (domain.DecisionResult, error) {
	tracer := otel.Tracer("risk-system/service")
	ctx, span := tracer.Start(ctx, "risk.decision_service.decide")
	defer span.End()

	start := time.Now()

	if req.UserID == "" {
		return domain.DecisionResult{}, ErrMissingUserID
	}
	if req.Channel == "" {
		req.Channel = "unknown"
	}

	logger := logging.FromContext(ctx)
	logger.Info("starting decision flow", "user_id", req.UserID, "channel", req.Channel)

	profile, err := s.repository.LoadProfile(ctx, req.UserID)
	if err != nil {
		return domain.DecisionResult{}, err
	}

	result, err := s.engine.Evaluate(ctx, req, profile)
	if err != nil {
		return domain.DecisionResult{}, err
	}

	if s.decisionMetrics != nil {
		s.decisionMetrics.Observe(result.Decision, result.Reason, time.Since(start))
	}

	span.SetAttributes(
		attribute.String("risk.user_id", req.UserID),
		attribute.String("risk.channel", req.Channel),
		attribute.String("risk.decision", result.Decision),
	)

	logger.Info("decision flow completed", "decision", result.Decision, "reason", result.Reason)
	return result, nil
}
