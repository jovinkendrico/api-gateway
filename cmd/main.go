package main

import (
	"log"
	"net/http"

	"api-gateway/internal/proxy"

	"github.com/gin-gonic/gin"
)

func main() {
	// Create Gin router
	r := gin.Default()

	// Add CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API Gateway routes
	api := r.Group("/api")
	{
		// Auth service routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", proxy.ProxyToAuthService)
			auth.POST("/login", proxy.ProxyToAuthService)
			auth.POST("/validate", proxy.ProxyToAuthService)
		}

		// Task service routes
		tasks := api.Group("/tasks")
		{
			tasks.GET("", proxy.ProxyToTaskService)
			tasks.POST("", proxy.ProxyToTaskService)
			tasks.PUT("/:id", proxy.ProxyToTaskService)
			tasks.DELETE("/:id", proxy.ProxyToTaskService)
		}
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "api-gateway",
			"status":  "ok",
		})
	})

	log.Println("API Gateway starting on :8080")
	r.Run(":8080")
} 