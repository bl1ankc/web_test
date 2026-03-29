package repository

import (
	"strings"

	"github.com/example/webapp/internal/models"
	"gorm.io/gorm"
)

const maxSearchLen = 80

func sanitizeSearchQuery(q string) string {
	q = strings.TrimSpace(q)
	runes := []rune(q)
	if len(runes) > maxSearchLen {
		q = string(runes[:maxSearchLen])
	}
	// Avoid user-controlled LIKE wildcards
	q = strings.ReplaceAll(q, "%", "")
	q = strings.ReplaceAll(q, "_", "")
	return strings.TrimSpace(q)
}

type PostRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) Create(p *models.Post) error {
	return r.db.Create(p).Error
}

func (r *PostRepository) Update(p *models.Post) error {
	return r.db.Save(p).Error
}

func (r *PostRepository) Delete(id uint) error {
	return r.db.Delete(&models.Post{}, id).Error
}

func (r *PostRepository) FindByID(id uint) (*models.Post, error) {
	var p models.Post
	err := r.db.Preload("User").First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepository) FindBySlug(slug string) (*models.Post, error) {
	var p models.Post
	err := r.db.Preload("User").Where("slug = ?", slug).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CountPublished returns the number of published posts.
func (r *PostRepository) CountPublished() (int64, error) {
	var n int64
	err := r.db.Model(&models.Post{}).Where("published = ?", true).Count(&n).Error
	return n, err
}

// OrderBySort maps sort=time|likes|reads and order=asc|desc to SQL ORDER BY.
func OrderBySort(sort, order string) string {
	col := "created_at"
	switch sort {
	case "likes":
		col = "like_count"
	case "reads":
		col = "view_count"
	}
	dir := "DESC"
	if strings.ToLower(order) == "asc" {
		dir = "ASC"
	}
	return col + " " + dir
}

// ListPublished returns published posts with optional sort (time|likes|reads) and order (asc|desc).
func (r *PostRepository) ListPublished(limit, offset int, sort, order string) ([]models.Post, error) {
	var list []models.Post
	q := r.db.Preload("User").Where("published = ?", true).Order(OrderBySort(sort, order))
	if limit > 0 {
		q = q.Limit(limit)
	}
	if offset > 0 {
		q = q.Offset(offset)
	}
	err := q.Find(&list).Error
	return list, err
}

// SearchPublished lists published posts whose title or content matches q (substring; SQLite LIKE is case-insensitive for ASCII).
// If q is empty or only contains stripped characters, behaves like ListPublished.
func (r *PostRepository) SearchPublished(q string, limit, offset int, sort, order string) ([]models.Post, error) {
	sq := sanitizeSearchQuery(q)
	if sq == "" {
		return r.ListPublished(limit, offset, sort, order)
	}
	pat := "%" + sq + "%"
	var list []models.Post
	dbq := r.db.Preload("User").
		Where("published = ? AND (title LIKE ? OR content LIKE ?)", true, pat, pat).
		Order(OrderBySort(sort, order))
	if limit > 0 {
		dbq = dbq.Limit(limit)
	}
	if offset > 0 {
		dbq = dbq.Offset(offset)
	}
	err := dbq.Find(&list).Error
	return list, err
}

// ListByUser lists posts owned by a user (including drafts).
func (r *PostRepository) ListByUser(userID uint) ([]models.Post, error) {
	var list []models.Post
	err := r.db.Where("user_id = ?", userID).Order("updated_at DESC").Find(&list).Error
	return list, err
}

// ListPublishedByUser returns published posts for a user (newest first).
func (r *PostRepository) ListPublishedByUser(userID uint, limit int) ([]models.Post, error) {
	if limit <= 0 || limit > 80 {
		limit = 24
	}
	var list []models.Post
	err := r.db.Preload("User").
		Where("user_id = ? AND published = ?", userID, true).
		Order("updated_at DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}
