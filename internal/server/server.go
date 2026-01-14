package server

import (
	"array-home-assessment/internal/middleware"
	"array-home-assessment/internal/routes"

	"github.com/gin-gonic/gin"
)

func NewServer() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()

	// Middlewares
	r.Use(gin.Recovery())         // Recover from panics
	r.Use(middleware.RequestID()) // Add Request ID
	r.Use(middleware.GinLogger()) // Structured logging
	r.Use(gin.Recovery())         // Recovery middleware

	routes.RegisterRoutes(r) //Routes

	return r
}
