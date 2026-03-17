package controllers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var reqCount map[string]int
var reqTime map[string]time.Time

func init() {
	reqCount = make(map[string]int)
	reqTime = make(map[string]time.Time)
}

type ContactMessage struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required,email"`
	Message string `json:"message" binding:"required"`
}

// SubmitContact accepts a message and rate limits to 3 per hour per IP.
func SubmitContact(c *gin.Context) {
	ip := c.ClientIP()
	now := time.Now()

	// Simple In-memory rate limiting implementation
	if lastTime, exists := reqTime[ip]; exists {
		if now.Sub(lastTime) > time.Hour {
			reqCount[ip] = 0 // reset
			reqTime[ip] = now
		}
	} else {
		reqTime[ip] = now
	}

	if reqCount[ip] >= 3 {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded. Try again later."})
		return
	}

	var msg ContactMessage
	if err := c.ShouldBindJSON(&msg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Increment rate limter
	reqCount[ip]++

	// Send notification via Discord Webhook
	discordWebhook := os.Getenv("DISCORD_WEBHOOK_URL")
	if discordWebhook != "" {
		message := fmt.Sprintf("📩 **New Contact from Portfolio**\n**Name:** %s\n**Email:** %s\n\n**Message:**\n%s", msg.Name, msg.Email, msg.Message)
		jsonPayload := fmt.Sprintf(`{"content": "%s"}`, strings.ReplaceAll(strings.ReplaceAll(message, "\n", "\\n"), `"`, `\"`))

		req, err := http.NewRequest("POST", discordWebhook, strings.NewReader(jsonPayload))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{Timeout: 10 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				log.Printf("❌ Failed to send Discord Webhook: %v\n", err)
			} else {
				defer resp.Body.Close()
				if resp.StatusCode == 200 || resp.StatusCode == 204 {
					log.Printf("✅ Discord Notification sent successfully from %s\n", msg.Name)
				} else {
					log.Printf("⚠️ Discord Webhook returned status: %s\n", resp.Status)
				}
			}
		} else {
			log.Printf("❌ Failed to create Discord request: %v\n", err)
		}
	} else {
		// Log it if Discord Webhook is not configured
		log.Printf("⚠️ DISCORD_WEBHOOK_URL missing! 📥 Contact Message from: %s (%s): %s\n", msg.Name, msg.Email, msg.Message)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Your message has been received successfully!"})
}
