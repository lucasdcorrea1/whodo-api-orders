package v1

import (
	"GoModuleOrder/internal/application/usecases"
	"GoModuleOrder/internal/interfaces/http/handlers"
	"GoModuleOrder/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

// RegisterOrderRoutes registra as rotas de CRUD para orders.
func RegisterOrderRoutes(router *gin.Engine, orderUseCase usecases.OrderUseCase, h *hub.Hub) {
	handler := handlers.NewOrderHandler(orderUseCase, h)

	api := router.Group("/api/v1")
	{
		api.POST("/orders", handler.CreateOrder)
		api.PUT("/orders/:id", handler.UpdateOrder)
		api.DELETE("/orders/:id", handler.DeleteOrder)
		api.GET("/orders/:id", handler.GetOrder)
		api.GET("/orders", handler.ListOrders)
	}
}
