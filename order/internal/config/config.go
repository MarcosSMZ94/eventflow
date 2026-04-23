package config

import "os"

type Config struct {
	AppPort                string
	NATSURL                string
	OrderCreatedTopic      string
	OrderNotificationTopic string
	TelemetryServiceName   string
	TelemetryEnabled       bool
	TelemetryOTLPEndpoint  string
	TelemetryOTLPInsecure  bool
}

func Load() *Config {
	defaultOrderCreatedTopic := getEnv("ORDER_TOPIC", "orders.created")

	return &Config{
		AppPort:                getEnv("APP_PORT", "8080"),
		NATSURL:                getEnv("NATS_URL", "nats://localhost:4222"),
		OrderCreatedTopic:      getEnv("ORDER_CREATED_TOPIC", defaultOrderCreatedTopic),
		OrderNotificationTopic: getEnv("ORDER_NOTIFICATION_TOPIC", "orders.notifications"),
		TelemetryServiceName:   getEnv("OTEL_SERVICE_NAME", "order-api"),
		TelemetryEnabled:       getEnvBool("OTEL_ENABLED", true),
		TelemetryOTLPEndpoint:  getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
		TelemetryOTLPInsecure:  getEnvBool("OTEL_EXPORTER_OTLP_INSECURE", true),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value == "1" || value == "true" || value == "TRUE" || value == "True"
}
