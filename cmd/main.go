package main

import (
	"fmt"
	"log"
	"os"

	"golang-api-project/config"
	"golang-api-project/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize database
	config.InitDatabase()
	defer config.CloseDatabase()

	// Create Gin router
	router := gin.Default()

	// Setup routes
	routes.SetupRoutes(router)

	// Get server port
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	serverAddress := fmt.Sprintf(":%s", port)
	log.Printf("🚀 Server running on http://localhost:%s", port)
	log.Printf("📚 API Documentation: http://localhost:%s/api/health", port)

	if err := router.Run(serverAddress); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
