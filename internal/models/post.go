package models

import "time"

// Post is a blog article.
type Post struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	Title        string    `gorm:"size:512;not null" json:"title"`
	Slug         string    `gorm:"uniqueIndex;size:256;not null" json:"slug"`
	Content      string    `gorm:"type:text;not null" json:"content"`
	Published    bool      `gorm:"default:true;index" json:"published"`
	ViewCount    int64     `gorm:"default:0;index" json:"view_count"`
	LikeCount    int64     `gorm:"default:0;index" json:"like_count"`
	CommentCount int64     `gorm:"default:0;index" json:"comment_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	User         User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
