package model

import (
	"time"
)

type DailyBrief struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	UserID uint   `gorm:"user_id;not null;default:0;uniqueIndex:idx_user_date" json:"user_id"`
	Date   string `gorm:"date;uniqueIndex:idx_user_date" json:"date"`
	Title       string  `gorm:"title" json:"title"`
	Summary     string  `gorm:"summary" json:"summary"`
	CoverImage  *string `gorm:"cover_image" json:"cover_image"`
	Tags        string  `gorm:"tags" json:"tags"`
	IntelCount  int     `gorm:"intel_count" json:"intel_count"`
	KeyMetric   string  `gorm:"key_metric" json:"key_metric"`
	HTMLContent string  `gorm:"html_content" json:"html_content"`
	ItemCount   int     `gorm:"item_count" json:"item_count"`
}
