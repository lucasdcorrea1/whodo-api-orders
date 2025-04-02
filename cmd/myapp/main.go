package main

import (
	"log"
	"net/http"

	"GoModuleOrder/internal/app"
	"GoModuleOrder/internal/application/usecases"
	"GoModuleOrder/internal/interfaces/http/handlers/websocket/hub"
	"GoModuleOrder/internal/persistence/database"
	"GoModuleOrder/internal/persistence/repositories"
	v1 "GoModuleOrder/internal/presentation/controllers/v1"

	_ "GoModuleOrder/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	app.LoadEnv()
	database.InitDB()

	r := gin.Default()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	hubInstance := hub.NewHub()
	go hubInstance.Run()

	orderRepo := repositories.NewOrderRepository()
	orderUseCase := usecases.NewOrderUseCase(orderRepo)
	v1.RegisterOrderRoutes(r, orderUseCase, hubInstance)

	log.Println("API is running on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
