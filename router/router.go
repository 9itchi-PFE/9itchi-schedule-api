package router

import (
	"9itchi-schedule-api/handlers"
	"9itchi-schedule-api/services"

	"github.com/gin-gonic/gin"
)

func InitializeRouter(services *services.Services) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	initializeMiddlewares(r)
	initializeRoutes(r, services)

	return r
}

func initializeRoutes(r *gin.Engine, services *services.Services) {
	// Health endpoints
	r.GET("/", handlers.GetHealth)
	r.GET("/health", handlers.GetHealth)

	// admin endpoints
	adminGroup := r.Group("/")
	adminGroup.Use(AuthMiddleware(), RequireRole("admin"))
	{
		adminGroup.GET("/admin/schedules", handlers.ListTasks(services.Schedule))
		adminGroup.POST("/admin/scrapers/:source/run", handlers.RunScraper(services.Schedule))
	}

	// internal endpoints
	internalGroup := r.Group("/")
	internalGroup.Use(InternalAPIKeyMiddleware())
	{
		internalGroup.POST("/internal/schedules", handlers.CreateTask(services.Schedule))
		internalGroup.DELETE("/internal/schedules/:id", handlers.CancelTask(services.Schedule))
	}

	// Fallback
	r.NoRoute(handlers.NoRoute)
}
