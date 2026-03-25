package clienthttp

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"risk-system/platform/monitoring/package/observability/metrics"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type Options struct {
	Timeout       time.Duration
	MaxRetries    int
	RetryBackoff  time.Duration
	SlowThreshold time.Duration
	TracerName    string
}

type Client struct {
	name       string
	httpClient *http.Client
	metrics    *metrics.DependencyMetrics
	options    Options
}

type Transport struct {
	name    string
	base    http.RoundTripper
	metrics *metrics.DependencyMetrics
	options Options
}

func New(name string, httpClient *http.Client, dependencyMetrics *metrics.DependencyMetrics) *Client {
	return NewWithOptions(name, httpClient, dependencyMetrics, Options{})
}

func NewWithOptions(name string, httpClient *http.Client, dependencyMetrics *metrics.DependencyMetrics, options Options) *Client {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	if options.Timeout > 0 && httpClient.Timeout == 0 {
		httpClient.Timeout = options.Timeout
	}

	return &Client{
		name:       name,
		httpClient: httpClient,
		metrics:    dependencyMetrics,
		options:    normalizeOptions(options, "observability/clienthttp"),
	}
}

func NewTransport(name string, base http.RoundTripper, dependencyMetrics *metrics.DependencyMetrics) *Transport {
	return NewTransportWithOptions(name, base, dependencyMetrics, Options{})
}

func NewTransportWithOptions(name string, base http.RoundTripper, dependencyMetrics *metrics.DependencyMetrics, options Options) *Transport {
	if base == nil {
		base = http.DefaultTransport
	}

	return &Transport{
		name:    name,
		base:    base,
		metrics: dependencyMetrics,
		options: normalizeOptions(options, "observability/clienthttp"),
	}
}

func (c *Client) Do(ctx context.Context, operation string, req *http.Request) (*http.Response, error) {
	req = req.WithContext(ctx)
	opName := normalizeOperation(operation, req)

	var depOp *metrics.DependencyOperation
	if c.metrics != nil {
		depOp = c.metrics.Start("http", c.name, opName, c.options.SlowThreshold)
	}

	tracer := otel.Tracer(c.options.TracerName)
	ctx, span := tracer.Start(ctx, "dependency.http."+opName)
	defer span.End()
	req = req.WithContext(ctx)
	span.SetAttributes(
		attribute.String("dependency.type", "http"),
		attribute.String("dependency.name", c.name),
		attribute.String("dependency.operation", opName),
		attribute.String("http.method", req.Method),
		attribute.String("http.url", req.URL.String()),
	)

	var resp *http.Response
	var err error

	for attempt := 0; attempt <= c.options.MaxRetries; attempt++ {
		resp, err = c.httpClient.Do(req)
		if !shouldRetry(resp, err) || attempt == c.options.MaxRetries {
			break
		}
		if depOp != nil {
			depOp.Retry(retryReason(resp, err))
		}
		time.Sleep(c.options.RetryBackoff)
	}

	status := httpStatus(resp, err)
	if depOp != nil {
		depOp.Finish(status)
	}
	span.SetAttributes(
		attribute.String("dependency.status", status),
		attribute.Int("http.status_code", responseCode(resp)),
	)
	if err != nil {
		span.RecordError(err)
	}

	return resp, err
}

func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	opName := normalizeOperation("", req)

	var depOp *metrics.DependencyOperation
	if t.metrics != nil {
		depOp = t.metrics.Start("http", t.name, opName, t.options.SlowThreshold)
	}

	resp, err := t.base.RoundTrip(req)
	if depOp != nil {
		depOp.Finish(httpStatus(resp, err))
	}

	return resp, err
}

func normalizeOptions(options Options, tracerName string) Options {
	if options.RetryBackoff <= 0 {
		options.RetryBackoff = 50 * time.Millisecond
	}
	if options.SlowThreshold <= 0 {
		options.SlowThreshold = 200 * time.Millisecond
	}
	if options.TracerName == "" {
		options.TracerName = tracerName
	}
	return options
}

func normalizeOperation(operation string, req *http.Request) string {
	if operation != "" {
		return operation
	}
	if req == nil || req.Method == "" {
		return "request"
	}
	return strings.ToLower(req.Method)
}

func shouldRetry(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}
	if resp == nil {
		return true
	}
	return resp.StatusCode >= 500
}

func retryReason(resp *http.Response, err error) string {
	if err != nil {
		if isTimeout(err) {
			return "timeout"
		}
		return "error"
	}
	if resp != nil && resp.StatusCode >= 500 {
		return "server_error"
	}
	return "retry"
}

func httpStatus(resp *http.Response, err error) string {
	if err != nil {
		if isTimeout(err) {
			return "timeout"
		}
		return "error"
	}
	if resp == nil {
		return "error"
	}
	if resp.StatusCode >= 500 {
		return "server_error"
	}
	if resp.StatusCode >= 400 {
		return "client_error"
	}
	return "success"
}

func responseCode(resp *http.Response) int {
	if resp == nil {
		return 0
	}
	return resp.StatusCode
}

func isTimeout(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}
