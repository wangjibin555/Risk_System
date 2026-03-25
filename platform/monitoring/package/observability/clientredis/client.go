package clientredis

import (
	"context"
	"errors"
	"time"

	"risk-system/platform/monitoring/package/observability/metrics"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

var ErrCacheMiss = errors.New("cache miss")

type Options struct {
	SlowThreshold time.Duration
	TracerName    string
}

type Client struct {
	name    string
	metrics *metrics.DependencyMetrics
	options Options
}

func New(name string, dependencyMetrics *metrics.DependencyMetrics) *Client {
	return NewWithOptions(name, dependencyMetrics, Options{})
}

func NewWithOptions(name string, dependencyMetrics *metrics.DependencyMetrics, options Options) *Client {
	if options.SlowThreshold <= 0 {
		options.SlowThreshold = 50 * time.Millisecond
	}
	if options.TracerName == "" {
		options.TracerName = "observability/clientredis"
	}

	return &Client{
		name:    name,
		metrics: dependencyMetrics,
		options: options,
	}
}

func (c *Client) Get(ctx context.Context, key string, fetch func(context.Context, string) (any, error)) (any, error) {
	return c.Do(ctx, "get", func(ctx context.Context) (any, error) {
		return fetch(ctx, key)
	})
}

func (c *Client) Do(ctx context.Context, command string, exec func(context.Context) (any, error)) (any, error) {
	var depOp *metrics.DependencyOperation
	if c.metrics != nil {
		depOp = c.metrics.Start("redis", c.name, command, c.options.SlowThreshold)
	}

	_, span := otel.Tracer(c.options.TracerName).Start(ctx, "dependency.redis."+command)
	defer span.End()
	span.SetAttributes(
		attribute.String("dependency.type", "redis"),
		attribute.String("dependency.name", c.name),
		attribute.String("dependency.operation", command),
	)

	value, err := exec(ctx)
	status := redisStatus(err)
	if depOp != nil {
		depOp.Finish(status)
	}
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	return value, nil
}

func redisStatus(err error) string {
	switch {
	case err == nil:
		return "hit"
	case errors.Is(err, ErrCacheMiss):
		return "miss"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	default:
		return "error"
	}
}
