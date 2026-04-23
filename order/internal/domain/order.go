package domain

type Order struct {
	ID   string
	Text string
}

type OrderInput struct {
	ID   string `json:"id" binding:"required"`
	Text string `json:"text" binding:"required"`
}

type OrderCreatedEvent struct {
	OrderID string `json:"order_id"`
	Text    string `json:"text"`
}

type OrderNotificationEvent struct {
	OrderID string `json:"order_id"`
	Message string `json:"message"`
}
