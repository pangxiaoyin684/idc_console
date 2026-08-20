package repository

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"idc_console/internal/config"
	"idc_console/internal/model"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	var err error
	for i := 0; i < 10; i++ {
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err == nil {
			break
		}
		log.Printf("Waiting for database connection... (%d/10): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Printf("Warning: Failed to connect to MySQL database (%v). App will run in memory fallback mode.", err)
		return nil
	}

	sqlDB, _ := DB.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 自动迁移全量数据表
	err = DB.AutoMigrate(
		&model.User{},
		&model.Customer{},
		&model.Region{},
		&model.NodeGroup{},
		&model.Node{},
		&model.Subnet{},
		&model.IPGroup{},
		&model.IPPool{},
		&model.OSGroup{},
		&model.OSTemplate{},
		&model.ISONodeSync{},
		&model.Plan{},
		&model.VirtualMachine{},
		&model.VMDisk{},
		&model.VMSnapshot{},
		&model.SecurityGroup{},
		&model.SecurityGroupRule{},
		&model.SystemConfig{},
		&model.AuditLog{},
		&model.UserOperationLog{},
		&model.TaskLog{},
		&model.DBBackup{},
	)

	// 检查并自动初始化核心初始数据 (如果表为空)
	seedInitialData(DB)

	return DB
}

func seedInitialData(db *gorm.DB) {
	var userCount int64
	db.Model(&model.User{}).Count(&userCount)
	if userCount == 0 {
		adminUser := model.User{
			UUID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Username:     "admin",
			PasswordHash: "$2a$10$gO6s46J5O1k7H2oD8y.bCeZ7vj/T3eX.3uXw8rG1N3vPz7xL.o4KG", // Admin@123456
			RealName:     "系统超级管理员",
			Email:        "admin@example.idc",
			Role:         "admin",
			Status:       1,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		db.Create(&adminUser)
	}

	var regionCount int64
	db.Model(&model.Region{}).Count(&regionCount)
	if regionCount == 0 {
		regions := []model.Region{
			{Code: "CN-HZ-01", Name: "华东一区 (杭州机房)", CountryCode: "CN", City: "杭州", Status: 1, SortOrder: 1, CreatedAt: time.Now(), UpdatedAt: time.Now()},
			{Code: "CN-SH-01", Name: "华东二区 (上海张江)", CountryCode: "CN", City: "上海", Status: 1, SortOrder: 2, CreatedAt: time.Now(), UpdatedAt: time.Now()},
			{Code: "HK-KW-01", Name: "亚太一区 (中国香港九龙)", CountryCode: "HK", City: "香港", Status: 1, SortOrder: 3, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		}
		db.Create(&regions)
	}

	var osGroupCount int64
	db.Model(&model.OSGroup{}).Count(&osGroupCount)
	if osGroupCount == 0 {
		osGroups := []model.OSGroup{
			{Name: "Ubuntu", IconSVG: "ubuntu", SortOrder: 1},
			{Name: "Debian", IconSVG: "debian", SortOrder: 2},
			{Name: "Rocky Linux", IconSVG: "rocky", SortOrder: 3},
			{Name: "AlmaLinux", IconSVG: "almalinux", SortOrder: 4},
			{Name: "CentOS", IconSVG: "centos", SortOrder: 5},
			{Name: "Windows Server", IconSVG: "windows", SortOrder: 6},
		}
		db.Create(&osGroups)
	}
}
