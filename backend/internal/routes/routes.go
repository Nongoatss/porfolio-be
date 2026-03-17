package routes

import (
	"portfolio-api/internal/controllers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures the API routes for the application
func SetupRoutes(r *gin.Engine) {
	// CORS Middleware
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
	}))
	
	api := r.Group("/api/v1")
	{
		// Health check
		api.GET("/health", controllers.HealthCheck)

		// Timeline & Experience
		api.GET("/experiences", controllers.GetExperiences)

		// GitHub Stats
		api.GET("/github/stats", controllers.GetGitHubStats)

		// Contact Form
		api.POST("/contact", controllers.SubmitContact)

		// Guestbook
		api.GET("/guestbook", controllers.GetGuestbookEntries)
		api.POST("/guestbook", controllers.CreateGuestbookEntry)
	}
}
