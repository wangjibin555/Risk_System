package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"risk-system/apps/risk-system/internal/domain"
	"risk-system/apps/risk-system/internal/service"
	"risk-system/platform/monitoring/package/observability/logging"
	"risk-system/platform/monitoring/package/observability/metrics"
	"risk-system/platform/monitoring/package/observability/middleware"

	"go.opentelemetry.io/otel"
)

type Handler struct {
	logger   *slog.Logger
	metrics  *metrics.HTTPMetrics
	decision *service.DecisionService
}

func NewHandler(logger *slog.Logger, httpMetrics *metrics.HTTPMetrics, decisionService *service.DecisionService) *Handler {
	return &Handler{
		logger:   logger,
		metrics:  httpMetrics,
		decision: decisionService,
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/metrics", h.metrics.Handler())
	mux.Handle("/healthz", middleware.WithObservability("/healthz", h.logger, h.metrics, http.HandlerFunc(h.healthz)))
	mux.Handle("/decision", middleware.WithObservability("/decision", h.logger, h.metrics, http.HandlerFunc(h.decisionHandler)))
	return mux
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (h *Handler) decisionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		middleware.WriteJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only POST is allowed")
		return
	}

	tracer := otel.Tracer("risk-system/api")
	ctx, span := tracer.Start(r.Context(), "risk.decision")
	defer span.End()

	var req domain.DecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteJSONError(w, http.StatusBadRequest, "invalid_request", "request body must be valid json")
		return
	}

	result, err := h.decision.Decide(ctx, req)
	if err != nil {
		logger := logging.FromContext(ctx)
		logger.Error("decision request failed", "error", err.Error())

		if errors.Is(err, service.ErrMissingUserID) {
			middleware.WriteJSONError(w, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}

		middleware.WriteJSONError(w, http.StatusInternalServerError, "internal_error", "decision failed")
		return
	}

	middleware.WriteJSON(w, http.StatusOK, result)
}
