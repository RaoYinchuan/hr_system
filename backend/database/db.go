package database

import (
	"fmt"
	"log"

	"hr-system/config"
	"hr-system/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	sqlDB, _ := DB.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	log.Println("数据库连接成功")
}

func Migrate() {
	err := DB.AutoMigrate(
		&models.Department{},
		&models.Project{},
		&models.User{},
		&models.PersonnelRecord{},
		&models.CheckInLocation{},
		&models.CheckInRecord{},
		&models.DailyLog{},
		&models.KPIRecord{},
		&models.DingUserMapping{},
	)
	if err != nil {
		log.Fatal("数据库迁移失败:", err)
	}
	log.Println("数据库迁移完成")
}

func Seed() {
	var count int64
	DB.Model(&models.User{}).Where("username = ?", "001").Count(&count)
	if count > 0 {
		log.Println("管理员账号已存在，跳过初始化")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("密码加密失败:", err)
	}

	admin := models.User{
		Username:     "001",
		PasswordHash: string(hash),
		RealName:     "系统管理员",
		Phone:        "13800000000",
		Email:        "admin@company.com",
		EmployeeNo:   "001",
		Role:         models.RoleAdmin,
		Status:       1,
	}

	if err := DB.Create(&admin).Error; err != nil {
		log.Fatal("创建管理员账号失败:", err)
	}

	log.Println("默认管理员账号创建成功 (工号: 001, 密码: 123456)")
}
