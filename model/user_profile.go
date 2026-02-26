package model

import (
	"time"
)

type UserProfile struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	UserID    uint   `gorm:"user_id;not null;index" json:"user_id"`
	Version   string `gorm:"version;not null" json:"version"`            // 版本号如 "2025-01"
	IsCurrent bool   `gorm:"is_current;default:false" json:"is_current"` // 是否当前版本
	Content   string `gorm:"content;type:text" json:"content"`           // markdown 内容
}
