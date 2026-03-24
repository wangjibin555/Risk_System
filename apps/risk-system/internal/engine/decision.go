package engine

import (
	"context"
	"time"

	"risk-system/apps/risk-system/internal/domain"
	"risk-system/platform/monitoring/package/observability/logging"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type DecisionEngine interface {
	Evaluate(ctx context.Context, req domain.DecisionRequest, profile domain.Profile) (domain.DecisionResult, error)
}

type RuleEngine struct{}

func NewRuleEngine() *RuleEngine {
	return &RuleEngine{}
}

func (e *RuleEngine) Evaluate(ctx context.Context, req domain.DecisionRequest, profile domain.Profile) (domain.DecisionResult, error) {
	tracer := otel.Tracer("risk-system/engine")
	ctx, span := tracer.Start(ctx, "risk.rule_engine.evaluate")
	defer span.End()

	logger := logging.FromContext(ctx)
	logger.Info("evaluating decision rule", "channel", req.Channel, "risk_score", profile.RiskScore)

	time.Sleep(25 * time.Millisecond)

	result := domain.DecisionResult{
		Decision: "review",
		Reason:   "demo_observability_validation",
	}

	if profile.RiskScore < 40 {
		result.Decision = "pass"
		result.Reason = "low_risk_score"
	}

	if profile.RiskScore >= 90 {
		result.Decision = "reject"
		result.Reason = "high_risk_score"
	}

	span.SetAttributes(
		attribute.String("risk.channel", req.Channel),
		attribute.Int("risk.score", profile.RiskScore),
		attribute.String("risk.decision", result.Decision),
	)

	return result, nil
}
