package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthCheck verifies the API is up and running
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "API is running natively",
	})
}
