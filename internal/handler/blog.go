package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/example/webapp/internal/auth"
	"github.com/example/webapp/internal/middleware"
	"github.com/example/webapp/internal/models"
	"github.com/example/webapp/internal/pkg/slug"
	"github.com/example/webapp/internal/repository"
	"github.com/gin-gonic/gin"
)

type BlogHandler struct {
	Posts       *repository.PostRepository
	Engagement  *repository.EngagementRepository
	JWTSecret   []byte
	SiteName    string
	SiteDesc    string
}

func (h *BlogHandler) optionalUserID(c *gin.Context) *uint {
	token := middleware.ExtractJWTToken(c)
	if token == "" {
		return nil
	}
	claims, err := auth.ParseJWT(h.JWTSecret, token)
	if err != nil {
		return nil
	}
	uid := claims.UserID
	return &uid
}

type postCreateReq struct {
	Title     string `json:"title" binding:"required,min=1,max=512"`
	Content   string `json:"content" binding:"required"`
	Published bool   `json:"published"`
}

type postUpdateReq struct {
	Title     *string `json:"title"`
	Content   *string `json:"content"`
	Published *bool   `json:"published"`
}

func (h *BlogHandler) ListPublished(c *gin.Context) {
	limit := 50
	offset := 0
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	if v := c.Query("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	sort := strings.TrimSpace(c.Query("sort"))
	if sort == "" {
		sort = "time"
	}
	if sort != "time" && sort != "likes" && sort != "reads" {
		sort = "time"
	}
	order := strings.TrimSpace(c.Query("order"))
	if order == "" {
		order = "desc"
	}
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	q := strings.TrimSpace(c.Query("q"))
	var list []models.Post
	var err error
	if q != "" {
		list, err = h.Posts.SearchPublished(q, limit, offset, sort, order)
	} else {
		list, err = h.Posts.ListPublished(limit, offset, sort, order)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"posts": list})
}

func (h *BlogHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效 ID"})
		return
	}
	p, err := h.Posts.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	if !p.Published {
		ouid := h.optionalUserID(c)
		if ouid == nil || *ouid != p.UserID {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
	}
	out := postDetailOut{Post: *p, LikedByMe: false}
	if uid := h.optionalUserID(c); uid != nil && h.Engagement != nil {
		if ok, err := h.Engagement.HasLiked(p.ID, *uid); err == nil {
			out.LikedByMe = ok
		}
	}
	c.JSON(http.StatusOK, out)
}

func (h *BlogHandler) GetBySlug(c *gin.Context) {
	s := c.Param("slug")
	p, err := h.Posts.FindBySlug(s)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	if !p.Published {
		ouid := h.optionalUserID(c)
		if ouid == nil || *ouid != p.UserID {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
	}
	c.JSON(http.StatusOK, p)
}

func (h *BlogHandler) ListMine(c *gin.Context) {
	uid, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	list, err := h.Posts.ListByUser(uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"posts": list})
}

func (h *BlogHandler) Create(c *gin.Context) {
	var req postCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}
	uid, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	p := &models.Post{
		UserID:    uid,
		Title:     req.Title,
		Slug:      slug.FromTitle(req.Title),
		Content:   req.Content,
		Published: req.Published,
	}
	if err := h.Posts.Create(p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *BlogHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效 ID"})
		return
	}
	p, err := h.Posts.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	uid, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	if p.UserID != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权修改"})
		return
	}
	var req postUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}
	if req.Title != nil {
		p.Title = *req.Title
		p.Slug = slug.FromTitle(p.Title)
	}
	if req.Content != nil {
		p.Content = *req.Content
	}
	if req.Published != nil {
		p.Published = *req.Published
	}
	if err := h.Posts.Update(p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *BlogHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效 ID"})
		return
	}
	p, err := h.Posts.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	uid, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	if p.UserID != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权删除"})
		return
	}
	if err := h.Posts.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
