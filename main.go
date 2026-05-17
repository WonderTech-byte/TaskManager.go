package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"gotask/config"
	"gotask/db"
	"gotask/middleware"
	"gotask/routes"
)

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
