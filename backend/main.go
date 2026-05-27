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
	"backend/repositories"
	"backend/services"
	"backend/workers"
)

func main() {
	cfg := config.Load()

	if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
		log.Fatalf("Cannot create upload dir: %v", err)
	}
	if err := os.MkdirAll(cfg.ProcessedDir(), 0755); err != nil {
		log.Fatalf("Cannot create processed upload dir: %v", err)
	}
	log.Printf("Upload dir: %s", cfg.UploadDir)

	database.Connect(cfg)
	db := database.DB

	userRepo := repositories.NewUserRepository(db)
	postRepo := repositories.NewPostRepository(db)
	followRepo := repositories.NewFollowRepository(db)

	authSvc := services.NewAuthService(userRepo, followRepo, cfg)
	postSvc := services.NewPostService(postRepo, followRepo, workers.ImageQueue, cfg)
	userSvc := services.NewUserService(userRepo, postRepo, followRepo)

	deps := &handlers.Dependencies{
		Auth: authSvc,
		Post: postSvc,
		User: userSvc,
		Cfg:  cfg,
	}

	workers.StartCleanupWorker(postSvc)
	workers.StartImageWorker(cfg, postSvc)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "https://yourdomain.com", "http://localhost:4173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	r.Static("/uploads", cfg.UploadDir)

	api := r.Group("/api")
	{
		api.POST("/register", handlers.Register(deps))
		api.POST("/login", handlers.Login(deps))
		api.GET("/users/:username/followers", handlers.GetFollowers(deps))
		api.GET("/users/:username", middleware.OptionalAuth(cfg), handlers.GetProfile(deps))
		api.GET("/feed", middleware.OptionalAuth(cfg), handlers.GetFeed(deps))
	}

	auth := api.Group("")
	auth.Use(middleware.AuthRequired(cfg))
	{
		auth.POST("/posts", handlers.CreatePost(deps))
		auth.POST("/posts/:id/react", handlers.ReactToPost(deps))
		auth.POST("/users/:id/unfollow", handlers.Unfollow(deps))
	}

	log.Printf("Backend running on :%s", cfg.Port)
	r.Run(":" + cfg.Port)
}
