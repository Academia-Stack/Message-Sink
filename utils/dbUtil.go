package utils

import (
	"log"

	"kafka-consumer/constants"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := constants.GetPostgresDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	DB = db.Debug() // Enable detailed logging for GORM
	log.Println("Database connected")
}
