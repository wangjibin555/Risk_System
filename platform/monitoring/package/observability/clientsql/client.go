package clientsql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"risk-system/platform/monitoring/package/observability/metrics"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type Options struct {
	SlowThreshold time.Duration
	TracerName    string
}

type Client struct {
	name    string
	db      *sql.DB
	metrics *metrics.DependencyMetrics
	options Options
}

func New(name string, dependencyMetrics *metrics.DependencyMetrics) *Client {
	return NewWithOptions(name, nil, dependencyMetrics, Options{})
}

func NewDB(name string, db *sql.DB, dependencyMetrics *metrics.DependencyMetrics) *Client {
	return NewWithOptions(name, db, dependencyMetrics, Options{})
}

func NewWithOptions(name string, db *sql.DB, dependencyMetrics *metrics.DependencyMetrics, options Options) *Client {
	if options.SlowThreshold <= 0 {
		options.SlowThreshold = 150 * time.Millisecond
	}
	if options.TracerName == "" {
		options.TracerName = "observability/clientsql"
	}

	return &Client{
		name:    name,
		db:      db,
		metrics: dependencyMetrics,
		options: options,
	}
}

func (c *Client) Query(ctx context.Context, operation string, query func(context.Context) (any, error)) (any, error) {
	op := c.start(ctx, operation)
	defer op.span.End()

	value, err := query(ctx)
	op.finish(sqlStatus(err), err)
	if err != nil {
		return nil, err
	}

	return value, nil
}

func (c *Client) QueryContext(ctx context.Context, operation string, query string, args ...any) (*sql.Rows, error) {
	if c.db == nil {
		return nil, sql.ErrConnDone
	}

	op := c.start(ctx, operation)
	defer op.span.End()

	rows, err := c.db.QueryContext(ctx, query, args...)
	op.finish(sqlStatus(err), err)
	return rows, err
}

func (c *Client) ExecContext(ctx context.Context, operation string, query string, args ...any) (sql.Result, error) {
	if c.db == nil {
		return nil, sql.ErrConnDone
	}

	op := c.start(ctx, operation)
	defer op.span.End()

	result, err := c.db.ExecContext(ctx, query, args...)
	op.finish(sqlStatus(err), err)
	return result, err
}

func (c *Client) QueryRowContext(ctx context.Context, operation string, query string, args ...any) *sql.Row {
	if c.db == nil {
		return nil
	}

	op := c.start(ctx, operation)
	defer op.span.End()

	row := c.db.QueryRowContext(ctx, query, args...)
	op.finish("success", nil)
	return row
}

type operationContext struct {
	span  trace.Span
	depOp *metrics.DependencyOperation
}

func (c *Client) start(ctx context.Context, operation string) operationContext {
	var depOp *metrics.DependencyOperation
	if c.metrics != nil {
		depOp = c.metrics.Start("db", c.name, operation, c.options.SlowThreshold)
	}

	_, span := otel.Tracer(c.options.TracerName).Start(ctx, "dependency.db."+operation)
	span.SetAttributes(
		attribute.String("dependency.type", "db"),
		attribute.String("dependency.name", c.name),
		attribute.String("dependency.operation", operation),
	)

	return operationContext{
		span:  span,
		depOp: depOp,
	}
}

func (o operationContext) finish(status string, err error) {
	if o.depOp != nil {
		o.depOp.Finish(status)
	}
	if err != nil {
		o.span.RecordError(err)
	}
}

func sqlStatus(err error) string {
	switch {
	case err == nil:
		return "success"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	default:
		return "error"
	}
}
