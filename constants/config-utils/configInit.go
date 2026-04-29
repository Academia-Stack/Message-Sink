package configutils

import (
	"log"

	"github.com/joho/godotenv"
)

// TODO: Initialize environment variables from .env file
// No need to call this function explicitly. It will be called automatically when the package is initialized.
func init() {
	log.Println("Initializing environment variables...")
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system env")
	}
}
