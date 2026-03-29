package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/example/webapp/internal/auth"
	"github.com/example/webapp/internal/models"
	"github.com/example/webapp/internal/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const jwtTTL = 24 * time.Hour

type AuthHandler struct {
	Users   *repository.UserRepository
	JWTSecret []byte
}

type registerReq struct {
	Username string `json:"username" binding:"required,min=2,max=64"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请填写用户名、有效邮箱与至少 8 位密码",
		})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Username == "" || req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名与邮箱不能为空"})
		return
	}

	if ok, err := h.Users.ExistsEmail(req.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无法校验邮箱，请稍后重试"})
		return
	} else if ok {
		c.JSON(http.StatusConflict, gin.H{"error": "该邮箱已被注册，请直接登录或更换邮箱"})
		return
	}
	if ok, err := h.Users.ExistsUsername(req.Username); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无法校验用户名，请稍后重试"})
		return
	} else if ok {
		c.JSON(http.StatusConflict, gin.H{"error": "该用户名已被占用，请更换"})
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误"})
		return
	}
	dn := req.Username
	if utf8.RuneCountInString(dn) > 15 {
		r := []rune(dn)
		dn = string(r[:15])
	}
	u := &models.User{
		Username:     req.Username,
		DisplayName:  dn,
		Email:        req.Email,
		PasswordHash: hash,
	}
	if err := h.Users.Create(u); err != nil {
		if isDuplicateUserErr(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "该邮箱或用户名已被注册（可能与其他请求冲突），请重试"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败，请稍后重试"})
		return
	}
	token, err := auth.SignJWT(h.JWTSecret, u.ID, u.Username, jwtTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签发令牌失败"})
		return
	}
	auth.SetAuthCookie(c.Writer, token, jwtTTL)
	c.JSON(http.StatusCreated, gin.H{
		"token":      token,
		"expires_in": int(jwtTTL.Seconds()),
		"user": gin.H{
			"id":           u.ID,
			"username":     u.Username,
			"email":        u.Email,
			"display_name": strings.TrimSpace(u.DisplayName),
		},
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写邮箱与密码"})
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱不能为空"})
		return
	}
	u, err := h.Users.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "该邮箱尚未注册，请先注册"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "登录校验失败，请稍后重试"})
		return
	}
	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "密码错误，请重新输入"})
		return
	}
	token, err := auth.SignJWT(h.JWTSecret, u.ID, u.Username, jwtTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签发令牌失败"})
		return
	}
	auth.SetAuthCookie(c.Writer, token, jwtTTL)
	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"expires_in": int(jwtTTL.Seconds()),
		"user": gin.H{
			"id":           u.ID,
			"username":     u.Username,
			"email":        u.Email,
			"display_name": strings.TrimSpace(u.DisplayName),
		},
	})
}

// Logout clears HttpOnly cookie (client should also clear localStorage token).
func (h *AuthHandler) Logout(c *gin.Context) {
	auth.ClearAuthCookie(c.Writer)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// isDuplicateUserErr detects unique constraint violations (e.g. concurrent register).
func isDuplicateUserErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	s := err.Error()
	return strings.Contains(s, "UNIQUE") || strings.Contains(s, "unique") || strings.Contains(s, "Duplicate")
}

