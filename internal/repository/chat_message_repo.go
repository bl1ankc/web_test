package repository

import (
	"time"

	"github.com/example/webapp/internal/models"
	"gorm.io/gorm"
)

type ChatMessageRepository struct {
	db *gorm.DB
}

func NewChatMessageRepository(db *gorm.DB) *ChatMessageRepository {
	return &ChatMessageRepository{db: db}
}

func (r *ChatMessageRepository) Create(roomID, userID uint, content string) (*models.ChatMessage, error) {
	msg := &models.ChatMessage{RoomID: roomID, UserID: userID, Content: content}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(msg).Error; err != nil {
			return err
		}
		return tx.Model(&models.ChatRoom{}).Where("id = ?", roomID).Update("updated_at", time.Now()).Error
	})
	if err != nil {
		return nil, err
	}
	if err := r.db.Preload("User").First(msg, msg.ID).Error; err != nil {
		return msg, nil
	}
	return msg, nil
}

func (r *ChatMessageRepository) ListByRoom(roomID uint, limit int, beforeID uint) ([]models.ChatMessage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := r.db.Preload("User").Where("room_id = ?", roomID).Order("id DESC").Limit(limit)
	if beforeID > 0 {
		q = q.Where("id < ?", beforeID)
	}
	var list []models.ChatMessage
	err := q.Find(&list).Error
	// return chronological order for UI
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list, err
}
