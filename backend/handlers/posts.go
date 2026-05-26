package handlers

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"backend/config"
	"backend/database"
	"backend/jobs"
	"backend/models"

	"backend/workers"

	"github.com/gin-gonic/gin"
)

// POST /api/posts
func CreatePost(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
 
		userID := c.GetInt("user_id")
		username := c.GetString("username")
 
		// =========================
		// RATE LIMIT (1 per day PHT)
		// =========================
		loc, _ := time.LoadLocation("Asia/Manila")
		now := time.Now().In(loc)
 
		startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		endOfDay := startOfDay.Add(24 * time.Hour)
 
		var todayCount int
		err := database.DB.QueryRow(`
			SELECT COUNT(*)
			FROM posts
			WHERE user_id = $1
			AND created_at >= $2
			AND created_at < $3
		`, userID, startOfDay.UTC(), endOfDay.UTC()).Scan(&todayCount)
 
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
 
		if todayCount >= 1 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "you can only post once per day",
			})
			return
		}
 
		// =========================
		// FIX: MAX 7 POSTS CHECK (was missing entirely)
		// =========================
		var totalPostCount int
		err = database.DB.QueryRow(`
			SELECT COUNT(*)
			FROM posts
			WHERE user_id = $1
		`, userID).Scan(&totalPostCount)
 
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
 
		if totalPostCount >= 7 {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "maximum of 7 posts reached. wait for older posts to be removed.",
			})
			return
		}
 
		// =========================
		// FORM DATA
		// =========================
		title := c.PostForm("title")
 
		if len(strings.Fields(title)) > 50 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "title cannot exceed 50 words",
			})
			return
		}
 
		isPublic := c.PostForm("is_public") != "false"
 
		// =========================
		// IMAGE UPLOAD
		// =========================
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
 
		// =========================
		// OUTPUT NAME
		// =========================
		outputFilename := username + "_" + strconv.FormatInt(time.Now().UnixMilli(), 10)
 
		// =========================
		// INSERT POST (PLACEHOLDER IMAGE)
		// =========================
		var postID int
		err = database.DB.QueryRow(`
			INSERT INTO posts (user_id, image_url, title, is_public)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`, userID, "", title, isPublic).Scan(&postID)
 
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
 
		// =========================
		// SEND TO WORKER
		// =========================
		workers.ImageQueue <- jobs.ImageJob{
			TmpPath: tmpPath,
			Output:  outputFilename,
			PostID:  postID,
			UserID:  userID,
		}
 
		c.JSON(http.StatusCreated, gin.H{
			"message": "post created (processing image)",
			"post_id": postID,
			"status":  "processing",
		})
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

        // Optional auth — works for guests too (my_reaction will just be NULL)
        userID := c.GetInt("user_id") // 0 if not logged in

        var posts []models.Post

        query := `
            SELECT 
                p.id,
                p.user_id,
                p.image_url,
                p.title,
                p.is_public,
                p.likes_count,
                p.dislikes_count,
                p.created_at,
                p.updated_at,
                u.username AS author_username,
                u.avatar_url AS author_avatar,
                CASE 
                    WHEN r.is_like = true  THEN 'like'
                    WHEN r.is_like = false THEN 'dislike'
                    ELSE NULL
                END AS my_reaction
            FROM posts p
            JOIN users u ON u.id = p.user_id
            LEFT JOIN reactions r 
                ON r.post_id = p.id 
                AND r.user_id = $1
            WHERE p.is_public = true
            ORDER BY p.created_at DESC
            LIMIT 50
        `

        err := database.DB.Select(&posts, query, userID)
        if err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
            return
        }

        c.JSON(200, posts)
    }
}