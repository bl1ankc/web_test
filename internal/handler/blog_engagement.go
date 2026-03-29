package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/example/webapp/internal/middleware"
	"github.com/example/webapp/internal/models"
	"github.com/gin-gonic/gin"
)

type postDetailOut struct {
	models.Post
	LikedByMe bool `json:"liked_by_me"`
}

// RecordView counts one read per viewer per UTC day for published posts.
func (h *BlogHandler) RecordView(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效 ID"})
		return
	}
	p, err := h.Posts.FindByID(uint(id))
	if err != nil || !p.Published {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	uid := h.optionalUserID(c)
	key := viewerKey(c, uid)
	date := time.Now().UTC().Format("2006-01-02")
	if err := h.Engagement.RecordView(uint(id), key, date); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "记录失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ToggleLike requires auth; toggles like on a published post.
func (h *BlogHandler) ToggleLike(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效 ID"})
		return
	}
	p, err := h.Posts.FindByID(uint(id))
	if err != nil || !p.Published {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	uid, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	liked, count, err := h.Engagement.ToggleLike(uint(id), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"liked": liked, "like_count": count})
}

// ListComments returns comments for a published post.
func (h *BlogHandler) ListComments(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效 ID"})
		return
	}
	p, err := h.Posts.FindByID(uint(id))
	if err != nil || !p.Published {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	list, err := h.Engagement.ListComments(uint(id), 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"comments": list})
}

type commentCreateReq struct {
	Content string `json:"content" binding:"required,min=1,max=8000"`
}

// CreateComment adds a comment (auth).
func (h *BlogHandler) CreateComment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效 ID"})
		return
	}
	p, err := h.Posts.FindByID(uint(id))
	if err != nil || !p.Published {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	var req commentCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论内容无效"})
		return
	}
	uid, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论不能为空"})
		return
	}
	cm, err := h.Engagement.AddComment(uint(id), uid, req.Content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, cm)
}
