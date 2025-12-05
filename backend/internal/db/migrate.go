package db

import (
	"github.com/apiwatdev/go-rbac-playground/backend/internal/domain"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.User{},
		&domain.UserIdentity{},
	)
}
