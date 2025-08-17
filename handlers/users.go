package handlers

import (
	"aviator-backend/config"
	"aviator-backend/db"
	"aviator-backend/models"
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var cfg *config.Config

func Init(c *config.Config) { cfg = c }

func DemoLogin(c *gin.Context) {
	username := c.Query("username")
	if username == "" {
		c.JSON(400, gin.H{"error": "username required"})
		return
	}
	var user models.User
	tx := db.DB.Where("username=?", username).First(&user)
	if tx.Error != nil {
		if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			user = models.User{Username: username, BalanceCents: cfg.DemoStartingBalanceCents}
			db.DB.Create(&user)
		} else {
			c.JSON(500, gin.H{"error": tx.Error.Error()})
			return
		}
	}
	c.JSON(200, user)
}
