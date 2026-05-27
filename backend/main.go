package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"backend/config"
	"backend/database"
	"backend/handlers"
	"backend/middleware"
	"backend/workers"
)

func main() {
    cfg := config.Load()

    // Ensure upload directories exist
    if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
        log.Fatalf("Cannot create upload dir: %v", err)
    }
    if err := os.MkdirAll(cfg.ProcessedDir(), 0755); err != nil {
        log.Fatalf("Cannot create processed upload dir: %v", err)
    }
    log.Printf("Upload dir: %s", cfg.UploadDir)

    // Connect database
    database.Connect(cfg)

    // Start background cleanup worker
    workers.StartCleanupWorker()

    // Setup Gin router
    r := gin.Default()

    // CORS — allow Svelte dev server
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:5173", "https://yourdomain.com"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        AllowCredentials: true,
    }))

    // Serve uploaded files
    r.Static("/uploads", cfg.UploadDir)

    // Public routes
    api := r.Group("/api")
    {
        api.POST("/register", handlers.Register(cfg))
        api.POST("/login", handlers.Login(cfg))
        api.GET("/users/:username/followers", handlers.GetFollowers())
        api.GET("/users/:username", middleware.OptionalAuth(cfg), handlers.GetProfile())
        api.GET("/feed", middleware.OptionalAuth(cfg), handlers.GetFeed())
    }

    // Protected routes
    auth := api.Group("")
    auth.Use(middleware.AuthRequired(cfg))
    {
        auth.POST("/posts", handlers.CreatePost(cfg))
        auth.POST("/posts/:id/react", handlers.ReactToPost())
        auth.POST("/users/:id/unfollow", handlers.Unfollow())
    }

    

    log.Printf("Backend running on :%s", cfg.Port)
    workers.StartImageWorker(cfg)
    r.Run(":" + cfg.Port)
}