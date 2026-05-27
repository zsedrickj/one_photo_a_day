package routes

import (
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"

    "backend/handlers"
    "backend/middleware"
    "backend/config"
)

func Setup(r *gin.Engine, deps *handlers.Dependencies, cfg *config.Config) {
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:5173", "https://yourdomain.com", "http://localhost:4173"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        AllowCredentials: true,
    }))

    r.Static("/uploads", cfg.UploadDir)

    api := r.Group("/api")
    registerPublicRoutes(api, deps, cfg)
    registerAuthRoutes(api, deps, cfg)
}

// ─── Public (no auth needed) ──────────────────────────────────────────────────
func registerPublicRoutes(api *gin.RouterGroup, deps *handlers.Dependencies, cfg *config.Config) {
    api.POST("/register", handlers.Register(deps))
    api.POST("/login",    handlers.Login(deps))

    api.GET("/users/:username/followers", handlers.GetFollowers(deps))
    api.GET("/users/:username",           middleware.OptionalAuth(cfg), handlers.GetProfile(deps))
    api.GET("/feed",                      middleware.OptionalAuth(cfg), handlers.GetFeed(deps))
}

// ─── Protected (auth required) ────────────────────────────────────────────────
func registerAuthRoutes(api *gin.RouterGroup, deps *handlers.Dependencies, cfg *config.Config) {
    auth := api.Group("")
    auth.Use(middleware.AuthRequired(cfg))

    auth.POST("/posts",            handlers.CreatePost(deps))
    auth.POST("/posts/:id/react",  handlers.ReactToPost(deps))
    auth.POST("/users/:id/unfollow", handlers.Unfollow(deps))
}