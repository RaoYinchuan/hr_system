package handlers

import (
	"fmt"
	"net/http"
	"time"

	"hr-system/database"
	"hr-system/models"
	"hr-system/services"

	"github.com/gin-gonic/gin"
)

func BindDingUser(c *gin.Context) {
	var req struct {
		UserID     uint   `json:"user_id" binding:"required"`
		DingUserID string `json:"ding_user_id" binding:"required"`
		DingName   string `json:"ding_name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	var existing models.DingUserMapping
	if database.DB.Where("user_id = ?", req.UserID).First(&existing).RowsAffected > 0 {
		database.DB.Model(&existing).Updates(map[string]interface{}{
			"ding_user_id": req.DingUserID,
			"ding_name":    req.DingName,
		})
		c.JSON(http.StatusOK, gin.H{"message": "绑定已更新"})
		return
	}

	database.DB.Create(&models.DingUserMapping{
		UserID:     req.UserID,
		DingUserID: req.DingUserID,
		DingName:   req.DingName,
	})
	c.JSON(http.StatusOK, gin.H{"message": "绑定成功"})
}

func AutoBindDingUsers(c *gin.Context) {
	var users []models.User
	database.DB.Where("status = 1 AND role = ?", models.RoleEmployee).Find(&users)

	if len(users) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "没有需要绑定的员工", "bound": 0})
		return
	}

	type userPhone struct {
		UserID   uint
		RealName string
		Phone    string
	}
	var phoneList []string
	phoneToUser := make(map[string]userPhone)
	for _, u := range users {
		if u.Phone != "" {
			phoneList = append(phoneList, u.Phone)
			phoneToUser[u.Phone] = userPhone{UserID: u.ID, RealName: u.RealName, Phone: u.Phone}
		}
	}

	if len(phoneList) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "本地员工均未填写手机号"})
		return
	}

	dingResult, debugLogs, err := services.GetUserIdsByMobile(phoneList)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询钉钉用户失败: " + err.Error()})
		return
	}

	// 自动创建绑定
	bound := 0
	var details []gin.H
	for phone, dingUserID := range dingResult {
		if userInfo, ok := phoneToUser[phone]; ok {
			var existing models.DingUserMapping
			if database.DB.Where("user_id = ?", userInfo.UserID).First(&existing).RowsAffected > 0 {
				database.DB.Model(&existing).Updates(map[string]interface{}{
					"ding_user_id": dingUserID,
				})
			} else {
				database.DB.Create(&models.DingUserMapping{
					UserID:     userInfo.UserID,
					DingUserID: dingUserID,
				})
			}
			bound++
			details = append(details, gin.H{
				"local_name":  userInfo.RealName,
				"phone":       phone,
				"ding_userid": dingUserID,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      fmt.Sprintf("自动绑定成功，共绑定 %d 人", bound),
		"bound":        bound,
		"details":      details,
		"total_phones": len(phoneList),
		"debug_logs":   debugLogs,
	})
}

func ListDingBindings(c *gin.Context) {
	var mappings []models.DingUserMapping
	database.DB.Preload("User").Order("created_at desc").Find(&mappings)
	c.JSON(http.StatusOK, gin.H{"data": mappings})
}


func SyncDingAttendance(c *gin.Context) {
	var req struct {
		DateFrom string `json:"date_from" binding:"required"`
		DateTo   string `json:"date_to" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误，格式: 2026-06-01 00:00:00"})
		return
	}

	var mappings []models.DingUserMapping
	database.DB.Preload("User").Find(&mappings)

	if len(mappings) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请先绑定钉钉用户"})
		return
	}

	dingUserIDs := make([]string, len(mappings))
	dingToLocal := make(map[string]uint)
	for i, m := range mappings {
		dingUserIDs[i] = m.DingUserID
		dingToLocal[m.DingUserID] = m.UserID
	}

	// 拉取打卡记录明细
	records, err := services.GetAttendanceRecordList(dingUserIDs, req.DateFrom, req.DateTo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "拉取打卡记录失败: " + err.Error()})
		return
	}

	// 同步到本地数据库
	synced := syncToDatabase(records, dingToLocal)

	c.JSON(http.StatusOK, gin.H{
		"records": records,
		"message": "数据拉取成功",
		"synced":  synced,
		"count":   len(dingUserIDs),
	})
}

func QuickSync(c *gin.Context) {
	today := time.Now().Format("2006-01-02")
	workDateFrom := today + " 00:00:00"
	workDateTo := today + " 23:59:59"

	var mappings []models.DingUserMapping
	database.DB.Find(&mappings)

	if len(mappings) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请先绑定钉钉用户"})
		return
	}

	dingUserIDs := make([]string, len(mappings))
	dingToLocal := make(map[string]uint)
	for i, m := range mappings {
		dingUserIDs[i] = m.DingUserID
		dingToLocal[m.DingUserID] = m.UserID
	}

	records, err := services.GetAttendanceRecordList(dingUserIDs, workDateFrom, workDateTo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "拉取考勤记录失败: " + err.Error()})
		return
	}

	// 同步到本地数据库
	synced := syncToDatabase(records, dingToLocal)

	c.JSON(http.StatusOK, gin.H{
		"data":    records,
		"date":    today,
		"synced":  synced,
		"count":   len(dingUserIDs),
		"message": "考勤数据同步成功",
	})
}

func TestDingConnection(c *gin.Context) {
	_, err := services.GetOapiToken()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"status": "连接失败", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "连接成功", "message": "钉钉API连通正常"})
}

// syncToDatabase 将钉钉打卡记录同步到本地数据库
func syncToDatabase(dingData interface{}, dingToLocal map[string]uint) int {
	data, ok := dingData.(map[string]interface{})
	if !ok {
		return 0
	}

	recordList, ok := data["recordresult"].([]interface{})
	if !ok {
		return 0
	}

	synced := 0
	for _, item := range recordList {
		rec, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		dingUserID, _ := rec["userId"].(string)
		localUserID, exists := dingToLocal[dingUserID]
		if !exists {
			continue
		}

		// 解析时间戳（毫秒）
		checkTimeMs, _ := rec["userCheckTime"].(float64)
		checkTime := time.Unix(int64(checkTimeMs)/1000, 0)

		// 确定打卡类型
		checkType := "in"
		if ct, ok := rec["checkType"].(string); ok && ct == "OffDuty" {
			checkType = "out"
		}

		// 用HR系统自己的标准判断状态（上班9:00，下班18:00）
		status := "normal"
		if checkType == "in" {
			workStart := time.Date(checkTime.Year(), checkTime.Month(), checkTime.Day(), 9, 0, 0, 0, checkTime.Location())
			if checkTime.After(workStart) {
				status = "late"
			}
		}
		if checkType == "out" {
			workEnd := time.Date(checkTime.Year(), checkTime.Month(), checkTime.Day(), 18, 0, 0, 0, checkTime.Location())
			if checkTime.Before(workEnd) {
				status = "early_leave"
			}
		}

		// 地址
		address := ""
		if addr, ok := rec["userAddress"].(string); ok {
			address = addr
		}

		// 经纬度
		var lat, lng float64
		if v, ok := rec["userLatitude"].(float64); ok {
			lat = v
		}
		if v, ok := rec["userLongitude"].(float64); ok {
			lng = v
		}

		// 删除已有记录再重新写入（确保重新同步时状态正确）
		database.DB.Where("user_id = ? AND check_type = ? AND DATE(check_time) = ?",
			localUserID, checkType, checkTime.Format("2006-01-02")).
			Delete(&models.CheckInRecord{})

		// 写入本地数据库
		record := models.CheckInRecord{
			UserID:    localUserID,
			CheckType: checkType,
			CheckTime: checkTime,
			Latitude:  lat,
			Longitude: lng,
			Address:   address,
			Status:    status,
			Remark:    "钉钉同步",
		}

		database.DB.Create(&record)
		synced++
	}

	return synced
}
