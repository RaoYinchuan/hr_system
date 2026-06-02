package handlers

import (
	"net/http"

	"hr-system/services"

	"github.com/gin-gonic/gin"

	
)

func GetYuqueDoc(c *gin.Context) {
	var req struct {
		URL string `json:"url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供语雀文档URL"})
		return
	}

	result, err := services.GetDocByURL(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func BatchGetYuqueDocs(c *gin.Context) {
	var req struct {
		URLs []string `json:"urls" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供urls数组"})
		return
	}

	results := services.BatchGetDocs(req.URLs)
	c.JSON(http.StatusOK, gin.H{"data": results, "total": len(results)})
}

func GetYuqueToc(c *gin.Context) {
	namespace := c.Query("namespace")
	if namespace == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供namespace参数"})
		return
	}

	result, err := services.GetRepoToc(namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func TestYuqueConnection(c *gin.Context) {
	var req struct {
		URL string `json:"url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供一个语雀文档URL用于测试"})
		return
	}

	data, err := services.GetDocByURL(req.URL)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "连接失败",
			"message": err.Error(),
		})
		return
	}

	title := "未知"
	method := "api"
	if t, ok := data["title"].(string); ok && t != "" {
		title = t
	}
	if m, ok := data["method"].(string); ok {
		method = m
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "连接成功",
		"message": "成功获取文档: " + title,
		"title":   title,
		"method":  method,
	})
}

