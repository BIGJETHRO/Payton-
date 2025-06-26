package main

import (
	"app/models"
	"app/paystack"
	"app/routes"
	"app/safehaven" // Import the safehaven package
	"log"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	_ = godotenv.Load() // Loads environment variables from .env file

	// Load existing configurations (e.g., for models)
	err := models.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading general configuration: %v", err)
	}

	// Initialize Paystack client
	err = paystack.InitPaystackClient()
	if err != nil {
		log.Fatalf("Error initializing Paystack client: %v", err)
	}

	// Load SafeHaven specific configurations
	err = safehaven.LoadSafeHavenConfig()
	if err != nil {
		log.Fatalf("Error loading SafeHaven configuration: %v", err)
	}

	routes.Routes()
}
