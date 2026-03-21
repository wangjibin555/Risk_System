package middleware

import (
	"fmt"
	"log/slog"
	"net/http"

	"risk-system/platform/monitoring/package/observability/logging"
)

func Recovery(baseLogger *slog.Logger, next http.Handler) http.Handler {
	if baseLogger == nil {
		baseLogger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger := logging.FromContext(r.Context())
				logger.Error("request panic recovered", "panic", fmt.Sprint(rec), "path", r.URL.Path)
				writeJSONError(w, http.StatusInternalServerError, "internal_error", "internal server error")
			}
		}()

		next.ServeHTTP(w, r)
	})
}
