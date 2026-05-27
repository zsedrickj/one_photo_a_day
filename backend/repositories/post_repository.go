package repositories

import (
	"errors"
	"time"

	"backend/models"

	"gorm.io/gorm"
)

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
	return r.db.Create(post).Error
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
	var posts []models.Post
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
			CASE
				WHEN r.is_like = true  THEN 'like'
				WHEN r.is_like = false THEN 'dislike'
				ELSE NULL
			END AS my_reaction
		FROM posts p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN reactions r ON r.post_id = p.id AND r.user_id = ?
		WHERE p.is_public = true
		ORDER BY p.created_at DESC
		LIMIT 50
	`, viewerID).Scan(&posts).Error
	return posts, err
}

func (r *PostRepository) GetRecentByUser(userID int, includePrivate bool, limit int) ([]models.Post, error) {
	var posts []models.Post
	q := r.db.Where("user_id = ?", userID)
	if !includePrivate {
		q = q.Where("is_public = ?", true)
	}
	err := q.Order("created_at DESC").Limit(limit).Find(&posts).Error
	return posts, err
}

func (r *PostRepository) GetTopByUser(userID int, limit int) ([]models.Post, error) {
	var posts []models.Post
	err := r.db.Where("user_id = ? AND is_public = ?", userID, true).
		Order("likes_count DESC").
		Limit(limit).
		Find(&posts).Error
	return posts, err
}

func (r *PostRepository) DeleteOlderThan(days int) (int64, error) {
	result := r.db.Where("created_at < NOW() - INTERVAL '1 day' * ?", days).Delete(&models.Post{})
	return result.RowsAffected, result.Error
}
