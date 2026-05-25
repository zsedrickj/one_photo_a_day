package handlers

import (
    "fmt"
    "net/http"
    "path/filepath"
    "strconv"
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
        username := c.PostForm("username")
        email := c.PostForm("email")
        password := c.PostForm("password")

        if username == "" || email == "" || password == "" {
            c.JSON(http.StatusBadRequest, gin.H{"error": "username, email, and password are required"})
            return
        }

        // Process avatar (required for registration)
        avatarURL := ""
        avatarFile, err := c.FormFile("avatar")
        if err == nil {
            tmpPath := filepath.Join(cfg.UploadDir, "tmp_"+avatarFile.Filename)
            if err := c.SaveUploadedFile(avatarFile, tmpPath); err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save avatar"})
                return
            }
            avatarURL, err = pipeline.ProcessImage(tmpPath, cfg.UploadDir, "avatar_"+username)
            if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process avatar"})
                return
            }
        }

        // Hash password
        hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "password error"})
            return
        }

        var user models.User
        err = database.DB.QueryRowx(
            `INSERT INTO users (username, email, password_hash, avatar_url)
             VALUES ($1, $2, $3, $4)
             RETURNING id, username, email, avatar_url, created_at, updated_at`,
            username, email, string(hash), avatarURL,
        ).StructScan(&user)
        if err != nil {
            c.JSON(http.StatusConflict, gin.H{"error": "username or email already taken"})
            return
        }

        token, err := generateToken(user.ID, user.Username, cfg.JWTSecret)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
            return
        }

        c.JSON(http.StatusCreated, gin.H{"token": token, "user": user})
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