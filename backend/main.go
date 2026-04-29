package main

import (
	"ai-fitness-backend/config"
	"ai-fitness-backend/models"
	"ai-fitness-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect DB
	config.ConnectDB()

	// Auto create table
	config.DB.AutoMigrate(&models.User{})

	r := gin.Default()

	routes.SetupRoutes(r)

	r.Run(":8080")
}