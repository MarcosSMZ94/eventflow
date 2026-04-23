package app

import (
	"context"
	"fmt"

	"github.com/marcos/eventflow/order/internal/domain"
	"github.com/marcos/eventflow/order/internal/messaging"
	"github.com/marcos/eventflow/order/internal/metrics"
)

type OrderService struct {
	publisher              messaging.EventPublisher
	orderCreatedTopic      string
	orderNotificationTopic string
}

func NewOrderService(
	publisher messaging.EventPublisher,
	orderCreatedTopic string,
	orderNotificationTopic string,
) *OrderService {
	return &OrderService{
		publisher:              publisher,
		orderCreatedTopic:      orderCreatedTopic,
		orderNotificationTopic: orderNotificationTopic,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, in domain.OrderInput) error {
	createdEvent := domain.OrderCreatedEvent{
		OrderID: in.ID,
		Text:    in.Text,
	}
	if err := s.publisher.Publish(ctx, s.orderCreatedTopic, createdEvent); err != nil {
		metrics.ObserveOrderCreateError("publish_order_created")
		return fmt.Errorf("publish order created event: %w", err)
	}

	notificationEvent := domain.OrderNotificationEvent{
		OrderID: in.ID,
		Message: fmt.Sprintf("Order %s was created", in.ID),
	}
	if err := s.publisher.Publish(ctx, s.orderNotificationTopic, notificationEvent); err != nil {
		metrics.ObserveOrderCreateError("publish_order_notification")
		return fmt.Errorf("publish order notification event: %w", err)
	}

	metrics.ObserveOrderCreated()

	return nil

}
