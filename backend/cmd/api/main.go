package main

import (
	"log"
	"time"
	"os"

	"portfolio-api/internal/config"
	"portfolio-api/internal/routes"
	"portfolio-api/internal/repository"
	"portfolio-api/internal/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Initialize DB
	repository.ConnectDB()
	
	// Auto Migrate
	repository.DB.AutoMigrate(&models.Experience{}, &models.GuestbookEntry{})

	// Seed dummy data if needed
	var count int64
	repository.DB.Model(&models.Experience{}).Count(&count)
	if count == 0 {
		startDate1, _ := time.Parse("2006-01-02", "2023-05-01")
		endDate1, _ := time.Parse("2006-01-02", "2024-04-01")
		repository.DB.Create(&models.Experience{
			Title: "Software Engineering Intern",
			Company: "Tech Corp",
			Description: "Built full-stack web applications using React and Go. Reduced processing time by 20%.",
			StartDate: startDate1,
			EndDate: &endDate1,
		})
		
		startDate2, _ := time.Parse("2006-01-02", "2024-06-01")
		repository.DB.Create(&models.Experience{
			Title: "Junior Full-Stack Developer",
			Company: "Startup Inc",
			Description: "Led frontend architecture refactoring. Implemented rate limits and optimized API endpoints.",
			StartDate: startDate2,
			EndDate: nil,
		})
		log.Println("Seeded dummy Experience data")
	}

	// Initialize Gin app
	r := gin.Default()

	// Setup Routes
	routes.SetupRoutes(r)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("Server running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
