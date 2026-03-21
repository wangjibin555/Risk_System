package middleware

import (
	"log/slog"
	"net/http"

	"risk-system/platform/monitoring/package/observability/logging"
	"risk-system/platform/monitoring/package/observability/metrics"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func WithObservability(route string, baseLogger *slog.Logger, m *metrics.HTTPMetrics, next http.Handler) http.Handler {
	handler := RequestID(next)
	handler = Recovery(baseLogger, handler)

	if m != nil {
		handler = m.Instrument(route, handler)
	}

	handler = RequestLogger(baseLogger, handler)

	return otelhttp.NewHandler(handler, route)
}

func RequestLogger(baseLogger *slog.Logger, next http.Handler) http.Handler {
	if baseLogger == nil {
		baseLogger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := logging.WithLogger(r.Context(), baseLogger)
		r = r.WithContext(ctx)

		logger := logging.FromContext(ctx)
		logger.Info("incoming request",
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
		)
		next.ServeHTTP(w, r)
	})
}
