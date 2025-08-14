package routes

import (
	"github.com/fardin-fpn/task-manager-api/controllers"
	"github.com/fardin-fpn/task-manager-api/middleware"
	"github.com/gin-gonic/gin"
)

func TaskRoutes(router *gin.Engine) {
	task := router.Group("/tasks")
	task.Use(middleware.JWTAuthMiddleware())

	task.POST("/", controllers.CreateTask)
	task.GET("/", controllers.GetTasks)
	task.GET("/:id", controllers.GetTaskByID)
	task.PUT("/:id", controllers.UpdateTask)
	task.DELETE("/:id", controllers.DeleteTask)
}
