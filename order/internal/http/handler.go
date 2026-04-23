package http

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/marcos/eventflow/order/internal/domain"
)

type OrderUseCase interface {
	CreateOrder(ctx context.Context, in domain.OrderInput) error
}

type Handler struct {
	service OrderUseCase
}

func NewHandler(service OrderUseCase) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.POST("/orders", h.createOrder)
}

func (h *Handler) createOrder(c *gin.Context) {
	var input domain.OrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.CreateOrder(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Order created successfully"})
}
