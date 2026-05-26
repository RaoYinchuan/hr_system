package handlers

import (
	"net/http"

	"hr-system/database"
	"hr-system/models"

	"github.com/gin-gonic/gin"
)

func CreateDepartment(c *gin.Context) {
	var dept models.Department
	if err := c.ShouldBindJSON(&dept); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	database.DB.Create(&dept)
	c.JSON(http.StatusOK, gin.H{"data": dept})
}

func ListDepartments(c *gin.Context) {
	var depts []models.Department
	database.DB.Order("sort_order, id").Find(&depts)
	c.JSON(http.StatusOK, gin.H{"data": depts})
}

func UpdateDepartment(c *gin.Context) {
	var dept models.Department
	if err := database.DB.First(&dept, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "部门不存在"})
		return
	}
	c.ShouldBindJSON(&dept)
	database.DB.Save(&dept)
	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

func DeleteDepartment(c *gin.Context) {
	database.DB.Delete(&models.Department{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}
