package models

import (
	"time"
)

// PingResult Ping 结果记录模型
type PingResult struct {
	ID         uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	DeviceID   uint       `gorm:"index;not null" json:"device_id"`
	IP         string     `gorm:"not null" json:"ip"`
	Success    bool       `gorm:"index;not null" json:"success"`
	LatencyMs  *int       `gorm:"null" json:"latency_ms"`
	ErrorMessage *string  `gorm:"null" json:"error_message"`
	ScannedAt  time.Time  `gorm:"index;not null" json:"scanned_at"`
	CreatedAt  time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 指定表名
func (PingResult) TableName() string {
	return "ping_results"
}
