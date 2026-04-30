package routes

import (
	"ai-fitness-backend/handlers"
	"ai-fitness-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/health", handlers.HealthCheck)

	r.POST("/auth/register", handlers.Register)
	r.POST("/auth/login", handlers.Login)

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/me", handlers.Me)
	}
}