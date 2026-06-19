package database

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"check-go-env/models"
)

// NewDatabase 创建数据库连接
// dbPath: 数据库文件路径
// 返回数据库连接和错误
func NewDatabase(dbPath string) (*gorm.DB, error) {
	// 确保数据库目录存在
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// 配置日志模式
	logLevel := logger.Warn

	// 根据环境变量判断是否为开发模式
	if os.Getenv("APP_ENV") == "development" {
		logLevel = logger.Info
	}

	// 打开数据库连接
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Second)

	// 启用外键约束（SQLite 默认禁用）
	// 执行 PRAGMA 命令启用外键
	if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	return db, nil
}

// InitDatabase 初始化数据库（迁移表结构 + 创建默认数据）
// db: 数据库连接
// 返回错误
func InitDatabase(db *gorm.DB) error {
	// 自动迁移所有模型
	err := db.AutoMigrate(
		&models.Device{},
		&models.User{},
		&models.PingResult{},
		&models.ScanHistory{},
		&models.AutoScanSchedule{},
		&models.Settings{},
	)
	if err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}

	// 初始化默认数据
	if err := initDefaultUser(db); err != nil {
		return fmt.Errorf("failed to init default user: %w", err)
	}

	if err := initDefaultSettings(db); err != nil {
		return fmt.Errorf("failed to init default settings: %w", err)
	}

	return nil
}

// initDefaultUser 初始化默认 admin 用户
func initDefaultUser(db *gorm.DB) error {
	// 检查是否已存在 admin 用户
	var count int64
	if err := db.Model(&models.User{}).Where("username = ?", "admin").Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check admin user: %w", err)
	}

	// 如果已存在，不创建
	if count > 0 {
		return nil
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// 创建 admin 用户
	adminUser := &models.User{
		Username: "admin",
		Password: string(hashedPassword),
		Email:    "admin@example.com",
		Role:     "admin",
		IsActive: true,
	}

	if err := db.Create(adminUser).Error; err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	return nil
}

// initDefaultSettings 初始化默认配置
func initDefaultSettings(db *gorm.DB) error {
	// 检查是否已存在配置（ID=1）
	var count int64
	if err := db.Model(&models.Settings{}).Where("id = ?", 1).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check settings: %w", err)
	}

	// 如果已存在，不创建
	if count > 0 {
		return nil
	}

	// 创建默认配置
	defaultSettings := &models.Settings{
		ID:             1,
		AutoScan:       true,
		ScanInterval:   30,
		IPRange:        "192.168.1.0/24",
		PingTimeout:    1000,
		Workers:        50,
		EnableAutoScan: false,
		AutoScanCron:   "",
		RetentionDays:  30,
		NotifyOffline:  false,
	}

	if err := db.Create(defaultSettings).Error; err != nil {
		return fmt.Errorf("failed to create default settings: %w", err)
	}

	return nil
}
