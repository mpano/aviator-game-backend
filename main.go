package main

import (
	"aviator-backend/config"
	"aviator-backend/db"
	"aviator-backend/game"
	"aviator-backend/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	db.Init(cfg)
	handlers.Init(cfg)
	game.Init(cfg)

	r := gin.Default()
	r.GET("/health", handlers.HealthCheck)
	r.GET("/users/demo-login", handlers.DemoLogin)
	r.GET("/history/recent", handlers.RecentHistory)
	r.GET("/fairness/verify", handlers.VerifyFairness)
	r.GET("/ws", func(c *gin.Context) { game.ServeWs(c.Writer, c.Request) })

	go game.RunEngine()
	r.Run(":" + cfg.Port)
}
