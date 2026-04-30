package handlers

import (
	"net/http"

	"ai-fitness-backend/config"
	"ai-fitness-backend/models"

	"github.com/gin-gonic/gin"
)

func Me(c *gin.Context) {
	userID := c.MustGet("user_id")

	var user models.User
	config.DB.First(&user, userID)

	c.JSON(http.StatusOK, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}