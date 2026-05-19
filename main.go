package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"gotask/config"
	"gotask/db"
	_ "gotask/docs"
	"gotask/middleware"
	"gotask/routes"
)

// @title GoTask API
// @version 1.0
// @description Task manager REST API built with Gin, GORM, MySQL, and JWT authentication.
// @BasePath /api/v1
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your JWT token as: Bearer <token>
func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("warning: could not load .env: %v", err)
	}

	cfg := config.Load()
	if cfg.JWTSecret == config.DefaultJWTSecret {
		log.Printf("warning: using default JWT secret; set JWT_SECRET in .env before sharing this API")
	}

	db.Connect(cfg)

	r := gin.New()
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.NewRateLimiter(10, 20).Middleware())

	routes.SetupRoutes(r)

	log.Printf("starting GoTask API on %s", cfg.Address())
	if err := r.Run(cfg.Address()); err != nil {
		log.Fatal("server failed to start: ", err)
	}
}
