package model

import (
	"time"
)

type ChatHistory struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`

	UserID   uint   `gorm:"user_id;not null;index" json:"user_id"`
	Message  string `gorm:"message;type:text" json:"message"`   // 用户消息
	Response string `gorm:"response;type:text" json:"response"` // AI 回复
}
