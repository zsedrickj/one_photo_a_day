package handlers

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"backend/services"

	"github.com/gin-gonic/gin"
)

func CreatePost(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")
		username := c.GetString("username")

		title := c.PostForm("title")
		if len(strings.Fields(title)) > 50 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot exceed 50 words"})
			return
		}

		isPublic := c.PostForm("is_public") != "false"

		file, err := c.FormFile("image")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "image is required"})
			return
		}

		tmpPath := filepath.Join(deps.Cfg.UploadDir, "tmp_"+file.Filename)
		if err := c.SaveUploadedFile(file, tmpPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save image"})
			return
		}

		outputFilename := username + "_" + strconv.FormatInt(time.Now().UnixMilli(), 10)

		result, err := deps.Post.CreatePost(services.CreatePostInput{
			UserID:         userID,
			Username:       username,
			Title:          title,
			IsPublic:       isPublic,
			TmpImagePath:   tmpPath,
			OutputFilename: outputFilename,
		})
		if err != nil {
			if err == services.ErrDailyLimit {
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "you can only post once per day"})
				return
			}
			if err == services.ErrMaxPosts {
				c.JSON(http.StatusForbidden, gin.H{"error": "maximum of 7 posts reached. wait for older posts to be removed."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "post created (processing image)",
			"post_id": result.PostID,
			"status":  "processing",
		})
	}
}

func ReactToPost(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")
		postID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post id"})
			return
		}

		var body struct {
			IsLike bool `json:"is_like"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		if err := deps.Post.React(userID, postID, body.IsLike); err != nil {
			if err == services.ErrNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
				return
			}
			if err == services.ErrSelfReact {
				c.JSON(http.StatusForbidden, gin.H{"error": "cannot react to your own post"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save reaction"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "reaction saved"})
	}
}

func GetFeed(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")

		posts, err := deps.Post.GetFeed(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, posts)
	}
}

func GetPost(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")
		postID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post id"})
			return
		}

		post, err := deps.Post.GetPost(postID, userID)
		if err != nil {
			if err == services.ErrNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, post)
	}
}
