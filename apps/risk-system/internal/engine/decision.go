package engine

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"risk-system/apps/risk-system/internal/domain"
	"risk-system/platform/monitoring/package/observability/clienthttp"
	"risk-system/platform/monitoring/package/observability/logging"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type DecisionEngine interface {
	Evaluate(ctx context.Context, req domain.DecisionRequest, profile domain.Profile) (domain.DecisionResult, error)
}

type RuleEngine struct {
	fraudClient *clienthttp.Client
}

func NewRuleEngine(fraudClient *clienthttp.Client) *RuleEngine {
	return &RuleEngine{fraudClient: fraudClient}
}

func (e *RuleEngine) Evaluate(ctx context.Context, req domain.DecisionRequest, profile domain.Profile) (domain.DecisionResult, error) {
	tracer := otel.Tracer("risk-system/engine")
	ctx, span := tracer.Start(ctx, "risk.rule_engine.evaluate")
	defer span.End()

	logger := logging.FromContext(ctx)
	logger.Info("evaluating decision rule", "channel", req.Channel, "risk_score", profile.RiskScore)

	e.callFraudCheck(ctx, req)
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

func (e *RuleEngine) callFraudCheck(ctx context.Context, req domain.DecisionRequest) {
	if e.fraudClient == nil {
		time.Sleep(12 * time.Millisecond)
		return
	}

	reqBody := io.NopCloser(strings.NewReader(`{"score":"ok"}`))
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://fraud-score-service/internal/score", reqBody)
	if err != nil {
		return
	}

	httpReq.Header.Set("X-Risk-Channel", req.Channel)
	resp, err := e.fraudClient.Do(ctx, "score", httpReq)
	if err == nil && resp != nil {
		_ = resp.Body.Close()
	}
}

type mockFraudTransport struct{}

func NewMockFraudHTTPClient() *http.Client {
	return &http.Client{
		Transport: &mockFraudTransport{},
	}
}

func (t *mockFraudTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	_ = req
	time.Sleep(12 * time.Millisecond)

	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"decision":"ok"}`)),
		Header:     make(http.Header),
	}, nil
}
