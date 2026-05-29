package models

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	ID            int            `gorm:"primaryKey" json:"id"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
	UserID        int            `gorm:"column:user_id;index" json:"user_id"`
	ImageURL      string         `gorm:"column:image_url" json:"image_url"`
	Title         string         `json:"title"`
	IsPublic      bool           `gorm:"column:is_public" json:"is_public"`
	LikesCount    int            `gorm:"column:likes_count" json:"likes_count"`
	DislikesCount int            `gorm:"column:dislikes_count" json:"dislikes_count"`
	CreatedAt     *time.Time     `json:"created_at"`
	UpdatedAt     *time.Time     `json:"updated_at"`

	// virtual fields — ignored by GORM ORM, populated manually via raw scan
	MyReaction     *string `gorm:"-" json:"my_reaction"`
	AuthorUsername string  `gorm:"-" json:"author_username,omitempty"`
	AuthorAvatar   string  `gorm:"-" json:"author_avatar,omitempty"`
	AuthorTimezone string  `gorm:"-" json:"author_timezone,omitempty"`
}

func (Post) TableName() string { return "posts" }

type Reaction struct {
	ID        int       `gorm:"primaryKey" json:"id"`
	UserID    int       `gorm:"column:user_id;uniqueIndex:idx_user_post"`
	PostID    int       `gorm:"column:post_id;uniqueIndex:idx_user_post"`
	IsLike    bool      `gorm:"column:is_like"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Reaction) TableName() string { return "reactions" }

type Follow struct {
	FollowerID  int       `gorm:"column:follower_id;primaryKey"`
	FollowingID int       `gorm:"column:following_id;primaryKey"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Follow) TableName() string { return "follows" }
