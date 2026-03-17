package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type GitHubLanguage map[string]int

// GetGitHubStats fetches top languages directly from GitHub API
func GetGitHubStats(c *gin.Context) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "GitHub token not configured"})
		return
	}

	// For MVP, we will perform a simple API request to get user info/repos.
	// You should cache this in production to avoid rate limits, using go-cache or redis.
	req, err := http.NewRequest("GET", "https://api.github.com/user/repos?per_page=100", nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch from GitHub"})
		return
	}
	defer resp.Body.Close()

	var repos []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode repos response"})
		return
	}

	// Fetch user profile stats (followers, following)
	userReq, err := http.NewRequest("GET", "https://api.github.com/user", nil)
	if err == nil {
		userReq.Header.Set("Authorization", "Bearer "+token)
		if userResp, err := client.Do(userReq); err == nil && userResp.StatusCode == http.StatusOK {
			defer userResp.Body.Close()
			var user map[string]interface{}
			json.NewDecoder(userResp.Body).Decode(&user)
			
			// Extract user data
			followers := 0
			following := 0
			if f, ok := user["followers"].(float64); ok { followers = int(f) }
			if f, ok := user["following"].(float64); ok { following = int(f) }

			// Aggregate repo data
			languages := make(GitHubLanguage)
			totalStars := 0
			totalForks := 0
			
			for _, repo := range repos {
				// Languages
				if repo["language"] != nil {
					lang := repo["language"].(string)
					// Handle edgecase when language is null
					if lang != "" {
						languages[lang]++
					}
				}
				// Stars & Forks
				if stars, ok := repo["stargazers_count"].(float64); ok {
					totalStars += int(stars)
				}
				if forks, ok := repo["forks_count"].(float64); ok {
					totalForks += int(forks)
				}
			}

			// GraphQL Query for Contributions
			query := map[string]string{
				"query": `query {
				  user(login: "` + user["login"].(string) + `") {
				    contributionsCollection {
				      contributionCalendar {
				        totalContributions
				        weeks {
				          contributionDays {
				            contributionCount
				            date
				          }
				        }
				      }
				    }
				  }
				}`,
			}
			queryBody, _ := json.Marshal(query)
			
			gqlReq, _ := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewBuffer(queryBody))
			gqlReq.Header.Set("Authorization", "Bearer "+token)
			gqlReq.Header.Set("Content-Type", "application/json")
			
			var contributions interface{}
			if gqlResp, err := client.Do(gqlReq); err == nil && gqlResp.StatusCode == http.StatusOK {
				defer gqlResp.Body.Close()
				var gqlData map[string]interface{}
				json.NewDecoder(gqlResp.Body).Decode(&gqlData)
				
				// Safely extract the calendar data
				if data, ok := gqlData["data"].(map[string]interface{}); ok {
					if userNode, ok := data["user"].(map[string]interface{}); userNode != nil && ok {
						if collection, ok := userNode["contributionsCollection"].(map[string]interface{}); ok {
							contributions = collection["contributionCalendar"]
						}
					}
				}
			}

			c.JSON(http.StatusOK, gin.H{
				"repoCount": len(repos),
				"languages": languages,
				"totalStars": totalStars,
				"totalForks": totalForks,
				"followers": followers,
				"following": following,
				"username": user["login"],
				"avatarUrl": user["avatar_url"],
				"contributions": contributions,
			})
			return
		}
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch full GitHub stats"})
}
