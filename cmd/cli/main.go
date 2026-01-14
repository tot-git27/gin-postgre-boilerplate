package main

import (
	"array-home-assessment/internal/observability"
	"array-home-assessment/internal/repository"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: array <command>")
		os.Exit(1)
	}

	if err := godotenv.Load(); err != nil {
		observability.Error("No .env file found")
	}

	switch os.Args[1] {
	case "migrate":
		repository.Migrate(repository.DB)
	case "seed":
		repository.Seed(repository.DB)
	case "create-db":
		createDatabase()
	default:
		fmt.Println("Unknown command")
	}
}
