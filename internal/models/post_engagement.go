package models

import "time"

// PostLike is a user's like on a published post (unique per user per post).
type PostLike struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PostID    uint      `gorm:"not null;uniqueIndex:idx_post_like_pair" json:"post_id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_post_like_pair" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// PostComment is a comment on a post.
type PostComment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PostID    uint      `gorm:"index;not null" json:"post_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `json:"created_at"`
	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// PostViewLog records one view per viewer_key per calendar day (UTC) per post.
type PostViewLog struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	PostID    uint   `gorm:"not null;uniqueIndex:idx_post_view_day" json:"post_id"`
	ViewerKey string `gorm:"size:96;not null;uniqueIndex:idx_post_view_day" json:"-"` // u:<uid> or a:<anon_uuid>
	ViewDate  string `gorm:"size:10;not null;uniqueIndex:idx_post_view_day" json:"-"` // 2006-01-02 UTC
}
