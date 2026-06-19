package models

import (
	"time"
)

// ScanHistory 扫描历史模型
type ScanHistory struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	StartedAt   time.Time  `gorm:"index;not null" json:"started_at"`
	CompletedAt *time.Time `gorm:"null" json:"completed_at"`
	Status      string     `gorm:"index;default:'running'" json:"status"`
	IPRange     string     `gorm:"not null" json:"ip_range"`
	TotalIPs    int        `gorm:"default:0" json:"total_ips"`
	ScannedIPs  int        `gorm:"default:0" json:"scanned_ips"`
	FoundDevices int       `gorm:"default:0" json:"found_devices"`
	Progress    float64    `gorm:"default:0.0" json:"progress"`
	TriggeredBy string     `gorm:"default:'manual'" json:"triggered_by"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 指定表名
func (ScanHistory) TableName() string {
	return "scan_histories"
}
