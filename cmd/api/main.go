package main

import (
	"log"

	"todo_api/internal/config"
	"todo_api/internal/database"
	"todo_api/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	pool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	router := gin.Default()
	router.SetTrustedProxies(nil)

	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message":  "Todo API is running",
			"status":   "success",
			"database": "connected",
		})
	})

	router.POST("/todos",handler.CreateTodoHandler(pool))
	router.GET("/todos",handler.GetAllTodosHandler(pool))
	router.GET("/todos/:id", handler.GetTodoByIdHandler(pool))
	router.PATCH("/todos/:id",handler.PatchTodoHandler(pool))
	router.DELETE("/todos/:id",handler.DeleteTodoHandler(pool))


	log.Printf("🚀 Server running on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
