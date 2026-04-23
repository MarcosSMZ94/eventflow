package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/marcos/eventflow/order/internal/config"
	httpHandler "github.com/marcos/eventflow/order/internal/http"
	"github.com/marcos/eventflow/order/internal/messaging"
	"github.com/marcos/eventflow/order/internal/metrics"
	"github.com/marcos/eventflow/order/internal/telemetry"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

type Application struct {
	cfg               *config.Config
	publisher         messaging.EventPublisher
	httpServer        *http.Server
	shutdownTelemetry func(context.Context) error
}

func New(cfg *config.Config) (*Application, error) {
	shutdownTelemetry, err := telemetry.SetupTracing(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("setup tracing: %w", err)
	}

	publisher, err := messaging.NewNATSPublisher(cfg.NATSURL)
	if err != nil {
		_ = shutdownTelemetry(context.Background())
		return nil, fmt.Errorf("create event publisher: %w", err)
	}

	service := NewOrderService(publisher, cfg.OrderCreatedTopic, cfg.OrderNotificationTopic)

	router := gin.New()

	router.Use(gin.Logger(), gin.Recovery())
	router.Use(metrics.HTTPMetricsMiddleware())
	router.Use(otelgin.Middleware(cfg.TelemetryServiceName))
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	handler := httpHandler.NewHandler(service)
	handler.RegisterRoutes(router)

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	return &Application{cfg: cfg, publisher: publisher, httpServer: server, shutdownTelemetry: shutdownTelemetry}, nil
}

func (a *Application) Run() error {
	return a.httpServer.ListenAndServe()
}

func (a *Application) Shutdown(ctx context.Context) error {
	err := a.httpServer.Shutdown(ctx)

	if a.shutdownTelemetry != nil {
		if telemetryErr := a.shutdownTelemetry(ctx); telemetryErr != nil {
			if err != nil {
				return errors.Join(err, fmt.Errorf("shutdown telemetry: %w", telemetryErr))
			}

			return fmt.Errorf("shutdown telemetry: %w", telemetryErr)
		}
	}

	return err
}

func (a *Application) Close() {
	if a.publisher != nil {
		_ = a.publisher.Close()
	}
}
