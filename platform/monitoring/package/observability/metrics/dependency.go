package metrics

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type DependencyMetrics struct {
	total    *prometheus.CounterVec
	duration *prometheus.HistogramVec
	inflight *prometheus.GaugeVec
	retries  *prometheus.CounterVec
	slow     *prometheus.CounterVec
}

type DependencyOperation struct {
	metrics        *DependencyMetrics
	dependencyType string
	dependencyName string
	operation      string
	start          time.Time
	slowThreshold  time.Duration
}

func (m *HTTPMetrics) NewDependencyMetrics(subsystem string) *DependencyMetrics {
	total := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: m.namespace,
		Subsystem: subsystem,
		Name:      "dependency_calls_total",
		Help:      "Total number of external dependency calls.",
	}, []string{"dependency_type", "dependency_name", "operation", "status"})

	duration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: m.namespace,
		Subsystem: subsystem,
		Name:      "dependency_call_duration_seconds",
		Help:      "External dependency call latency in seconds.",
		Buckets:   []float64{0.001, 0.005, 0.01, 0.02, 0.05, 0.1, 0.2, 0.3, 0.5, 1, 2},
	}, []string{"dependency_type", "dependency_name", "operation", "status"})

	inflight := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: m.namespace,
		Subsystem: subsystem,
		Name:      "dependency_calls_inflight",
		Help:      "Current inflight external dependency calls.",
	}, []string{"dependency_type", "dependency_name", "operation"})

	retries := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: m.namespace,
		Subsystem: subsystem,
		Name:      "dependency_retries_total",
		Help:      "Total number of external dependency retries.",
	}, []string{"dependency_type", "dependency_name", "operation", "reason"})

	slow := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: m.namespace,
		Subsystem: subsystem,
		Name:      "dependency_slow_total",
		Help:      "Total number of slow external dependency calls.",
	}, []string{"dependency_type", "dependency_name", "operation", "threshold_ms"})

	m.registry.MustRegister(total, duration, inflight, retries, slow)

	return &DependencyMetrics{
		total:    total,
		duration: duration,
		inflight: inflight,
		retries:  retries,
		slow:     slow,
	}
}

func (m *DependencyMetrics) Begin(dependencyType string, dependencyName string, operation string) func(status string) {
	op := m.Start(dependencyType, dependencyName, operation, 0)
	return op.Finish
}

func (m *DependencyMetrics) Start(dependencyType string, dependencyName string, operation string, slowThreshold time.Duration) *DependencyOperation {
	m.inflight.WithLabelValues(dependencyType, dependencyName, operation).Inc()

	return &DependencyOperation{
		metrics:        m,
		dependencyType: dependencyType,
		dependencyName: dependencyName,
		operation:      operation,
		start:          time.Now(),
		slowThreshold:  slowThreshold,
	}
}

func (o *DependencyOperation) Retry(reason string) {
	if o == nil || o.metrics == nil {
		return
	}
	o.metrics.retries.WithLabelValues(o.dependencyType, o.dependencyName, o.operation, reason).Inc()
}

func (o *DependencyOperation) Finish(status string) {
	if o == nil || o.metrics == nil {
		return
	}

	elapsed := time.Since(o.start)
	o.metrics.inflight.WithLabelValues(o.dependencyType, o.dependencyName, o.operation).Dec()
	o.metrics.total.WithLabelValues(o.dependencyType, o.dependencyName, o.operation, status).Inc()
	o.metrics.duration.WithLabelValues(o.dependencyType, o.dependencyName, o.operation, status).Observe(elapsed.Seconds())

	if o.slowThreshold > 0 && elapsed > o.slowThreshold {
		o.metrics.slow.WithLabelValues(
			o.dependencyType,
			o.dependencyName,
			o.operation,
			strconv.FormatInt(o.slowThreshold.Milliseconds(), 10),
		).Inc()
	}
}
