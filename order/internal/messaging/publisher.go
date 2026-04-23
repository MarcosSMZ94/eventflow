package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/marcos/eventflow/order/internal/metrics"
	"github.com/nats-io/nats.go"
)

type EventPublisher interface {
	Publish(ctx context.Context, topic string, payload any) error
	Close() error
}

type NATSPublisher struct {
	conn *nats.Conn
}

func NewNATSPublisher(url string) (*NATSPublisher, error) {
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}

	return &NATSPublisher{conn: conn}, nil
}

func (p *NATSPublisher) Publish(ctx context.Context, topic string, payload any) error {
	start := time.Now()

	data, err := json.Marshal(payload)
	if err != nil {
		metrics.ObserveNATSPublishDuration(topic, "marshal_error", time.Since(start).Seconds())
		return fmt.Errorf("marshal payload: %w", err)
	}

	if err := p.conn.Publish(topic, data); err != nil {
		metrics.ObserveNATSPublishDuration(topic, "publish_error", time.Since(start).Seconds())
		return fmt.Errorf("publish nats message: %w", err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		flushCtx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()

		err := p.conn.FlushWithContext(flushCtx)
		if err != nil {
			metrics.ObserveNATSPublishDuration(topic, "flush_error", time.Since(start).Seconds())
			return err
		}

		metrics.ObserveNATSPublishDuration(topic, "success", time.Since(start).Seconds())
		return nil
	}

	flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = p.conn.FlushWithContext(flushCtx)
	if err != nil {
		metrics.ObserveNATSPublishDuration(topic, "flush_error", time.Since(start).Seconds())
		return err
	}

	metrics.ObserveNATSPublishDuration(topic, "success", time.Since(start).Seconds())
	return nil
}

func (p *NATSPublisher) Close() error {
	if p.conn != nil {
		p.conn.Close()
	}
	return nil
}
