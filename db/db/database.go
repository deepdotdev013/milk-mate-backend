package db

import (
	"fmt"
	"log"

	"github.com/deepdotdev013/milk-mate-backend/configs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitDatabase initializes the database connection using GORM and returns the DB instance.
func InitDatabase(cfg *configs.Config) *gorm.DB {
	// Construct the database connection string using the configuration values.
	dbConnectionString := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
	)

	// Connect to the database using GORM with the PostgreSQL driver.
	db, err := gorm.Open(postgres.Open(dbConnectionString), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	fmt.Println("Database Connected Successfully :)")
	return db
}
