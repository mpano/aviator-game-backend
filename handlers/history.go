package handlers

import (
	"aviator-backend/db"
	"aviator-backend/models"
	"github.com/gin-gonic/gin"
)

func RecentHistory(c *gin.Context) {
	var r []models.Round
	db.DB.Order("created_at desc").Limit(20).Find(&r)
	out := make([]map[string]any, 0, len(r))
	for _, x := range r {
		out = append(out, map[string]any{"nonce": x.Nonce, "crashPoint": x.CrashPoint})
	}
	c.JSON(200, out)
}
