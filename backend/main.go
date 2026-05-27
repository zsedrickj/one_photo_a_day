package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"backend/config"
	"backend/database"
	"backend/handlers"
	"backend/repositories"
	"backend/routes" 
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

    database.Connect(cfg)
    db := database.DB

    userRepo   := repositories.NewUserRepository(db)
    postRepo   := repositories.NewPostRepository(db)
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
    routes.Setup(r, deps, cfg)   

    log.Printf("Backend running on :%s", cfg.Port)
    r.Run(":" + cfg.Port)
}