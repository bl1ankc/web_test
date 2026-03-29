package database

import (
	"os"
	"path/filepath"

	"github.com/example/webapp/internal/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open opens the SQLite database and runs migrations (pure Go driver, no CGO).
func Open(path string) (*gorm.DB, error) {
	if path != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
	}
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(
		&models.User{},
		&models.EmailChangeToken{},
		&models.Post{},
		&models.PostLike{},
		&models.PostComment{},
		&models.PostViewLog{},
		&models.ChatRoom{},
		&models.RoomMember{},
		&models.ChatMessage{},
	); err != nil {
		return nil, err
	}
	return db, nil
}
