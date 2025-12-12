// internal/model/base.go
package model

import (
	"time"

	"gorm.io/gorm"
)

// Base, tüm modeller için temel GORM alanlarını içerir.
type Base struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // JSON çıktısında gizlenir
}
