package repository

import (
	"array-home-assessment/internal/config"
	"array-home-assessment/internal/observability"
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB(cfg *config.DBConfig) error {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC",
		cfg.Host, cfg.User, cfg.Password, cfg.Name, cfg.Port,
	)

	gormConfig := &gorm.Config{}
	if cfg.LogMode {
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to DB: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB from gorm: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxConn)
	sqlDB.SetMaxIdleConns(cfg.MaxConn / 2)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	// Ping to verify connection
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping DB: %w", err)
	}

	DB = db
	observability.Info("Database connected successfully")

	return nil
}

func InitDB() error {
	cfg := config.LoadDBConfig()

	if err := ConnectDB(cfg); err != nil {
		observability.Error("Failed to connect to DB: %v", zap.Error(err))
		return err
	}

	autoMigrate := os.Getenv("AUTO_MIGRATE")

	// Auto-migrate tables
	if autoMigrate == "true" {
		observability.Info("AUTO_MIGRATE is enabled, migrating database...")
		Migrate(DB)
	} else {
		observability.Info("AUTO_MIGRATE is disabled, skipping migration...")
		return nil
	}

	observability.Info("DB initialized, starting server...")
	return nil
}
