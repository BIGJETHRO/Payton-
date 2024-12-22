package main

import (
	"app/routes"
	"github.com/joho/godotenv"
	"app/models"
	"log"
)

func main() {
	// Load .env file
	_ = godotenv.Load()
err := models.LoadConfig()
if err != nil {
	log.Fatalf("Error loading configuration: %v", err)
}
	

	routes.Routes()

}
