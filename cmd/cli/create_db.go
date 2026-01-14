package main

import (
	"array-home-assessment/internal/config"
	"array-home-assessment/internal/observability"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func createDatabase() {

	cfg := config.LoadDBConfig()
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s port=%d sslmode=disable TimeZone=UTC",
		cfg.Host, cfg.User, cfg.Password, cfg.Port,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		observability.Error("Failed to connect to the database:", zap.Error(err))
	}
	defer db.Close()

	_, err = db.Exec(fmt.Sprintf("CREATE DATABASE %s", cfg.Name))
	if err != nil {
		observability.Info("Database already exists or error:", zap.Error(err))
		return
	}

	fmt.Println("Database created successfully")
}
