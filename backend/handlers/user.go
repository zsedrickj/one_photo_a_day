package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"backend/database"
	"backend/models"
)

// GET /api/users/:username
func GetProfile() gin.HandlerFunc {
    return func(c *gin.Context) {
        username := c.Param("username")

        // Get requesting user's ID (0 if not authenticated)
        requesterID, _ := c.Get("user_id")
        reqID, _ := requesterID.(int)

        var user models.User
        err := database.DB.QueryRowx(
            `SELECT id, username, avatar_url, created_at FROM users WHERE username = $1`,
            username,
        ).StructScan(&user)
        if err != nil {
            c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
            return
        }

        // Followers count
        var followersCount int
        database.DB.QueryRow(
            `SELECT COUNT(*) FROM follows WHERE following_id = $1`, user.ID,
        ).Scan(&followersCount)

        // Is the requester following this user?
        var isFollowing bool
        if reqID != 0 {
            database.DB.QueryRow(
                `SELECT EXISTS(SELECT 1 FROM follows WHERE follower_id = $1 AND following_id = $2)`,
                reqID, user.ID,
            ).Scan(&isFollowing)
        }

        // Recent 2 posts (public only, unless it's your own profile)
        recentPosts := []models.Post{}
        var recentQuery string
        if reqID == user.ID {
            recentQuery = `SELECT id, user_id, image_url, title, is_public, likes_count, dislikes_count, created_at
                           FROM posts WHERE user_id = $1 ORDER BY created_at DESC LIMIT 2`
        } else {
            recentQuery = `SELECT id, user_id, image_url, title, is_public, likes_count, dislikes_count, created_at
                           FROM posts WHERE user_id = $1 AND is_public = true ORDER BY created_at DESC LIMIT 2`
        }
        database.DB.Select(&recentPosts, recentQuery, user.ID)

        // Top 5 most liked posts
        topPosts := []models.Post{}
        database.DB.Select(&topPosts,
            `SELECT id, user_id, image_url, title, is_public, likes_count, dislikes_count, created_at
             FROM posts WHERE user_id = $1 AND is_public = true
             ORDER BY likes_count DESC LIMIT 5`,
            user.ID,
        )

        c.JSON(http.StatusOK, models.UserProfile{
            ID:             user.ID,
            Username:       user.Username,
            AvatarURL:      user.AvatarURL,
            DateJoined:     user.CreatedAt.Format("January 2006"),
            FollowersCount: followersCount,
            IsFollowing:    isFollowing,
            RecentPosts:    recentPosts,
            TopPosts:       topPosts,
        })
    }
}

// GET /api/users/:username/followers
func GetFollowers() gin.HandlerFunc {
    return func(c *gin.Context) {
        username := c.Param("username")

        var userID int
        err := database.DB.QueryRow(
            `SELECT id FROM users WHERE username = $1`, username,
        ).Scan(&userID)
        if err != nil {
            c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
            return
        }

        followers := make([]models.Follower, 0)
        err = database.DB.Select(&followers, `
            SELECT
                u.id         AS id,
                u.username   AS username,
                COALESCE(u.avatar_url, '') AS avatar_url
            FROM follows f
            INNER JOIN users u ON u.id = f.follower_id
            WHERE f.following_id = $1
            ORDER BY u.username ASC
        `, userID)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }

        c.JSON(http.StatusOK, followers)
    }
}