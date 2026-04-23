package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
)

type OrderCreatedEvent struct {
	OrderID string `json:"order_id"`
	Text    string `json:"text"`
}

func main() {
	url := getEnv("NATS_URL", "nats://localhost:4222")
	subject := getEnv("ORDER_TOPIC", ">")

	conn, err := nats.Connect(url, nats.Name("eventflow-client"))
	if err != nil {
		log.Fatalf("failed to connect to nats: %v", err)
	}
	defer conn.Close()

	log.Printf("listening on %s from %s", subject, url)

	if _, err := conn.Subscribe(subject, func(msg *nats.Msg) {
		var event OrderCreatedEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			log.Printf("received invalid event payload: %s", string(msg.Data))
			return
		}

		fmt.Printf("[%s] order_id=%s text=%q\n", time.Now().Format(time.RFC3339), event.OrderID, event.Text)
	}); err != nil {
		log.Fatalf("failed to subscribe to %s: %v", subject, err)
	}

	if err := conn.Flush(); err != nil {
		log.Fatalf("failed to flush subscription setup: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	if err := conn.Drain(); err != nil {
		log.Printf("failed to drain connection: %v", err)
	}
	log.Println("client stopped")
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
