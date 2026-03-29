package database

import (
	"strings"

	"github.com/example/webapp/internal/models"
	"gorm.io/gorm"
)

// ApplyAdminRoles sets RoleAdmin for users whose email is listed (case-insensitive).
func ApplyAdminRoles(db *gorm.DB, adminEmails []string) error {
	if len(adminEmails) == 0 {
		return nil
	}
	for _, raw := range adminEmails {
		e := strings.ToLower(strings.TrimSpace(raw))
		if e == "" {
			continue
		}
		if err := db.Model(&models.User{}).Where("LOWER(email) = ?", e).Update("role", models.RoleAdmin).Error; err != nil {
			return err
		}
	}
	return nil
}
