package main

import (
	"log"
	"time"

	"portfolio-api/internal/config"
	"portfolio-api/internal/models"
	"portfolio-api/internal/repository"
)

func main() {
	config.LoadConfig()
	repository.ConnectDB()

	// AutoMigrate to ensure table schema has latest columns
	repository.DB.AutoMigrate(&models.Experience{})

	// Clear existing dummy data
	repository.DB.Exec("DELETE FROM experiences")

	startDate, _ := time.Parse("2006-01-02", "2025-05-01")
	endDate, _ := time.Parse("2006-01-02", "2026-03-31")

	desc := `Full-Stack Development: Developed and maintained the Logistic Planning and Visualization System using React.js for the frontend and Node.js (TypeScript) with Express framework for the backend, backed by a MySQL database.
System Design & API: Designed and implemented RESTful APIs for CRUD operations, structuring the backend meticulously into Route, Controller, Service, and Validation layers. Secured API endpoints using JWT Bearer authentication.
Requirement Analysis: Analyzed System Requirement Documents under a Waterfall methodology to understand user needs, data inputs/outputs, and technical constraints.
Testing & Quality Assurance: Conducted comprehensive end-to-end testing, including API validation using Postman prior to frontend integration.
CI/CD & Version Control: Collaborated using GitLab for version control, managed feature branching, created Merge Requests (MR), and utilized automated CI/CD pipelines.
Best Practices & Communication: Applied clean code principles for readability. Communicated project progress and solutions in English.`

	repository.DB.Create(&models.Experience{
		Title:       "Frontend / Backend Developer (Internship)",
		Company:     "Tech Company",
		CompanyLogo: "https://via.placeholder.com/150",
		Description: desc,
		StartDate:   startDate,
		EndDate:     &endDate,
	})
	log.Println("Successfully updated DB with placeholder experience data")
}
