package main

import (
	"time"

	"projects/config"
	"projects/internal/cache"
	"projects/internal/handler"
	"projects/internal/middleware"
	"projects/internal/models"
	"projects/internal/repository"
	"projects/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// init
	config.InitDB()
	config.InitRedis()

	// auto-migrate (opsional, sesuaikan ENUM di DB native Anda)
	_ = config.DB.AutoMigrate(&models.User{}, &models.Project{}, &models.Task{})

	// wiring
	repo := repository.NewProjectRepository(config.DB)
	redisCache := cache.NewRedisCache(config.Redis, 5*time.Minute) // TTL 5 menit
	svc := service.NewProjectService(repo, redisCache)
	h := handler.NewProjectHandler(svc, repo)

	// router
	r := gin.Default()
	api := r.Group("/api", middleware.AuthRequired())
	{
		api.GET("/projects/:project_id", h.GetProjectDetail) // detail + cache
		api.GET("/projects", h.ListProjects)                 // list + filter/pagination

	}

	r.Run(":8080")
}
