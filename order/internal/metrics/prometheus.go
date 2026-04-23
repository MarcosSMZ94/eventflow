package metrics

import (
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	registerMetrics sync.Once

	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "order",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total de requisicoes HTTP processadas.",
		},
		[]string{"method", "route", "status"},
	)

	httpRequestDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "order",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "Duracao de requisicoes HTTP em segundos.",
			Buckets:   prometheus.DefBuckets,
		},
		[]string{"method", "route", "status"},
	)

	ordersCreatedTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Namespace: "order",
			Subsystem: "business",
			Name:      "orders_created_total",
			Help:      "Total de pedidos criados com sucesso.",
		},
	)

	orderCreateErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "order",
			Subsystem: "business",
			Name:      "order_create_errors_total",
			Help:      "Total de erros durante criacao de pedidos.",
		},
		[]string{"stage"},
	)

	natsPublishDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "order",
			Subsystem: "nats",
			Name:      "publish_duration_seconds",
			Help:      "Duracao da publicacao no NATS em segundos.",
			Buckets:   prometheus.DefBuckets,
		},
		[]string{"topic", "status"},
	)
)

func init() {
	registerMetrics.Do(func() {
		prometheus.MustRegister(
			httpRequestsTotal,
			httpRequestDurationSeconds,
			ordersCreatedTotal,
			orderCreateErrorsTotal,
			natsPublishDurationSeconds,
		)
	})
}

func HTTPMetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := strconv.Itoa(c.Writer.Status())
		route := c.FullPath()
		if route == "" {
			route = "unknown"
		}

		httpRequestsTotal.WithLabelValues(c.Request.Method, route, status).Inc()
		httpRequestDurationSeconds.WithLabelValues(c.Request.Method, route, status).Observe(time.Since(start).Seconds())
	}
}

func ObserveOrderCreated() {
	ordersCreatedTotal.Inc()
}

func ObserveOrderCreateError(stage string) {
	orderCreateErrorsTotal.WithLabelValues(stage).Inc()
}

func ObserveNATSPublishDuration(topic, status string, durationSeconds float64) {
	natsPublishDurationSeconds.WithLabelValues(topic, status).Observe(durationSeconds)
}
