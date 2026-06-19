package models

import (
	"time"
)

// Device 设备信息模型
type Device struct {
	ID        uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	IP        string     `gorm:"index;not null" json:"ip"`
	MAC       string     `gorm:"index;not null" json:"mac"`
	Hostname  string     `gorm:"null" json:"hostname"`
	Vendor    string     `gorm:"null" json:"vendor"`
	IsOnline  bool       `gorm:"index;default:false" json:"is_online"`
	FirstSeen time.Time  `gorm:"not null" json:"first_seen"`
	LastSeen  time.Time  `gorm:"index;not null" json:"last_seen"`
	Notes     string     `gorm:"default:''" json:"notes"`
	IsFavorite bool      `gorm:"default:false" json:"is_favorite"`
	LastLatency *int     `gorm:"null" json:"last_latency"`
	AvgLatency  *int     `gorm:"null" json:"avg_latency"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (Device) TableName() string {
	return "devices"
}

// DeviceFilter 设备查询过滤条件
type DeviceFilter struct {
	OnlineOnly  bool   `json:"online_only"`
	OfflineOnly bool   `json:"offline_only"`
	Vendor      string `json:"vendor"`
	Search      string `json:"search"`
	Page        int    `json:"page"`
	PageSize    int    `json:"page_size"`
	SortBy      string `json:"sort_by"`
	SortOrder   string `json:"sort_order"`
}
