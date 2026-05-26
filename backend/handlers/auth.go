package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"backend/config"
	"backend/database"
	"backend/middleware"
	"backend/models"
	"backend/pipeline"
)

// POST /api/register
func Register(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {

		// -------------------------
		// INPUTS (FORM DATA)
		// -------------------------
		username := c.PostForm("username")
		email := c.PostForm("email")
		password := c.PostForm("password")

		if username == "" || email == "" || password == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "username, email, and password are required",
			})
			return
		}

		// -------------------------
		// AVATAR (OPTIONAL)
		// -------------------------
		avatarURL := ""

		avatarFile, formErr := c.FormFile("avatar")
		if formErr == nil {
			ext := strings.ToLower(filepath.Ext(avatarFile.Filename))
			switch ext {
			case ".jpg", ".jpeg", ".png", ".gif", ".webp":
			default:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "avatar must be JPG, PNG, GIF, or WebP (not HEIC)",
				})
				return
			}

			if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "failed to prepare upload directory",
				})
				return
			}

			tmpPath := filepath.Join(cfg.UploadDir, "tmp_"+avatarFile.Filename)

			if err := c.SaveUploadedFile(avatarFile, tmpPath); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "failed to save avatar",
				})
				return
			}

			processedDir := cfg.ProcessedDir()
			if err := os.MkdirAll(processedDir, 0755); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "failed to prepare avatar directory",
				})
				return
			}

			avatarName := "avatar_" + username
			var processErr error
			avatarURL, processErr = pipeline.ProcessImage(tmpPath, processedDir, avatarName)
			_ = os.Remove(tmpPath)

			if processErr != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "failed to process avatar: " + processErr.Error(),
				})
				return
			}

			if _, err := os.Stat(filepath.Join(processedDir, avatarName+".png")); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "avatar file was not saved",
				})
				return
			}
		}

		// -------------------------
		// PASSWORD HASH
		// -------------------------
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "password hashing failed",
			})
			return
		}

		// -------------------------
		// INSERT USER (FIXED TIME ISSUE)
		// -------------------------
		var user models.User

		err = database.DB.Get(&user, `
			INSERT INTO users (
				username,
				email,
				password_hash,
				avatar_url,
				created_at,
				updated_at
			)
			VALUES ($1, $2, $3, $4, NOW(), NOW())
			RETURNING id, username, email, avatar_url, created_at, updated_at
		`, username, email, string(hash), avatarURL)

		if err != nil {
			if avatarURL != "" {
				_ = os.Remove(filepath.Join(cfg.ProcessedDir(), "avatar_"+username+".png"))
			}

			// -------------------------
			// DUPLICATE USER CHECK
			// -------------------------
			if strings.Contains(err.Error(), "duplicate key") &&
				(strings.Contains(err.Error(), "users_username_key") ||
					strings.Contains(err.Error(), "users_email_key")) {

				c.JSON(http.StatusConflict, gin.H{
					"error": "username or email already taken",
				})
				return
			}

			// -------------------------
			// OTHER ERRORS (REAL DEBUG)
			// -------------------------
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		// -------------------------
		// SUCCESS RESPONSE
		// -------------------------
		c.JSON(http.StatusCreated, gin.H{
			"message": "user registered successfully",
			"user":    user,
		})
	}
}

// POST /api/login
func Login(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        var body struct {
            Email    string `json:"email"`
            Password string `json:"password"`
        }
        if err := c.ShouldBindJSON(&body); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
            return
        }

        var user models.User
        err := database.DB.QueryRowx(
            `SELECT id, username, email, password_hash, avatar_url, created_at, updated_at
             FROM users WHERE email = $1`, body.Email,
        ).StructScan(&user)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
            return
        }

        if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password)); err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
            return
        }

        token, err := generateToken(user.ID, user.Username, cfg.JWTSecret)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
            return
        }

        c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
    }
}

func generateToken(userID int, username, secret string) (string, error) {
    claims := middleware.Claims{
        UserID:   userID,
        Username: username,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}

// POST /api/users/:id/unfollow
func Unfollow() gin.HandlerFunc {
    return func(c *gin.Context) {
        followerID := c.GetInt("user_id")
        followingID, err := strconv.Atoi(c.Param("id"))
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
            return
        }

        _, err = database.DB.Exec(
            `DELETE FROM follows WHERE follower_id = $1 AND following_id = $2`,
            followerID, followingID,
        )
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "unfollow failed"})
            return
        }
        c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("unfollowed user %d", followingID)})
    }
}