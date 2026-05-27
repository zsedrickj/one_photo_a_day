package repositories

import (
	"backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FollowRepository struct {
	db *gorm.DB
}

func NewFollowRepository(db *gorm.DB) *FollowRepository {
	return &FollowRepository{db: db}
}

func (r *FollowRepository) CountFollowers(userID int) (int64, error) {
	var count int64
	err := r.db.Model(&models.Follow{}).Where("following_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *FollowRepository) IsFollowing(followerID, followingID int) (bool, error) {
	var count int64
	err := r.db.Model(&models.Follow{}).
		Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Count(&count).Error
	return count > 0, err
}

func (r *FollowRepository) Unfollow(followerID, followingID int) error {
	return r.db.Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Delete(&models.Follow{}).Error
}

func (r *FollowRepository) EnsureFollow(tx *gorm.DB, followerID, followingID int) error {
	follow := models.Follow{FollowerID: followerID, FollowingID: followingID}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&follow).Error
}

func (r *FollowRepository) GetFollowers(userID int) ([]models.Follower, error) {
	var followers []models.Follower
	err := r.db.Raw(`
		SELECT
			u.id AS id,
			u.username AS username,
			COALESCE(u.avatar_url, '') AS avatar_url
		FROM follows f
		INNER JOIN users u ON u.id = f.follower_id
		WHERE f.following_id = ?
		ORDER BY u.username ASC
	`, userID).Scan(&followers).Error
	return followers, err
}
