package controllers

import (
	"net/http"
	"portfolio-api/internal/models"
	"portfolio-api/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetExperiences fetches the timeline data
func GetExperiences(c *gin.Context) {
	var experiences []models.Experience
	if err := repository.DB.Order("start_date DESC").Find(&experiences).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch experiences"})
		return
	}
	c.JSON(http.StatusOK, experiences)
}
