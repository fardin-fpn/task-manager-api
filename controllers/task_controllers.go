package controllers

import (
	"net/http"
	"strconv"

	"github.com/fardin-fpn/task-manager-api/config"
	"github.com/fardin-fpn/task-manager-api/models"
	"github.com/gin-gonic/gin"
)

type CreateTaskInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

func CreateTask(c *gin.Context) {
	var input CreateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("user_id").(uint)

	task := models.Task{
		Title:       input.Title,
		Description: input.Description,
		UserID:      userID,
	}

	if err := config.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در ذخیره سازی تسک !"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"task": task})
}

func GetTasks(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var tasks []models.Task
	if err := config.DB.Where("user_id = ?", userID).Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در واکشی تسک ها !"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tasks": tasks})
}

func GetTaskByID(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	id := c.Param("id")
	idUint, _ := strconv.ParseUint(id, 10, 64)
	var task models.Task

	if err := config.DB.Where("id = ? AND user_id = ?", idUint, userID).First(&task).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "تسک پیدا نشد یا متعلق به شما نیست !"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task": task})
}

func UpdateTask(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	id := c.Param("id")
	idUint, _ := strconv.ParseUint(id, 10, 64)

	var task models.Task
	if err := config.DB.Where("id = ? AND user_id = ?", idUint, userID).First(&task).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "تسک پیدا نشد یا متعلق به شما نیست !"})
		return
	}

	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task.Title = input.Title
	task.Description = input.Description

	if err := config.DB.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در ویرایش تسک !"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task": task})

}

func DeleteTask(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	id := c.Param("id")
	idUint, _ := strconv.ParseUint(id, 10, 64)

	var task models.Task
	if err := config.DB.Where("id = ? AND user_id = ?", idUint, userID).First(&task).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "تسک پیدا نشد یا متعلق به شما نیست !"})
		return
	}

	if err := config.DB.Delete(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در حذف تسک !"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "تسک با موفقیت حذف شد"})
}
