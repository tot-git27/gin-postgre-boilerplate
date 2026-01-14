package repository

import (
	"array-home-assessment/internal/model"
	"array-home-assessment/internal/observability"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {
	// Example: Seed admin user if not exists
	var count int64
	db.Model(&model.User{}).Where("email = ?", "admin@example.com").Count(&count)
	if count == 0 {
		admin := model.User{
			Name:  "Admin",
			Email: "admin@example.com",
		}
		if err := db.Create(&admin).Error; err != nil {
			observability.Error("Failed to seed admin user: %v", zap.Error(err))
		}
		observability.Info("Seeded admin user")
	}
}
