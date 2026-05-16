package main

import (
	"log"

	"auth-system/config"
	"auth-system/database"
	"auth-system/routes"
)

func main() {
	// 1. Load configuration from .env file
	config.LoadConfig()

	// 2. Connect to the database and perform auto-migration
	database.ConnectDB()

	// 3. Setup router and routes
	r := routes.SetupRouter()

	// 4. Start the server
	port := config.GetEnv("PORT", "8080")
	log.Printf("Server running on port %s", port)
	
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
