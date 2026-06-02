package handlers

import (
	"net/http"
	"strconv"
	"time"

	"hr-system/database"
	"hr-system/models"

	"github.com/gin-gonic/gin"
)

type LogReq struct {
	LogDate string `json:"log_date" binding:"required"`
	LogType string `json:"log_type" binding:"required,oneof=daily weekly"`
	Content string `json:"content" binding:"required"`
}

func SubmitLog(c *gin.Context) {
	uid, _ := c.Get("userID")

	var req LogReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	logDate := parseDate(req.LogDate)
	now := time.Now()

	var existing models.DailyLog
	result := database.DB.Where("user_id = ? AND log_date = ? AND log_type = ?",
		uid, logDate, req.LogType).First(&existing)

	if result.RowsAffected > 0 {
		existing.Content = req.Content
		existing.SubmittedAt = &now
		existing.IsSubmitted = true
		existing.ReviewStatus = "pending"
		database.DB.Save(&existing)
		c.JSON(http.StatusOK, gin.H{"data": existing, "message": "日志已更新"})
		return
	}

	entry := models.DailyLog{
		UserID:      uid.(uint),
		LogDate:     logDate,
		LogType:     models.LogType(req.LogType),
		Content:     req.Content,
		SubmittedAt: &now,
		IsSubmitted: true,
	}

	if err := database.DB.Create(&entry).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": entry, "message": "提交成功"})
}

func ListLogs(c *gin.Context) {
	role, _ := c.Get("role")
	uid, _ := c.Get("userID")

	var logs []models.DailyLog
	query := database.DB.Preload("User")

	if role.(models.Role) == models.RoleEmployee {
		query = query.Where("daily_logs.user_id = ?", uid)
	}
	if role.(models.Role) == models.RoleHRBP {
		var self models.User
		database.DB.First(&self, uid)
		if self.DepartmentID != nil {
			query = query.Joins("JOIN users ON users.id = daily_logs.user_id AND users.deleted_at IS NULL").
				Where("users.department_id = ?", *self.DepartmentID)
		}
	}

	if date := c.Query("date"); date != "" {
		query = query.Where("log_date = ?", date)
	}
	if logType := c.Query("log_type"); logType != "" {
		query = query.Where("log_type = ?", logType)
	}

	page, pageSize := getPageParams(c)
	var total int64
	query.Model(&models.DailyLog{}).Count(&total)
	query.Offset((page - 1) * pageSize).Limit(pageSize).
		Order("log_date desc").Find(&logs)

	c.JSON(http.StatusOK, gin.H{"data": logs, "total": total})
}

func ReviewLog(c *gin.Context) {
	var req struct {
		Status  string `json:"review_status" binding:"required,oneof=approved rejected"`
		Comment string `json:"review_comment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	reviewerID, _ := c.Get("userID")
	database.DB.Model(&models.DailyLog{}).Where("id = ?", c.Param("id")).
		Updates(map[string]interface{}{
			"review_status":  req.Status,
			"review_comment": req.Comment,
			"reviewer_id":    reviewerID,
		})

	c.JSON(http.StatusOK, gin.H{"message": "审核完成"})
}

func CheckDailySubmission(c *gin.Context) {
	date := c.DefaultQuery("date", time.Now().Format("2006-01-02"))

	var users []models.User
	database.DB.Where("status = 1 AND role = ?", models.RoleEmployee).Find(&users)

	results := make([]gin.H, 0, len(users))
	for _, u := range users {
		var log models.DailyLog
		found := database.DB.Where("user_id = ? AND DATE(log_date) = ? AND log_type = ? AND is_submitted = ?",
			u.ID, date, "daily", true).First(&log).RowsAffected > 0

		results = append(results, gin.H{
			"user_id":     u.ID,
			"real_name":   u.RealName,
			"employee_no": u.EmployeeNo,
			"submitted":   found,
		})
	}

	submitted := 0
	for _, r := range results {
		if r["submitted"].(bool) {
			submitted++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"date":          date,
		"total":         len(results),
		"submitted":     submitted,
		"not_submitted": len(results) - submitted,
		"details":       results,
	})
}

func GenerateMonthlyKPI(c *gin.Context) {
	month := c.Query("month")
	if month == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供月份参数，格式: 2024-01"})
		return
	}

	year, _ := strconv.Atoi(month[:4])
	mon, _ := strconv.Atoi(month[5:7])
	workDays := calcWorkDays(year, time.Month(mon))

	var users []models.User
	database.DB.Where("status = 1 AND role = ?", models.RoleEmployee).Find(&users)

	generated := 0
	for _, u := range users {
		var completedDays int64
		database.DB.Model(&models.DailyLog{}).
			Where("user_id = ? AND log_type = ? AND is_submitted = true AND DATE_FORMAT(log_date, '%Y-%m') = ?",
				u.ID, "daily", month).
			Count(&completedDays)

		rate := float64(completedDays) / float64(workDays) * 100
		if rate > 100 {
			rate = 100
		}

		var existing models.KPIRecord
		result := database.DB.Where("user_id = ? AND month = ?", u.ID, month).First(&existing)
		if result.RowsAffected > 0 {
			existing.LogCompletionDays = int(completedDays)
			existing.TotalWorkDays = workDays
			existing.LogCompletionRate = rate
			database.DB.Save(&existing)
		} else {
			database.DB.Create(&models.KPIRecord{
				UserID:            u.ID,
				Month:             month,
				LogCompletionDays: int(completedDays),
				TotalWorkDays:     workDays,
				LogCompletionRate: rate,
			})
		}
		generated++
	}

	c.JSON(http.StatusOK, gin.H{"message": "月度KPI生成完成", "month": month, "generated": generated})
}

func ListKPI(c *gin.Context) {
	role, _ := c.Get("role")
	uid, _ := c.Get("userID")

	var records []models.KPIRecord
	query := database.DB.Preload("User")

	if role.(models.Role) == models.RoleEmployee {
		query = query.Where("user_id = ?", uid)
	}
	if month := c.Query("month"); month != "" {
		query = query.Where("month = ?", month)
	}

	query.Order("month desc").Find(&records)
	c.JSON(http.StatusOK, gin.H{"data": records})
}

func calcWorkDays(year int, month time.Month) int {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
	last := first.AddDate(0, 1, -1)
	count := 0
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			count++
		}
	}
	return count
}
