package handlers

import (
	"net/http"

	"hr-system/database"
	"hr-system/models"

	"github.com/gin-gonic/gin"
)

func ListUsers(c *gin.Context) {
	var users []models.User
	query := database.DB.Preload("Department")

	if dept := c.Query("department_id"); dept != "" {
		query = query.Where("department_id = ?", dept)
	}
	if role := c.Query("role"); role != "" {
		query = query.Where("role = ?", role)
	}
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("real_name LIKE ? OR username LIKE ? OR employee_no LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	query.Order("created_at desc").Find(&users)
	c.JSON(http.StatusOK, gin.H{"data": users, "total": len(users)})
}

func UpdateUserRole(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Role string `json:"role" binding:"required,oneof=admin hrbp employee"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "角色参数无效"})
		return
	}

	if err := database.DB.Model(&models.User{}).Where("id = ?", id).Update("role", req.Role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "角色已更新"})
}

func UpdateUserStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status int8 `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	database.DB.Model(&models.User{}).Where("id = ?", id).Update("status", req.Status)
	c.JSON(http.StatusOK, gin.H{"message": "状态已更新"})
}

func AssignDepartment(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		DepartmentID uint `json:"department_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	database.DB.Model(&models.User{}).Where("id = ?", id).Update("department_id", req.DepartmentID)
	c.JSON(http.StatusOK, gin.H{"message": "部门分配成功"})
}
