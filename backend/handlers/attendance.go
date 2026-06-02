package handlers

import (
	"net/http"
	"time"

	"hr-system/database"
	"hr-system/models"

	"github.com/gin-gonic/gin"
)

type CheckInReq struct {
	LocationID *uint   `json:"location_id"`
	CheckType  string  `json:"check_type" binding:"required,oneof=in out"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Address    string  `json:"address"`
	Remark     string  `json:"remark"`
}

func CheckIn(c *gin.Context) {
	uid, _ := c.Get("userID")

	var req CheckInReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	today := time.Now().Format("2006-01-02")
	var count int64
	database.DB.Model(&models.CheckInRecord{}).
		Where("user_id = ? AND check_type = ? AND DATE(check_time) = ?", uid, req.CheckType, today).
		Count(&count)
	if count > 0 {
		label := map[string]string{"in": "签到", "out": "签退"}[req.CheckType]
		c.JSON(http.StatusConflict, gin.H{"error": "今日已完成" + label})
		return
	}

	now := time.Now()

	// 迟到判断：上班时间 9:15，超过即为迟到
	status := "normal"
	if req.CheckType == "in" {
		workStart := time.Date(now.Year(), now.Month(), now.Day(), 9, 15, 0, 0, time.Local)
		if now.After(workStart) {
			status = "late"
		}
	}

	// 早退判断：下班时间 18:00，提前即为早退
	if req.CheckType == "out" {
		workEnd := time.Date(now.Year(), now.Month(), now.Day(), 18, 0, 0, 0, time.Local)
		if now.Before(workEnd) {
			status = "early_leave"
		}
	}

	record := models.CheckInRecord{
		UserID:     uid.(uint),
		LocationID: req.LocationID,
		CheckType:  req.CheckType,
		CheckTime:  now,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		Address:    req.Address,
		Status:     status,
		Remark:     req.Remark,
	}

	if err := database.DB.Create(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "打卡失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": record, "message": "打卡成功"})
}

func ListAttendance(c *gin.Context) {
	role, _ := c.Get("role")
	uid, _ := c.Get("userID")

	var records []models.CheckInRecord
	query := database.DB.Preload("User").Preload("Location")

	if role.(models.Role) == models.RoleEmployee {
		query = query.Where("check_in_records.user_id = ?", uid)
	}
	if role.(models.Role) == models.RoleHRBP {
		var self models.User
		database.DB.First(&self, uid)
		if self.DepartmentID != nil {
			query = query.Joins("JOIN users ON users.id = check_in_records.user_id AND users.deleted_at IS NULL").
				Where("users.department_id = ?", *self.DepartmentID)
		}
	}

	if date := c.Query("date"); date != "" {
		query = query.Where("DATE(check_time) = ?", date)
	} else {
		query = query.Where("DATE(check_time) = ?", time.Now().Format("2006-01-02"))
	}

	if status := c.Query("status"); status != "" {
		query = query.Where("check_in_records.status = ?", status)
	}

	page, pageSize := getPageParams(c)
	var total int64
	query.Model(&models.CheckInRecord{}).Count(&total)
	query.Offset((page - 1) * pageSize).Limit(pageSize).
		Order("check_time desc").Find(&records)

	c.JSON(http.StatusOK, gin.H{"data": records, "total": total})
}

func GetAttendanceSummary(c *gin.Context) {
	role, _ := c.Get("role")
	uid, _ := c.Get("userID")
	today := time.Now().Format("2006-01-02")

	empQuery := database.DB.Model(&models.User{}).Where("status = 1 AND role = ?", models.RoleEmployee)
	if role.(models.Role) == models.RoleHRBP {
		var self models.User
		database.DB.First(&self, uid)
		if self.DepartmentID != nil {
			empQuery = empQuery.Where("department_id = ?", *self.DepartmentID)
		}
	}
	var totalEmployees int64
	empQuery.Count(&totalEmployees)

	checkQuery := database.DB.Model(&models.CheckInRecord{}).
		Where("check_type = 'in' AND DATE(check_time) = ?", today)
	if role.(models.Role) == models.RoleHRBP {
		var self models.User
		database.DB.First(&self, uid)
		if self.DepartmentID != nil {
			checkQuery = checkQuery.Joins("JOIN users ON users.id = check_in_records.user_id AND users.deleted_at IS NULL").
				Where("users.department_id = ?", *self.DepartmentID)
		}
	}
	var checkedIn int64
	checkQuery.Count(&checkedIn)

	lateQuery := database.DB.Model(&models.CheckInRecord{}).
		Where("check_type = 'in' AND DATE(check_time) = ? AND status = 'late'", today)
	if role.(models.Role) == models.RoleHRBP {
		var self models.User
		database.DB.First(&self, uid)
		if self.DepartmentID != nil {
			lateQuery = lateQuery.Joins("JOIN users ON users.id = check_in_records.user_id AND users.deleted_at IS NULL").
				Where("users.department_id = ?", *self.DepartmentID)
		}
	}
	var lateCount int64
	lateQuery.Count(&lateCount)

	unchecked := totalEmployees - checkedIn
	if unchecked < 0 {
		unchecked = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"total":      totalEmployees,
			"checked_in": checkedIn,
			"unchecked":  unchecked,
			"late":       lateCount,
		},
	})
}

func ListUncheckedEmployees(c *gin.Context) {
	role, _ := c.Get("role")
	uid, _ := c.Get("userID")
	today := time.Now().Format("2006-01-02")

	checkedInSubQuery := database.DB.Model(&models.CheckInRecord{}).
		Select("DISTINCT user_id").
		Where("check_type = 'in' AND DATE(check_time) = ?", today)

	query := database.DB.Where("status = 1 AND role = ?", models.RoleEmployee).
		Where("id NOT IN (?)", checkedInSubQuery)

	if role.(models.Role) == models.RoleHRBP {
		var self models.User
		database.DB.First(&self, uid)
		if self.DepartmentID != nil {
			query = query.Where("department_id = ?", *self.DepartmentID)
		}
	}

	var users []models.User
	query.Find(&users)

	c.JSON(http.StatusOK, gin.H{"data": users, "total": len(users)})
}

func CreateLocation(c *gin.Context) {
	var loc models.CheckInLocation
	if err := c.ShouldBindJSON(&loc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	uid, _ := c.Get("userID")
	loc.CreatedBy = uid.(uint)

	if err := database.DB.Create(&loc).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": loc, "message": "打卡地点创建成功"})
}

func ListLocations(c *gin.Context) {
	var locations []models.CheckInLocation
	database.DB.Where("is_active = ?", true).Order("created_at desc").Find(&locations)
	c.JSON(http.StatusOK, gin.H{"data": locations})
}

func DeleteLocation(c *gin.Context) {
	database.DB.Model(&models.CheckInLocation{}).
		Where("id = ?", c.Param("id")).Update("is_active", false)
	c.JSON(http.StatusOK, gin.H{"message": "已停用"})
}
