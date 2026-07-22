package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/repository"
	"backend/internal/service"
	redisCache "backend/pkg/redis"
)

func main() {
	// 1. Load Konfigurasi Environment
	cfg := config.LoadConfig()

	// 2. Hubungkan ke Database PostgreSQL
	db, err := config.ConnectPostgres(cfg)
	if err != nil {
		log.Fatalf("❌ Server gagal berjalan: %v\nSilakan cek apakah PostgreSQL Anda sudah aktif!", err)
	}
	defer db.Close()

	// 3. Inisialisasi Repository, Service, Cache & Handler
	taskRepo := repository.NewTaskRepository(db)
	cache := redisCache.NewMemoryCache()
	taskService := service.NewTaskServiceWithCache(taskRepo, cache)
	taskHandler := handler.NewTaskHandler(taskService)

	// 4. Setup Router Gin
	router := gin.Default()

	// Middleware CORS
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 5. Register Endpoints REST API
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Task REST API is running",
			"status":  "ok",
		})
	})

	router.POST("/login", handler.GenerateToken)

	authenticated := router.Group("/")
	authenticated.Use(middleware.AuthMiddleware())
	{
		authenticated.POST("/tasks", taskHandler.CreateTask)
		authenticated.GET("/tasks", taskHandler.GetTasks)
		authenticated.GET("/tasks/:id", taskHandler.GetTaskByID)
		authenticated.PUT("/tasks/:id", taskHandler.UpdateTask)
		authenticated.DELETE("/tasks/:id", taskHandler.DeleteTask)
	}

	// 6. Jalankan Server HTTP
	log.Printf("🚀 Task REST API Server berjalan di http://localhost:%s\n", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
