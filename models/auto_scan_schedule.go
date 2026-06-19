package models

import (
	"time"
)

type AutoScanSchedule struct {
	ID              uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name            string     `gorm:"not null" json:"name"`
	IsActive        bool       `gorm:"not null;default:true;index" json:"is_active"`
	IPRange         string     `gorm:"not null" json:"ip_range"`
	CronExpression  *string    `gorm:"" json:"cron_expression"`
	IntervalSeconds *int       `gorm:"" json:"interval_seconds"`
	LastRunAt       *time.Time `gorm:"" json:"last_run_at"`
	NextRunAt       *time.Time `gorm:"index" json:"next_run_at"`
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (AutoScanSchedule) TableName() string {
	return "auto_scan_schedules"
}
