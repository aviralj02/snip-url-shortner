package models

import (
	"time"

	"gorm.io/gorm"
)

type URL struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint           `gorm:"not null;default:0;index" json:"user_id"`
	Original  string         `gorm:"type:text;not null" json:"original"`
	Short     string         `gorm:"uniqueIndex;size:20;not null" json:"short"`
	Clicks    int64          `gorm:"default:0" json:"clicks"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
