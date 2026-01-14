package main

import (
	"array-home-assessment/internal/cache"
	"array-home-assessment/internal/config"
	_ "array-home-assessment/internal/docs" // must import generated docs
	"array-home-assessment/internal/observability"
	"array-home-assessment/internal/repository"
	"array-home-assessment/internal/server"

	"go.uber.org/zap"
)

func initialize() error {
	if err := config.LoadEnv(); err != nil {
		return err
	}

	if err := observability.InitLogger(); err != nil {
		return err
	}

	if err := repository.InitDB(); err != nil {
		return err
	}

	if err := cache.InitRedis(); err != nil {
		return err
	}

	return nil
}

func main() {
	initialize()

	r := server.NewServer()
	if err := r.Run(":8080"); err != nil {
		observability.Error("Failed to start server: %v", zap.Error(err))
	}
}
