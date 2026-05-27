package handlers

import (
	"net/http"

	"backend/services"

	"github.com/gin-gonic/gin"
)

func GetProfile(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")
		requesterID := c.GetInt("user_id")

		profile, err := deps.User.GetProfile(username, requesterID)
		if err != nil {
			if err == services.ErrNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, profile)
	}
}

func GetFollowers(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")

		followers, err := deps.User.GetFollowers(username)
		if err != nil {
			if err == services.ErrNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, followers)
	}
}
