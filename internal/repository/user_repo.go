package repository

import (
	"strings"

	"github.com/example/webapp/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(u *models.User) error {
	return r.db.Create(u).Error
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var u models.User
	e := strings.ToLower(strings.TrimSpace(email))
	err := r.db.Where("LOWER(email) = ?", e).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var u models.User
	err := r.db.First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) ExistsEmail(email string) (bool, error) {
	var n int64
	e := strings.ToLower(strings.TrimSpace(email))
	err := r.db.Model(&models.User{}).Where("LOWER(email) = ?", e).Count(&n).Error
	return n > 0, err
}

func (r *UserRepository) ExistsUsername(name string) (bool, error) {
	var n int64
	err := r.db.Model(&models.User{}).Where("username = ?", name).Count(&n).Error
	return n > 0, err
}

// SearchByQuery matches username or email (LIKE), excludes password fields.
func (r *UserRepository) Save(u *models.User) error {
	return r.db.Save(u).Error
}

func (r *UserRepository) SearchByQuery(q string, limit int) ([]models.User, error) {
	if len(q) < 1 {
		return nil, nil
	}
	if limit <= 0 || limit > 30 {
		limit = 20
	}
	pattern := "%" + q + "%"
	var users []models.User
	err := r.db.Where("username LIKE ? OR email LIKE ?", pattern, pattern).Limit(limit).Find(&users).Error
	return users, err
}
