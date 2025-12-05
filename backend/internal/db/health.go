package db

import (
	"context"
	"database/sql"

	"gorm.io/gorm"
)

type HealthCheck interface {
	HealthCheck(ctx context.Context) error
}

type GormHealthCheck struct {
	sqlDB *sql.DB
}

func NewGormHealthCheck(db *gorm.DB) (HealthCheck, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	return &GormHealthCheck{sqlDB: sqlDB}, nil
}

func (h *GormHealthCheck) HealthCheck(ctx context.Context) error {
	return h.sqlDB.PingContext(ctx)
}
