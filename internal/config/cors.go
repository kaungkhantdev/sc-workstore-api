package config

import (
	"os"
	"time"

	"github.com/gin-contrib/cors"
	_ "github.com/joho/godotenv/autoload"
)

func GetCorsConfig() cors.Config {
	env := os.Getenv("APP_ENV")
	allowOrigin := os.Getenv("ALLOW_ORIGIN")

	var origins []string

	switch env {
	case "production":
		origins = []string{allowOrigin}
	case "staging":
		origins = []string{allowOrigin}
	default: // Development
		origins = []string{allowOrigin}
	}

	return cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
}
