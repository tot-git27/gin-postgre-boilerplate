package repository

import (
	"array-home-assessment/internal/model"
	"array-home-assessment/internal/observability"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AutoMigrate all models
func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&model.User{},
		// Add other models here: &model.Product{}, &model.Order{}, ...
	)
	if err != nil {
		observability.Error("Failed to migrate database: %v", zap.Error(err))
	}
	observability.Info("Database migration completed")
}
