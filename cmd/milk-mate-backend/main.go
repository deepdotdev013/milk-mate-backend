package main

import (
	"github.com/deepdotdev013/milk-mate-backend/configs"
	"github.com/deepdotdev013/milk-mate-backend/db/db"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := configs.LoadConfig()

	// Connect to the database
	_ = db.InitDatabase(cfg)

	// Initialize Gin router
	router := gin.Default()

	router.Run(":" + cfg.DBPort)
}
