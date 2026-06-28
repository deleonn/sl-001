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
	"time"

	"backend/docs"
	_ "backend/docs"
	"backend/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	limitergin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	"github.com/ulule/limiter/v3/drivers/store/memory"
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
	r.MaxMultipartMemory = 8 << 20 // 8 MB

	// CORS middleware — allow development origins, restrict in production
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	// Security headers middleware
	r.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Next()
	})

	// Rate limiting on the calculate endpoint
	rate, err := limiter.NewRateFromFormatted("50-R1-m")
	if err != nil {
		log.Fatalf("Failed to create rate limiter: %v", err)
	}
	store := memory.NewStore()
	limiterInstance := limiter.New(store, rate)
	rateMiddleware := limitergin.NewMiddleware(limiterInstance)

	// Health check endpoint
	r.GET("/api/v1/health", handler.HealthHandler)

	// Calculator endpoints
	v1 := r.Group("/api/v1")
	{
		v1.POST("/calculate", rateMiddleware, handler.CalculateHandler)
	}

	// Swagger docs — only in non-production environments
	if os.Getenv("APP_ENV") != "production" {
		docs.SwaggerInfo.BasePath = "/api/v1"
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/swagger/doc.json")))
	}

	addr := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Starting calculator API server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
