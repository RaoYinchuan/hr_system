package handlers

import (
	"net/http"
	"strconv"
	"time"

	"hr-system/database"
	"hr-system/models"

	"github.com/gin-gonic/gin"
)

type PersonnelReq struct {
	UserID            uint   `json:"user_id" binding:"required"`
	PersonnelType     string `json:"personnel_type" binding:"required,oneof=resident project"`
	ContractStartDate string `json:"contract_start_date"`
	ContractEndDate   string `json:"contract_end_date"`
	CurrentProjectID  *uint  `json:"current_project_id"`
	EntryDate         string `json:"entry_date" binding:"required"`
	IDCard            string `json:"id_card"`
	Education         string `json:"education"`
	University        string `json:"university"`
	Major             string `json:"major"`
	BankAccount       string `json:"bank_account"`
	BankName          string `json:"bank_name"`
	EmergencyContact  string `json:"emergency_contact"`
	EmergencyPhone    string `json:"emergency_phone"`
	Address           string `json:"address"`
	Notes             string `json:"notes"`
}

func parseDatePtr(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}

func parseDate(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func CreatePersonnel(c *gin.Context) {
	var req PersonnelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数校验失败: " + err.Error()})
		return
	}

	if models.PersonnelType(req.PersonnelType) == models.PersonnelResident && req.ContractEndDate == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "常驻人员必须填写合同截止日期"})
		return
	}
	if models.PersonnelType(req.PersonnelType) == models.PersonnelProject && req.CurrentProjectID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "项目人员必须注明当前所在项目"})
		return
	}

	record := models.PersonnelRecord{
		UserID:            req.UserID,
		PersonnelType:     models.PersonnelType(req.PersonnelType),
		ContractStartDate: parseDatePtr(req.ContractStartDate),
		ContractEndDate:   parseDatePtr(req.ContractEndDate),
		CurrentProjectID:  req.CurrentProjectID,
		EntryDate:         parseDate(req.EntryDate),
		EmploymentStatus:  models.EmploymentActive,
		IDCard:            req.IDCard,
		Education:         req.Education,
		University:        req.University,
		Major:             req.Major,
		BankAccount:       req.BankAccount,
		BankName:          req.BankName,
		EmergencyContact:  req.EmergencyContact,
		EmergencyPhone:    req.EmergencyPhone,
		Address:           req.Address,
		Notes:             req.Notes,
	}

	if err := database.DB.Create(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建人员档案失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": record, "message": "人员档案创建成功"})
}

func ListPersonnel(c *gin.Context) {
	role, _ := c.Get("role")
	uid, _ := c.Get("userID")

	var records []models.PersonnelRecord
	query := database.DB.Preload("User").Preload("CurrentProject")

	if role.(models.Role) == models.RoleHRBP {
		var self models.User
		database.DB.First(&self, uid)
		if self.DepartmentID != nil {
			query = query.Joins("JOIN users ON users.id = personnel_records.user_id AND users.deleted_at IS NULL").
				Where("users.department_id = ?", *self.DepartmentID)
		}
	}

	if role.(models.Role) == models.RoleEmployee {
		query = query.Where("user_id = ?", uid)
	}

	if pt := c.Query("personnel_type"); pt != "" {
		query = query.Where("personnel_type = ?", pt)
	}
	if es := c.Query("employment_status"); es != "" {
		query = query.Where("employment_status = ?", es)
	}
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Joins("JOIN users ON users.id = personnel_records.user_id AND users.deleted_at IS NULL").
			Where("users.real_name LIKE ? OR users.employee_no LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	page, pageSize := getPageParams(c)
	var total int64
	query.Model(&models.PersonnelRecord{}).Count(&total)
	query.Offset((page - 1) * pageSize).Limit(pageSize).
		Order("personnel_records.created_at desc").Find(&records)

	c.JSON(http.StatusOK, gin.H{"data": records, "total": total, "page": page, "page_size": pageSize})
}

func GetPersonnel(c *gin.Context) {
	var record models.PersonnelRecord
	if err := database.DB.Preload("User").Preload("CurrentProject").
		First(&record, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "人员档案不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": record})
}

func UpdatePersonnel(c *gin.Context) {
	var record models.PersonnelRecord
	if err := database.DB.First(&record, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}

	var req PersonnelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	database.DB.Model(&record).Updates(map[string]interface{}{
		"personnel_type":      req.PersonnelType,
		"contract_start_date": parseDatePtr(req.ContractStartDate),
		"contract_end_date":   parseDatePtr(req.ContractEndDate),
		"current_project_id":  req.CurrentProjectID,
		"id_card":             req.IDCard,
		"education":           req.Education,
		"university":          req.University,
		"major":               req.Major,
		"bank_account":        req.BankAccount,
		"bank_name":           req.BankName,
		"emergency_contact":   req.EmergencyContact,
		"emergency_phone":     req.EmergencyPhone,
		"address":             req.Address,
		"notes":               req.Notes,
	})

	c.JSON(http.StatusOK, gin.H{"message": "人员档案已更新"})
}

func TerminatePersonnel(c *gin.Context) {
	var record models.PersonnelRecord
	if err := database.DB.First(&record, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}

	now := time.Now()
	database.DB.Model(&record).Updates(map[string]interface{}{
		"employment_status": models.EmploymentResigned,
		"leave_date":        now,
	})

	c.JSON(http.StatusOK, gin.H{"message": "离职手续已办理"})
}

func getPageParams(c *gin.Context) (int, int) {
	page := 1
	pageSize := 20
	if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(c.DefaultQuery("page_size", "20")); err == nil && ps > 0 && ps <= 100 {
		pageSize = ps
	}
	return page, pageSize
}
