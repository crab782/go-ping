package models

import (
	"time"
)

// Settings 系统配置模型（单例模式）
type Settings struct {
	ID              uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	AutoScan        bool      `gorm:"default:true" json:"auto_scan"`
	ScanInterval    int       `gorm:"default:30" json:"scan_interval"`
	IPRange         string    `gorm:"default:'192.168.1.0/24'" json:"ip_range"`
	PingTimeout     int       `gorm:"default:1000" json:"ping_timeout"`
	Workers         int       `gorm:"default:50" json:"workers"`
	EnableAutoScan  bool      `gorm:"default:false" json:"enable_auto_scan"`
	AutoScanCron    string    `gorm:"default:''" json:"auto_scan_cron"`
	RetentionDays   int       `gorm:"default:30" json:"retention_days"`
	NotifyOffline   bool      `gorm:"default:false" json:"notify_offline"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名
func (Settings) TableName() string {
	return "settings"
}
