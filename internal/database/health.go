package database

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func CheckPostgres(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("PostgreSQL is unavailable: %w", err)
	}

	return nil
}
