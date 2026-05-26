package handlers

import (
	"net/http"

	"hr-system/database"
	"hr-system/models"

	"github.com/gin-gonic/gin"
)

func CreateProject(c *gin.Context) {
	var proj models.Project
	if err := c.ShouldBindJSON(&proj); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	database.DB.Create(&proj)
	c.JSON(http.StatusOK, gin.H{"data": proj})
}

func ListProjects(c *gin.Context) {
	var projects []models.Project
	query := database.DB
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	query.Order("created_at desc").Find(&projects)
	c.JSON(http.StatusOK, gin.H{"data": projects})
}

func UpdateProject(c *gin.Context) {
	var proj models.Project
	if err := database.DB.First(&proj, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "项目不存在"})
		return
	}
	c.ShouldBindJSON(&proj)
	database.DB.Save(&proj)
	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}