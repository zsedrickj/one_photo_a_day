package models

import "time"

type User struct {
    ID           int       `db:"id"            json:"id"`
    Username     string    `db:"username"      json:"username"`
    Email        string    `db:"email"         json:"email,omitempty"`
    PasswordHash string    `db:"password_hash" json:"-"`
    AvatarURL    string    `db:"avatar_url"    json:"avatar_url"`
    CreatedAt    time.Time `db:"created_at"    json:"created_at"`
    UpdatedAt    time.Time `db:"updated_at"    json:"updated_at"`
}

type Follower struct {
    ID        int    `db:"id"         json:"id"`
    Username  string `db:"username"   json:"username"`
    AvatarURL string `db:"avatar_url" json:"avatar_url"`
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