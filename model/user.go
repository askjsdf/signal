package model

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

type User struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt soft_delete.DeletedAt `gorm:"uniqueIndex:idx_username"`

	Username     string  `gorm:"username;not null;uniqueIndex:idx_username"`
	PasswordHash string  `gorm:"password_hash;not null"`
	IsAdmin      bool    `gorm:"is_admin;default:false"`
	WorkflowID   *string `gorm:"workflow_id"`
	Nickname     *string `gorm:"nickname"`
	Avatar       *string `gorm:"avatar"` // Base64 encoded image or URL
}
