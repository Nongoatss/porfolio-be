package controllers

import (
	"net/http"
	"portfolio-api/internal/models"
	"portfolio-api/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetGuestbookEntries fetches all guestbook messages
func GetGuestbookEntries(c *gin.Context) {
	var entries []models.GuestbookEntry
	if err := repository.DB.Order("created_at DESC").Find(&entries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch entries"})
		return
	}
	c.JSON(http.StatusOK, entries)
}

// CreateGuestbookEntry adds a new message
func CreateGuestbookEntry(c *gin.Context) {
	var entry models.GuestbookEntry
	if err := c.ShouldBindJSON(&entry); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	if entry.Name == "" {
		entry.Name = "Anonymous"
	}

	if err := repository.DB.Create(&entry).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save entry"})
		return
	}

	c.JSON(http.StatusCreated, entry)
}
