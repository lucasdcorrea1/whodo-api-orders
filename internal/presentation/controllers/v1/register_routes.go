package v1

import (
	"GoModuleOrder/internal/application/usecases"
	"GoModuleOrder/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, orderController usecases.OrderUseCase, h *hub.Hub) {
	RegisterOrderRoutes(router, orderController, h)
}
