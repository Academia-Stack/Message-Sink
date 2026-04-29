package constants

import (
	"fmt"
	_ "kafka-consumer/constants/config-utils" // for loading environment variables
	configutils "kafka-consumer/constants/config-utils"

	"os"
)

type DBConfig struct {
	Host     string
	Port     uint16
	User     string
	Password string
	DBName   string
	SSLMode  string
}

var DBConfigObj = DBConfig{
	Host:     os.Getenv("DB_HOST"),
	Port:     configutils.GetPort("DB_PORT"),
	User:     os.Getenv("DB_USER"),
	Password: os.Getenv("DB_PASSWORD"),
	DBName:   os.Getenv("DB_NAME"),
	SSLMode:  "disable", // or "require" for cloud
}

func GetPostgresDSN() string {
	cfg := DBConfigObj

	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.SSLMode,
	)
}
