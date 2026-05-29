package handlers

import (
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"backend/services"

	"github.com/gin-gonic/gin"
)

var (
	emailRegex    = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)
)

func Register(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := strings.TrimSpace(c.PostForm("username"))
		email := strings.TrimSpace(c.PostForm("email"))
		password := c.PostForm("password")
		timezone := services.NormalizeTimezone(strings.TrimSpace(c.PostForm("timezone")))

		if username == "" || email == "" || password == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "username, email, and password are required"})
			return
		}
		if !usernameRegex.MatchString(username) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "username must be 3–30 characters and contain only letters, numbers, or underscores"})
			return
		}
		if !emailRegex.MatchString(email) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid email address"})
			return
		}
		if len(password) < 8 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "password must be at least 8 characters"})
			return
		}
		if len(password) > 72 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "password must not exceed 72 characters"})
			return
		}

		avatarURL := ""
		tmpPath := ""

		avatarFile, formErr := c.FormFile("avatar")
		if formErr == nil {
			ext := strings.ToLower(filepath.Ext(avatarFile.Filename))
			switch ext {
			case ".jpg", ".jpeg", ".png", ".gif", ".webp":
			default:
				c.JSON(http.StatusBadRequest, gin.H{"error": "avatar must be JPG, PNG, GIF, or WebP (not HEIC)"})
				return
			}

			tmpPath = filepath.Join(deps.Cfg.UploadDir, "tmp_"+avatarFile.Filename)
			if err := c.SaveUploadedFile(avatarFile, tmpPath); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save avatar"})
				return
			}

			var err error
			avatarURL, err = deps.Auth.ProcessAvatar(tmpPath, username)
			tmpPath = ""
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process avatar: " + err.Error()})
				return
			}
		}

		hash, err := services.HashPassword(password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "password hashing failed"})
			return
		}

		user, err := deps.Auth.Register(services.RegisterInput{
			Username:     username,
			Email:        email,
			PasswordHash: string(hash),
			AvatarURL:    avatarURL,
			Timezone:     timezone,
		})
		if err != nil {
			if err == services.ErrConflict {
				c.JSON(http.StatusConflict, gin.H{"error": "username or email already taken"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "user registered successfully",
			"user":    user,
		})
	}
}

func Login(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		body.Email = strings.TrimSpace(body.Email)
		if body.Email == "" || body.Password == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
			return
		}
		if !emailRegex.MatchString(body.Email) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid email address"})
			return
		}
		if len(body.Password) < 8 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		user, token, err := deps.Auth.Login(body.Email, body.Password)
		if err != nil {
			if err == services.ErrUnauthorized {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
	}
}

func Unfollow(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		followerID := c.GetInt("user_id")
		followingID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		if err := deps.Auth.Unfollow(followerID, followingID); err != nil {
			if err == services.ErrCannotUnfollow {
				c.JSON(http.StatusBadRequest, gin.H{"error": "you cannot unfollow yourself"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unfollow failed"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "unfollowed user " + strconv.Itoa(followingID)})
	}
}
