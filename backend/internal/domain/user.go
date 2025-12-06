package domain

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`

	Email               string `gorm:"size:255;uniqueIndex; not null"`
	PasswordHash        string `gorm:"size:255; not null"`
	Name                string `gorm:"size:255; not null"`
	PictureURL          string `gorm:"size:512; not null"`
	Role                string `gorm:"size:32;not null;default:'member'"`
	RefreshTokenVersion uint   `gorm:"not null;default:1"`
	LastLoginAt         *time.Time
}

type UserIdentity struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	UserID     uint   `gorm:"index;not null"`
	User       User   `gorm:"foreignKey:UserID;references:ID"`
	Provider   string `gorm:"size:32;not null;index:idx_provider_sub,unique"`
	ProviderID string `gorm:"size:128;not null;index:idx_provider_sub,unique"`
}
