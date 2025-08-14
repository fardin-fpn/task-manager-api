package main

import (
	"log"
	"os"

	"github.com/fardin-fpn/task-manager-api/config"
	"github.com/fardin-fpn/task-manager-api/models"
	"github.com/fardin-fpn/task-manager-api/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("خطا در بار گذاری فایل .env")
	}

	config.ConnectDB()
	config.DB.AutoMigrate(&models.User{}, &models.Task{})

	r := gin.Default()

	routes.AuthRoutes(r)
	routes.ProtectedRoutes(r)
	routes.TaskRoutes(r)

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Welcome to Task Manager API"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)

}
