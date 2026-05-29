package models

import "time"

type User struct {
	ID           int       `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Email        string    `gorm:"uniqueIndex;size:250;not null" json:"email,omitempty"`
	PasswordHash string    `gorm:"column:password_hash;not null" json:"-"`
	AvatarURL    string    `gorm:"column:avatar_url" json:"avatar_url"`
	Timezone     string    `gorm:"column:timezone;not null;default:Asia/Manila" json:"timezone"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (User) TableName() string { return "users" }

type Follower struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url"`
}

type UserProfile struct {
	ID             int    `json:"id"`
	Username       string `json:"username"`
	AvatarURL      string `json:"avatar_url"`
	DateJoined     string `json:"date_joined"`
	FollowersCount int    `json:"followers_count"`
	IsFollowing    bool   `json:"is_following"`
	RecentPosts    []Post `json:"recent_posts"`
	TopPosts       []Post `json:"top_posts"`
}
