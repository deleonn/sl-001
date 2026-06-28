// Package main is the entry point for the calculator API server.
//
// @title	Calculator API
// @version	1.0
// @description	A REST API for performing basic and advanced arithmetic operations.
// @host	localhost:8080
// @BasePath	/api/v1
package main

import (
	"fmt"
	"log"
	"os"

	"backend/docs"
	_ "backend/docs"
	"backend/internal/handler"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// Set Gin to release mode in production
	if os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Health check endpoint
	r.GET("/api/v1/health", handler.HealthHandler)

	// Calculator endpoints
	v1 := r.Group("/api/v1")
	{
		v1.POST("/calculate", handler.CalculateHandler)
	}

	// Swagger docs
	docs.SwaggerInfo.BasePath = "/api/v1"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/swagger/doc.json")))

	addr := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Starting calculator API server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
