package models

import "time"

// RoleUser / RoleAdmin are invisible capability tags (not exposed on public profile JSON).
const (
	RoleUser  uint8 = 0
	RoleAdmin uint8 = 1
)

// User represents a registered account.
type User struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Username  string `gorm:"uniqueIndex;size:64;not null" json:"username"`
	Email     string `gorm:"uniqueIndex;size:255;not null" json:"email"`
	Phone     string `gorm:"size:32" json:"-"` // only exposed via /api/me (profile), not embedded in posts
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	// Role is an invisible tag for admin vs normal user (omit from public API responses).
	Role uint8 `gorm:"default:0;index" json:"-"`

	DisplayName          string     `gorm:"size:64" json:"display_name"`
	DisplayNameChangedAt *time.Time `json:"display_name_changed_at,omitempty"`
	GitHub               string     `gorm:"size:128" json:"github,omitempty"`
	Age                  int        `gorm:"default:0" json:"age,omitempty"`
	AvatarURL            string     `gorm:"size:512" json:"avatar_url,omitempty"`
	CoverURL             string     `gorm:"size:512" json:"cover_url,omitempty"`
	Bio                  string     `gorm:"type:text" json:"bio,omitempty"`
	Website              string     `gorm:"size:512" json:"website,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
