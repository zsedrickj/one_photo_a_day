package models

import "time"

type Post struct {
    ID            int       `db:"id"             json:"id"`
    UserID        int       `db:"user_id"        json:"user_id"`
    ImageURL      string    `db:"image_url"      json:"image_url"`
    Title         string    `db:"title"          json:"title"`
    IsPublic      bool      `db:"is_public"      json:"is_public"`
    LikesCount    int       `db:"likes_count"    json:"likes_count"`
    DislikesCount int       `db:"dislikes_count" json:"dislikes_count"`
    CreatedAt *time.Time `db:"created_at" json:"created_at"`
    UpdatedAt *time.Time `db:"updated_at" json:"updated_at"`

    MyReaction *string `db:"my_reaction" json:"my_reaction"`


    // Joined fields
    AuthorUsername string `db:"author_username" json:"author_username,omitempty"`
    AuthorAvatar   string `db:"author_avatar"   json:"author_avatar,omitempty"`
}