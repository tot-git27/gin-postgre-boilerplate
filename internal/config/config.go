package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	MaxConn  int
	LogMode  bool
}

func LoadDBConfig() *DBConfig {
	port, _ := strconv.Atoi(getEnv("DB_PORT", "5432"))
	maxConn, _ := strconv.Atoi(getEnv("DB_MAX_CONN", "10"))
	logMode, _ := strconv.ParseBool(getEnv("DB_LOG_MODE", "false"))

	return &DBConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     port,
		User:     getEnv("DB_USER", "user"),
		Password: getEnv("DB_PASSWORD", "password"),
		Name:     getEnv("DB_NAME", "database"),
		MaxConn:  maxConn,
		LogMode:  logMode,
	}
}

func LoadEnv() error {
	if err := godotenv.Load(); err != nil {
		return err
	}

	return nil
}

func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}
