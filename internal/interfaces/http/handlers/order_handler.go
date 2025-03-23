package handlers

import (
	"GoModuleOrder/internal/application/usecases"
	"GoModuleOrder/internal/domain/models"
	"GoModuleOrder/internal/infra/services/websocketservice"
	"GoModuleOrder/internal/interfaces/http/handlers/websocket/hub"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// OrderHandler é responsável por receber as requisições HTTP relacionadas aos pedidos.
type OrderHandler struct {
	orderUseCase usecases.OrderUseCase
	hub          *hub.Hub
}

// NewOrderHandler cria uma nova instância de OrderHandler.
func NewOrderHandler(orderUseCase usecases.OrderUseCase, h *hub.Hub) *OrderHandler {
	return &OrderHandler{
		orderUseCase: orderUseCase,
		hub:          h,
	}
}

// CreateOrder cria um novo pedido.
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if order.DateDelivery != nil {
		*order.DateDelivery = order.DateDelivery.Truncate(time.Second)
	}

	if err := h.orderUseCase.CreateOrder(&order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Order created successfully", "order": order})
}

func (h *OrderHandler) UpdateOrder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	order.ID = id

	if err := h.orderUseCase.UpdateOrder(&order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	wsService := websocketservice.NewWebSocketService(h.hub)
	if orderData, err := json.Marshal(order); err == nil {
		wsService.Publish("order", "updated", orderData)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order updated successfully", "order": order})
}

// DeleteOrder remove um pedido pelo ID.
func (h *OrderHandler) DeleteOrder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	if err := h.orderUseCase.DeleteOrder(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order deleted successfully"})
}

// GetOrder retorna os detalhes de um pedido pelo ID.
func (h *OrderHandler) GetOrder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	order, err := h.orderUseCase.FindOrderByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if order == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}
	c.JSON(http.StatusOK, order)
}

// ListOrders retorna todos os pedidos.
func (h *OrderHandler) ListOrders(c *gin.Context) {
	orders, err := h.orderUseCase.ListOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}
