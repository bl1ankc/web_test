package repository

import (
	"time"

	"github.com/example/webapp/internal/models"
	"gorm.io/gorm"
)

type EmailChangeRepository struct {
	db *gorm.DB
}

func NewEmailChangeRepository(db *gorm.DB) *EmailChangeRepository {
	return &EmailChangeRepository{db: db}
}

func (r *EmailChangeRepository) Create(t *models.EmailChangeToken) error {
	return r.db.Create(t).Error
}

func (r *EmailChangeRepository) DeleteByUserID(userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&models.EmailChangeToken{}).Error
}

func (r *EmailChangeRepository) FindValid(token string) (*models.EmailChangeToken, error) {
	var t models.EmailChangeToken
	err := r.db.Where("token = ? AND expires_at > ?", token, time.Now()).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *EmailChangeRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.EmailChangeToken{}, id).Error
}
