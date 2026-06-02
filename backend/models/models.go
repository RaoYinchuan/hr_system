package models

import (
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleHRBP     Role = "hrbp"
	RoleEmployee Role = "employee"
)

type PersonnelType string

const (
	PersonnelResident PersonnelType = "resident"
	PersonnelProject  PersonnelType = "project"
)

type EmploymentStatus string

const (
	EmploymentActive    EmploymentStatus = "active"
	EmploymentProbation EmploymentStatus = "probation"
	EmploymentResigned  EmploymentStatus = "resigned"
)

type LogType string

const (
	LogTypeDaily  LogType = "daily"
	LogTypeWeekly LogType = "weekly"
)

type Department struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:100;not null" json:"name"`
	ParentID  uint           `gorm:"default:0" json:"parent_id"`
	ManagerID *uint          `json:"manager_id"`
	SortOrder int            `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Project struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:200;not null" json:"name"`
	Code        string         `gorm:"size:50;uniqueIndex" json:"code"`
	Status      string         `gorm:"size:20;default:active" json:"status"`
	StartDate   *time.Time     `json:"start_date"`
	EndDate     *time.Time     `json:"end_date"`
	Description string         `gorm:"type:text" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"size:50;uniqueIndex;not null" json:"username"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Email        string         `gorm:"size:100" json:"email"`
	Phone        string         `gorm:"size:20" json:"phone"`
	RealName     string         `gorm:"size:50;not null" json:"real_name"`
	EmployeeNo   string         `gorm:"size:50;uniqueIndex" json:"employee_no"`
	Role         Role           `gorm:"size:20;not null;default:employee" json:"role"`
	DepartmentID *uint          `json:"department_id"`
	Department   *Department    `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Avatar       string         `gorm:"size:255" json:"avatar"`
	Status       int8           `gorm:"default:1" json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type PersonnelRecord struct {
	ID                uint             `gorm:"primaryKey" json:"id"`
	UserID            uint             `gorm:"not null;index" json:"user_id"`
	User              User             `gorm:"foreignKey:UserID" json:"user,omitempty"`
	PersonnelType     PersonnelType    `gorm:"size:20;not null" json:"personnel_type"`
	ContractStartDate *time.Time       `json:"contract_start_date"`
	ContractEndDate   *time.Time       `json:"contract_end_date"`
	CurrentProjectID  *uint            `json:"current_project_id"`
	CurrentProject    *Project         `gorm:"foreignKey:CurrentProjectID" json:"current_project,omitempty"`
	EntryDate         time.Time        `gorm:"not null" json:"entry_date"`
	LeaveDate         *time.Time       `json:"leave_date"`
	EmploymentStatus  EmploymentStatus `gorm:"size:20;default:active" json:"employment_status"`
	IDCard            string           `gorm:"size:18" json:"id_card"`
	Education         string           `gorm:"size:50" json:"education"`
	University        string           `gorm:"size:100" json:"university"`
	Major             string           `gorm:"size:100" json:"major"`
	BankAccount       string           `gorm:"size:50" json:"bank_account"`
	BankName          string           `gorm:"size:100" json:"bank_name"`
	EmergencyContact  string           `gorm:"size:50" json:"emergency_contact"`
	EmergencyPhone    string           `gorm:"size:20" json:"emergency_phone"`
	Address           string           `gorm:"type:text" json:"address"`
	Notes             string           `gorm:"type:text" json:"notes"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

type CheckInLocation struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:200;not null" json:"name"`
	Address   string    `gorm:"size:500" json:"address"`
	Latitude  float64   `gorm:"type:decimal(10,7)" json:"latitude"`
	Longitude float64   `gorm:"type:decimal(10,7)" json:"longitude"`
	Radius    int       `gorm:"default:500" json:"radius"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedBy uint      `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CheckInRecord struct {
	ID         uint             `gorm:"primaryKey" json:"id"`
	UserID     uint             `gorm:"not null;index" json:"user_id"`
	User       User             `gorm:"foreignKey:UserID" json:"user,omitempty"`
	LocationID *uint            `json:"location_id"`
	Location   *CheckInLocation `gorm:"foreignKey:LocationID" json:"location,omitempty"`
	CheckType  string           `gorm:"size:10;not null" json:"check_type"`
	CheckTime  time.Time        `gorm:"not null" json:"check_time"`
	Latitude   float64          `gorm:"type:decimal(10,7)" json:"latitude"`
	Longitude  float64          `gorm:"type:decimal(10,7)" json:"longitude"`
	Address    string           `gorm:"size:500" json:"address"`
	Status     string           `gorm:"size:20;default:normal" json:"status"`
	Remark     string           `gorm:"size:500" json:"remark"`
	CreatedAt  time.Time        `json:"created_at"`
}

type DailyLog struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	UserID        uint       `gorm:"not null;index" json:"user_id"`
	User          User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	LogDate       time.Time  `gorm:"not null" json:"log_date"`
	LogType       LogType    `gorm:"size:10;not null" json:"log_type"`
	Content       string     `gorm:"type:text;not null" json:"content"`
	SubmittedAt   *time.Time `json:"submitted_at"`
	IsSubmitted   bool       `gorm:"default:false" json:"is_submitted"`
	ReviewerID    *uint      `json:"reviewer_id"`
	ReviewComment string     `gorm:"type:text" json:"review_comment"`
	ReviewStatus  string     `gorm:"size:20;default:pending" json:"review_status"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type KPIRecord struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	UserID            uint      `gorm:"not null;index" json:"user_id"`
	User              User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Month             string    `gorm:"size:7;not null" json:"month"`
	LogCompletionDays int       `gorm:"default:0" json:"log_completion_days"`
	TotalWorkDays     int       `gorm:"default:0" json:"total_work_days"`
	LogCompletionRate float64   `gorm:"type:decimal(5,2)" json:"log_completion_rate"`
	AttendanceScore   float64   `gorm:"type:decimal(5,2)" json:"attendance_score"`
	OverallScore      float64   `gorm:"type:decimal(5,2)" json:"overall_score"`
	Notes             string    `gorm:"type:text" json:"notes"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type DingUserMapping struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null;uniqueIndex" json:"user_id"`
	User       User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	DingUserID string    `gorm:"size:100;not null;index" json:"ding_user_id"`
	DingName   string    `gorm:"size:50" json:"ding_name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

