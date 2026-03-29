package models

import "time"

// ChatRoom is a direct (1:1) or group conversation.
type ChatRoom struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Type      string    `gorm:"size:16;index;not null" json:"type"` // direct | group
	Name      string    `gorm:"size:128" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RoomMember links users to rooms (composite key).
type RoomMember struct {
	RoomID uint `gorm:"primaryKey" json:"room_id"`
	UserID uint `gorm:"primaryKey" json:"user_id"`
	User   User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// ChatMessage is a persisted chat line with sender and timestamp.
type ChatMessage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	RoomID    uint      `gorm:"index;not null" json:"room_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `json:"created_at"`
	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
