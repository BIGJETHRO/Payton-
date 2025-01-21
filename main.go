package main

import (
	"app/models"
	"app/paystack"
	"app/routes"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	_ = godotenv.Load()
	err := models.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	err = paystack.InitPaystackClient()
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	routes.Routes()

}
