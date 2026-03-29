package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/example/webapp/internal/config"
	"github.com/example/webapp/internal/mail"
	"github.com/example/webapp/internal/middleware"
	"github.com/example/webapp/internal/models"
	"github.com/example/webapp/internal/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const displayNameChangeCooldown = 7 * 24 * time.Hour
const emailChangeTokenTTL = 24 * time.Hour

// ProfileHandler manages profile read/update and email verification.
type ProfileHandler struct {
	Users      *repository.UserRepository
	Posts      *repository.PostRepository
	EmailTok   *repository.EmailChangeRepository
	Cfg        *config.Config
}

type profileUpdateReq struct {
	Phone     *string `json:"phone"`
	GitHub    *string `json:"github"`
	Age       *int    `json:"age"`
	Bio       *string `json:"bio"`
	Website   *string `json:"website"`
	CoverURL  *string `json:"cover_url"`
	AvatarURL *string `json:"avatar_url"`
}

type displayNameReq struct {
	DisplayName string `json:"display_name" binding:"required"`
}

type emailChangeReq struct {
	NewEmail string `json:"new_email" binding:"required,email"`
}

type emailVerifyReq struct {
	Token string `json:"token" binding:"required"`
}

func effectiveDisplayName(u *models.User) string {
	s := strings.TrimSpace(u.DisplayName)
	if s != "" {
		return s
	}
	return u.Username
}

func (h *ProfileHandler) mePayload(u *models.User) gin.H {
	dn := strings.TrimSpace(u.DisplayName)
	can := true
	var next *time.Time
	if u.DisplayNameChangedAt != nil {
		until := u.DisplayNameChangedAt.Add(displayNameChangeCooldown)
		if time.Now().Before(until) {
			can = false
			next = &until
		}
	}
	isAdmin := u.Role == models.RoleAdmin
	return gin.H{
		"id":                          u.ID,
		"username":                    u.Username,
		"email":                       u.Email,
		"phone":                       u.Phone,
		"display_name":                dn,
		"display_name_effective":      effectiveDisplayName(u),
		"github":                      u.GitHub,
		"age":                         u.Age,
		"avatar_url":                  u.AvatarURL,
		"cover_url":                   u.CoverURL,
		"bio":                         u.Bio,
		"website":                     u.Website,
		"is_admin":                    isAdmin,
		"can_change_display_name":     can,
		"next_display_name_change_at": next,
		"created_at":                  u.CreatedAt,
	}
}

// Me returns the same shape as auth for extended profile (used from auth handler).
func (h *ProfileHandler) Me(c *gin.Context) {
	id, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	u, err := h.Users.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	c.JSON(http.StatusOK, h.mePayload(u))
}

// PublicProfile returns a user-facing profile without sensitive fields.
func (h *ProfileHandler) PublicProfile(c *gin.Context) {
	id64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效用户"})
		return
	}
	u, err := h.Users.FindByID(uint(id64))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	posts, err := h.Posts.ListPublishedByUser(u.ID, 40)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "加载失败"})
		return
	}
	summaries := make([]gin.H, 0, len(posts))
	for _, p := range posts {
		summaries = append(summaries, gin.H{
			"id":          p.ID,
			"title":       p.Title,
			"slug":        p.Slug,
			"excerpt":     excerptFromContent(p.Content, 180),
			"view_count":  p.ViewCount,
			"like_count":  p.LikeCount,
			"created_at":  p.CreatedAt,
			"updated_at":  p.UpdatedAt,
			"author_name": effectiveDisplayName(u),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":                     u.ID,
			"username":               u.Username,
			"display_name":           strings.TrimSpace(u.DisplayName),
			"display_name_effective": effectiveDisplayName(u),
			"github":                 u.GitHub,
			"age":                    u.Age,
			"avatar_url":             u.AvatarURL,
			"cover_url":              u.CoverURL,
			"bio":                    u.Bio,
			"website":                u.Website,
		},
		"posts": summaries,
	})
}

func excerptFromContent(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Light strip of markdown heading markers for preview
	s = strings.ReplaceAll(s, "\r\n", "\n")
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "…"
}

func (h *ProfileHandler) Update(c *gin.Context) {
	id, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	u, err := h.Users.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	var req profileUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}
	if req.Phone != nil {
		p := strings.TrimSpace(*req.Phone)
		if len(p) > 32 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "手机号过长"})
			return
		}
		u.Phone = p
	}
	if req.GitHub != nil {
		g := strings.TrimSpace(*req.GitHub)
		if len(g) > 128 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "GitHub 字段过长"})
			return
		}
		u.GitHub = g
	}
	if req.Age != nil {
		a := *req.Age
		if a < 0 || a > 130 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "年龄无效"})
			return
		}
		u.Age = a
	}
	if req.Bio != nil {
		b := strings.TrimSpace(*req.Bio)
		if utf8.RuneCountInString(b) > 2000 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "自我介绍过长"})
			return
		}
		u.Bio = b
	}
	if req.Website != nil {
		w := strings.TrimSpace(*req.Website)
		if len(w) > 512 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "网站地址过长"})
			return
		}
		u.Website = w
	}
	if req.CoverURL != nil {
		u.CoverURL = strings.TrimSpace(*req.CoverURL)
	}
	if req.AvatarURL != nil {
		u.AvatarURL = strings.TrimSpace(*req.AvatarURL)
	}
	if err := h.Users.Save(u); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
		return
	}
	c.JSON(http.StatusOK, h.mePayload(u))
}

func (h *ProfileHandler) UpdateDisplayName(c *gin.Context) {
	id, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	var req displayNameReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写昵称"})
		return
	}
	name := strings.TrimSpace(req.DisplayName)
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "昵称不能为空"})
		return
	}
	if utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 15 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "昵称为 1～15 个字符"})
		return
	}
	u, err := h.Users.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	if u.DisplayNameChangedAt != nil {
		if time.Now().Before(u.DisplayNameChangedAt.Add(displayNameChangeCooldown)) {
			next := u.DisplayNameChangedAt.Add(displayNameChangeCooldown)
			c.JSON(http.StatusConflict, gin.H{
				"error":                       "一周内已修改过昵称，请稍后再试",
				"next_display_name_change_at": next,
			})
			return
		}
	}
	now := time.Now()
	u.DisplayName = name
	u.DisplayNameChangedAt = &now
	if err := h.Users.Save(u); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
		return
	}
	c.JSON(http.StatusOK, h.mePayload(u))
}

func (h *ProfileHandler) RequestEmailChange(c *gin.Context) {
	id, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	var req emailChangeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写有效的新邮箱"})
		return
	}
	newEmail := strings.ToLower(strings.TrimSpace(req.NewEmail))
	u, err := h.Users.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	if newEmail == u.Email {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新邮箱与当前邮箱相同"})
		return
	}
	exists, err := h.Users.ExistsEmail(newEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "校验邮箱失败"})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{"error": "该邮箱已被其他账号使用"})
		return
	}
	tok, err := mail.RandomToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成令牌失败"})
		return
	}
	if err := h.EmailTok.DeleteByUserID(u.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清理旧请求失败"})
		return
	}
	rec := &models.EmailChangeToken{
		UserID:    u.ID,
		NewEmail:  newEmail,
		Token:     tok,
		ExpiresAt: time.Now().Add(emailChangeTokenTTL),
	}
	if err := h.EmailTok.Create(rec); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存验证请求失败"})
		return
	}
	verifyURL := strings.TrimRight(h.Cfg.PublicBaseURL, "/") + "/verify-email?token=" + tok
	site := h.Cfg.SiteName
	if site == "" {
		site = "创作空间"
	}
	if err := mail.SendEmailChangeVerification(h.Cfg, newEmail, verifyURL, site); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送验证邮件失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "验证邮件已发送，请查收新邮箱"})
}

func (h *ProfileHandler) VerifyEmailChange(c *gin.Context) {
	token := strings.TrimSpace(c.Query("token"))
	if token == "" && c.Request.Method == http.MethodPost {
		var req emailVerifyReq
		if err := c.ShouldBindJSON(&req); err == nil {
			token = strings.TrimSpace(req.Token)
		}
	}
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 token"})
		return
	}
	tok, err := h.EmailTok.FindValid(token)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "链接无效或已过期"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "校验失败"})
		return
	}
	u, err := h.Users.FindByID(tok.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	exists, err := h.Users.ExistsEmail(tok.NewEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "校验邮箱失败"})
		return
	}
	if exists {
		_ = h.EmailTok.DeleteByID(tok.ID)
		c.JSON(http.StatusConflict, gin.H{"error": "该邮箱已被占用"})
		return
	}
	u.Email = tok.NewEmail
	if err := h.Users.Save(u); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新邮箱失败"})
		return
	}
	_ = h.EmailTok.DeleteByID(tok.ID)
	c.JSON(http.StatusOK, gin.H{"ok": true, "email": u.Email})
}
