package repository

import (
	"errors"
	"fmt"
	"strings"

	"github.com/example/webapp/internal/models"
	"gorm.io/gorm"
)

type EngagementRepository struct {
	db *gorm.DB
}

func NewEngagementRepository(db *gorm.DB) *EngagementRepository {
	return &EngagementRepository{db: db}
}

// RecordView inserts a daily view log and bumps post.view_count when new.
func (r *EngagementRepository) RecordView(postID uint, viewerKey, viewDate string) error {
	if viewerKey == "" || viewDate == "" {
		return nil
	}
	log := models.PostViewLog{
		PostID:    postID,
		ViewerKey: viewerKey,
		ViewDate:  viewDate,
	}
	err := r.db.Create(&log).Error
	if err != nil {
		if isDupErr(err) {
			return nil
		}
		return err
	}
	return r.db.Model(&models.Post{}).Where("id = ? AND published = ?", postID, true).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error
}

func isDupErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	s := err.Error()
	return strings.Contains(s, "UNIQUE") || strings.Contains(s, "unique") || strings.Contains(s, "Duplicate")
}

// ToggleLike returns new liked state and current like_count on post.
func (r *EngagementRepository) ToggleLike(postID, userID uint) (liked bool, likeCount int64, err error) {
	var existing models.PostLike
	q := r.db.Where("post_id = ? AND user_id = ?", postID, userID).First(&existing)
	if q.Error == nil {
		err = r.db.Transaction(func(tx *gorm.DB) error {
			if e := tx.Delete(&existing).Error; e != nil {
				return e
			}
			if e := tx.Model(&models.Post{}).Where("id = ?", postID).UpdateColumn("like_count", gorm.Expr("CASE WHEN like_count > 0 THEN like_count - 1 ELSE 0 END")).Error; e != nil {
				return e
			}
			return nil
		})
		if err != nil {
			return false, 0, err
		}
		liked = false
	} else if errors.Is(q.Error, gorm.ErrRecordNotFound) {
		err = r.db.Transaction(func(tx *gorm.DB) error {
			if e := tx.Create(&models.PostLike{PostID: postID, UserID: userID}).Error; e != nil {
				return e
			}
			if e := tx.Model(&models.Post{}).Where("id = ?", postID).UpdateColumn("like_count", gorm.Expr("like_count + ?", 1)).Error; e != nil {
				return e
			}
			return nil
		})
		if err != nil {
			return false, 0, err
		}
		liked = true
	} else {
		return false, 0, q.Error
	}
	var p models.Post
	if e := r.db.Select("like_count").First(&p, postID).Error; e != nil {
		return liked, 0, e
	}
	return liked, p.LikeCount, nil
}

// HasLiked reports whether user liked the post.
func (r *EngagementRepository) HasLiked(postID, userID uint) (bool, error) {
	var n int64
	err := r.db.Model(&models.PostLike{}).Where("post_id = ? AND user_id = ?", postID, userID).Count(&n).Error
	return n > 0, err
}

// ListComments returns recent comments with user preloaded.
func (r *EngagementRepository) ListComments(postID uint, limit int) ([]models.PostComment, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var list []models.PostComment
	err := r.db.Preload("User").Where("post_id = ?", postID).Order("created_at ASC").Limit(limit).Find(&list).Error
	return list, err
}

// AddComment creates a comment and increments comment_count.
func (r *EngagementRepository) AddComment(postID, userID uint, content string) (*models.PostComment, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, fmt.Errorf("empty comment")
	}
	if len(content) > 8000 {
		return nil, fmt.Errorf("comment too long")
	}
	c := &models.PostComment{PostID: postID, UserID: userID, Content: content}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(c).Error; e != nil {
			return e
		}
		return tx.Model(&models.Post{}).Where("id = ?", postID).UpdateColumn("comment_count", gorm.Expr("comment_count + ?", 1)).Error
	})
	if err != nil {
		return nil, err
	}
	err = r.db.Preload("User").First(c, c.ID).Error
	return c, err
}
