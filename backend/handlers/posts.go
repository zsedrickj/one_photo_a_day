package handlers

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"backend/config"
	"backend/database"
	"backend/models"
	"backend/pipeline"
)

// POST /api/posts
func CreatePost(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetInt("user_id")
        username := c.GetString("username")

        // Enforce 1 post per calendar day (PHT = UTC+8)
        loc, _ := time.LoadLocation("Asia/Manila")
        now := time.Now().In(loc)
        startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
        endOfDay := startOfDay.Add(24 * time.Hour)

        var todayCount int
        database.DB.QueryRow(
            `SELECT COUNT(*) FROM posts WHERE user_id = $1 AND created_at >= $2 AND created_at < $3`,
            userID, startOfDay.UTC(), endOfDay.UTC(),
        ).Scan(&todayCount)

        if todayCount >= 1 {
            c.JSON(http.StatusTooManyRequests, gin.H{"error": "you can only post once per day"})
            return
        }

        // Parse form
        title := c.PostForm("title")
        if len(strings.Fields(title)) > 50 {
            c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot exceed 50 words"})
            return
        }

        isPublic := true
        if c.PostForm("is_public") == "false" {
            isPublic = false
        }

        // Save and process the image
        file, err := c.FormFile("image")
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "image is required"})
            return
        }

        tmpPath := filepath.Join(cfg.UploadDir, "tmp_"+file.Filename)
        if err := c.SaveUploadedFile(file, tmpPath); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save image"})
            return
        }

        outputFilename := username + "_" + strconv.FormatInt(time.Now().UnixMilli(), 10)
        imageURL, err := pipeline.ProcessImage(tmpPath, cfg.UploadDir, outputFilename)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "image processing failed: " + err.Error()})
            return
        }

        // Enforce max 7 posts — delete oldest if needed
        database.DB.Exec(
            `DELETE FROM posts WHERE id IN (
                SELECT id FROM posts WHERE user_id = $1 ORDER BY created_at ASC
                LIMIT GREATEST(0, (SELECT COUNT(*) FROM posts WHERE user_id = $1) - 6)
            )`, userID,
        )

        var post models.Post
        err = database.DB.QueryRowx(
            `INSERT INTO posts (user_id, image_url, title, is_public)
             VALUES ($1, $2, $3, $4)
             RETURNING id, user_id, image_url, title, is_public, likes_count, dislikes_count, created_at`,
            userID, imageURL, title, isPublic,
        ).StructScan(&post)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save post"})
            return
        }

        c.JSON(http.StatusCreated, post)
    }
}

// POST /api/posts/:id/react
// Body: { "is_like": true } or { "is_like": false }
func ReactToPost() gin.HandlerFunc {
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

        // Get the post's owner
        var postOwnerID int
        err = database.DB.QueryRow(`SELECT user_id FROM posts WHERE id = $1`, postID).Scan(&postOwnerID)
        if err != nil {
            c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
            return
        }

        // Can't react to your own post
        if postOwnerID == userID {
            c.JSON(http.StatusForbidden, gin.H{"error": "cannot react to your own post"})
            return
        }

        // Use a transaction: insert/update reaction + auto-follow + update counts
        tx, err := database.DB.Begin()
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "transaction error"})
            return
        }
        defer tx.Rollback()

        // Check for existing reaction
        var existing struct {
            ID     int
            IsLike bool
        }
        prevLike := false
        hadReaction := false
        row := tx.QueryRow(`SELECT id, is_like FROM reactions WHERE user_id = $1 AND post_id = $2`, userID, postID)
        if err := row.Scan(&existing.ID, &existing.IsLike); err == nil {
            hadReaction = true
            prevLike = existing.IsLike
        }

        if hadReaction {
            if existing.IsLike == body.IsLike {
                // Remove reaction (toggle off)
                tx.Exec(`DELETE FROM reactions WHERE id = $1`, existing.ID)
                if body.IsLike {
                    tx.Exec(`UPDATE posts SET likes_count = GREATEST(0, likes_count - 1) WHERE id = $1`, postID)
                } else {
                    tx.Exec(`UPDATE posts SET dislikes_count = GREATEST(0, dislikes_count - 1) WHERE id = $1`, postID)
                }
            } else {
                // Switch reaction
                tx.Exec(`UPDATE reactions SET is_like = $1, updated_at = NOW() WHERE id = $2`, body.IsLike, existing.ID)
                if body.IsLike {
                    // was dislike → now like
                    tx.Exec(`UPDATE posts SET likes_count = likes_count + 1, dislikes_count = GREATEST(0, dislikes_count - 1) WHERE id = $1`, postID)
                } else {
                    tx.Exec(`UPDATE posts SET dislikes_count = dislikes_count + 1, likes_count = GREATEST(0, likes_count - 1) WHERE id = $1`, postID)
                }
                _ = prevLike
            }
        } else {
            // New reaction
            tx.Exec(
                `INSERT INTO reactions (user_id, post_id, is_like) VALUES ($1, $2, $3)`,
                userID, postID, body.IsLike,
            )
            if body.IsLike {
                tx.Exec(`UPDATE posts SET likes_count = likes_count + 1 WHERE id = $1`, postID)
            } else {
                tx.Exec(`UPDATE posts SET dislikes_count = dislikes_count + 1 WHERE id = $1`, postID)
            }
        }

        // AUTO-FOLLOW: if User A reacts, auto-follow User B if not already
        tx.Exec(
            `INSERT INTO follows (follower_id, following_id) VALUES ($1, $2)
             ON CONFLICT (follower_id, following_id) DO NOTHING`,
            userID, postOwnerID,
        )

        if err := tx.Commit(); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save reaction"})
            return
        }

        c.JSON(http.StatusOK, gin.H{"message": "reaction saved"})
    }
}

// GET /api/feed — Public posts from all users, newest first
func GetFeed() gin.HandlerFunc {
    return func(c *gin.Context) {
        posts := []models.Post{}
        err := database.DB.Select(&posts,
            `SELECT p.id, p.user_id, p.image_url, p.title, p.is_public,
                    p.likes_count, p.dislikes_count, p.created_at,
                    u.username as author_username, u.avatar_url as author_avatar
             FROM posts p
             JOIN users u ON u.id = p.user_id
             WHERE p.is_public = true
             ORDER BY p.created_at DESC
             LIMIT 50`,
        )
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch feed"})
            return
        }
        c.JSON(http.StatusOK, posts)
    }
}