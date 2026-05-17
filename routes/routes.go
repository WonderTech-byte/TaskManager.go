package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gotask/handlers"
	"gotask/middleware"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	api := r.Group("/api/v1")

	auth := api.Group("/auth")
	{
		auth.POST("/register", handlers.RegisterUser)
		auth.POST("/login", handlers.LoginUser)
		auth.POST("/refresh", handlers.RefreshToken)
	}

	tasks := api.Group("/tasks")
	tasks.Use(middleware.RequireAuth)
	{
		tasks.GET("", handlers.GetTasks)
		tasks.POST("", handlers.CreateTask)
		tasks.GET("/:id", handlers.GetTask)
		tasks.PUT("/:id", handlers.UpdateTask)
		tasks.PATCH("/:id", handlers.PatchTask)
		tasks.DELETE("/:id", handlers.DeleteTask)
	}
}
