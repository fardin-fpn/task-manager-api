package routes

import (
	"github.com/fardin-fpn/task-manager-api/middleware"
	"github.com/gin-gonic/gin"
)

func ProtectedRoutes(router *gin.Engine) {
	protected := router.Group("/api")
	protected.Use(middleware.JWTAuthMiddleware())

	protected.GET("/me", func(c *gin.Context) {
		userID := c.MustGet("user_id").(uint)
		c.JSON(200, gin.H{
			"message": "این یک مسیر محافظت شده است",
			"user_id": userID,
		})
	})
}
