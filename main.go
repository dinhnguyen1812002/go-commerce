package main

import (
	"log"
	"os"

	"ecommerce/config"
	"ecommerce/models"
	"ecommerce/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Connect to database
	config.ConnectDB()

	// Run migrations
	models.Migrate()

	// Setup Gin
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Set template functions before loading templates
	r.SetFuncMap(routes.GetTemplateFunctions())

	// Load HTML templates
	log.Println("Loading HTML templates...")
	r.LoadHTMLGlob("templates/**/*")
	log.Println("Templates loaded successfully")

	// Setup routes
	routes.SetupRoutes(r)

	// Static files
	r.Static("/static", "./static")
	r.Static("/uploads", "./uploads")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run("0.0.0.0:" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
