package handlers

import (
	"aviator-backend/config"
	"aviator-backend/game"
	"github.com/gin-gonic/gin"
)

func VerifyFairness(c *gin.Context) {
	serverSeed := c.Query("serverSeed")
	clientSeed := c.DefaultQuery("clientSeed", "demo-client")
	nonce := c.DefaultQuery("nonce", "0")
	cfg := config.Load()
	cp, err := game.VerifyCrashPoint(serverSeed, clientSeed, nonce, cfg.HouseEdgeBps)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"serverSeed": serverSeed, "clientSeed": clientSeed, "nonce": nonce, "crashPoint": cp})
}
