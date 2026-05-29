package repositories

import (
	"errors"
	"fmt"
	"time"

	"backend/models"

	"gorm.io/gorm"
)

// postRow is used only for scanning raw SQL results that include
// joined/computed fields not present on the posts table.
type postRow struct {
	models.Post
	AuthorUsername string  `gorm:"column:author_username"`
	AuthorAvatar   string  `gorm:"column:author_avatar"`
	AuthorTimezone string  `gorm:"column:author_timezone"`
	MyReaction     *string `gorm:"column:my_reaction"`
}

func rowsToPosts(rows []postRow) []models.Post {
	posts := make([]models.Post, len(rows))
	for i, r := range rows {
		posts[i] = r.Post
		posts[i].AuthorUsername = r.AuthorUsername
		posts[i].AuthorAvatar = r.AuthorAvatar
		posts[i].AuthorTimezone = r.AuthorTimezone
		posts[i].MyReaction = r.MyReaction
	}
	return posts
}

type PostRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) DB() *gorm.DB {
	return r.db
}

func (r *PostRepository) CountToday(userID int, start, end time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&models.Post{}).
		Where("user_id = ? AND created_at >= ? AND created_at < ?", userID, start, end).
		Count(&count).Error
	return count, err
}

func (r *PostRepository) CountByUser(userID int) (int64, error) {
	var count int64
	err := r.db.Model(&models.Post{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *PostRepository) Create(post *models.Post) error {
	return r.db.Select("UserID", "ImageURL", "Title", "IsPublic").Create(post).Error
}

func (r *PostRepository) UpdateImageURL(postID int, imageURL string) error {
	return r.db.Model(&models.Post{}).Where("id = ?", postID).
		Updates(map[string]interface{}{
			"image_url":  imageURL,
			"updated_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *PostRepository) GetOwnerID(postID int) (int, error) {
	var post models.Post
	err := r.db.Select("user_id").First(&post, postID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, gorm.ErrRecordNotFound
	}
	return post.UserID, err
}

func (r *PostRepository) GetFeed(viewerID int) ([]models.Post, error) {
	var rows []postRow
	fmt.Println("GetFeed viewerID:", viewerID)
	err := r.db.Raw(`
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
			u.timezone AS author_timezone,
			CASE
				WHEN r.is_like = true  THEN 'like'
				WHEN r.is_like = false THEN 'dislike'
				ELSE NULL
			END AS my_reaction
		FROM posts p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN reactions r ON r.post_id = p.id AND r.user_id = ?
		WHERE p.is_public = true AND p.deleted_at IS NULL
		ORDER BY p.created_at DESC
		LIMIT 50
	`, viewerID).Scan(&rows).Error
	return rowsToPosts(rows), err
}

func (r *PostRepository) GetByID(postID int, viewerID int) (*models.Post, error) {
	var rows []postRow
	err := r.db.Raw(`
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
			u.timezone AS author_timezone,
			CASE
				WHEN r.is_like = true  THEN 'like'
				WHEN r.is_like = false THEN 'dislike'
				ELSE NULL
			END AS my_reaction
		FROM posts p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN reactions r ON r.post_id = p.id AND r.user_id = ?
		WHERE p.id = ?
			AND p.deleted_at IS NULL
			AND (
				p.is_public = true
				OR p.user_id = ?
				OR EXISTS (
					SELECT 1
					FROM follows f
					WHERE f.follower_id = ? AND f.following_id = p.user_id
				)
			)
		LIMIT 1
	`, viewerID, postID, viewerID, viewerID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	posts := rowsToPosts(rows)
	return &posts[0], nil
}

func (r *PostRepository) GetRecentByUser(userID int, includePrivate bool, limit int, viewerID int) ([]models.Post, error) {
	var rows []postRow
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
			u.timezone AS author_timezone,
			CASE
				WHEN r.is_like = true  THEN 'like'
				WHEN r.is_like = false THEN 'dislike'
				ELSE NULL
			END AS my_reaction
		FROM posts p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN reactions r ON r.post_id = p.id AND r.user_id = ?
		WHERE p.user_id = ? AND p.deleted_at IS NULL`

	args := []interface{}{viewerID, userID}

	if !includePrivate {
		query += ` AND p.is_public = true`
	}

	query += ` ORDER BY p.created_at DESC LIMIT ?`
	args = append(args, limit)

	err := r.db.Raw(query, args...).Scan(&rows).Error
	return rowsToPosts(rows), err
}

func (r *PostRepository) GetTopByUser(userID int, includePrivate bool, limit int, viewerID int) ([]models.Post, error) {
	var rows []postRow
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
			u.timezone AS author_timezone,
			CASE
				WHEN r.is_like = true  THEN 'like'
				WHEN r.is_like = false THEN 'dislike'
				ELSE NULL
			END AS my_reaction
		FROM posts p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN reactions r ON r.post_id = p.id AND r.user_id = ?
		WHERE p.user_id = ? AND p.deleted_at IS NULL`

	args := []interface{}{viewerID, userID}

	if !includePrivate {
		query += ` AND p.is_public = true`
	}

	query += `
		ORDER BY p.likes_count DESC
		LIMIT ?
	`
	args = append(args, limit)

	err := r.db.Raw(query, args...).Scan(&rows).Error
	return rowsToPosts(rows), err
}

func (r *PostRepository) DeleteOlderThan(days int) (int64, error) {
	result := r.db.Where("created_at < NOW() - INTERVAL '1 day' * ?", days).Delete(&models.Post{})
	return result.RowsAffected, result.Error
}
