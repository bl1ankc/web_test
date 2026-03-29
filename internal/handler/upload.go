package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/example/webapp/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UploadHandler struct {
	UploadDir   string
	MaxBytes    int64
	URLPrefix   string
}

func (h *UploadHandler) Upload(c *gin.Context) {
	if err := os.MkdirAll(h.UploadDir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无法创建上传目录"})
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件字段 file"})
		return
	}
	if file.Size > h.MaxBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": fmt.Sprintf("文件超过限制 %d MB", h.MaxBytes/(1024*1024))})
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ext = ".bin"
	}
	kind := strings.TrimSpace(strings.ToLower(c.Query("kind")))
	if kind == "avatar" || kind == "cover" {
		img := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
		if !img[ext] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "头像/封面仅支持 jpg、png、gif、webp"})
			return
		}
	}
	safe := uuid.New().String() + ext
	dst := filepath.Join(h.UploadDir, safe)
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无法读取上传文件"})
		return
	}
	defer src.Close()
	out, err := os.Create(dst)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件失败"})
		return
	}
	defer out.Close()
	if _, err := io.Copy(out, src); err != nil {
		_ = os.Remove(dst)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "写入文件失败"})
		return
	}
	username, _ := c.Get(middleware.AuthUsernameKey)
	c.JSON(http.StatusOK, gin.H{
		"filename":   file.Filename,
		"stored_as":  safe,
		"size":       file.Size,
		"url":        h.URLPrefix + "/" + safe,
		"uploaded_by": username,
	})
}
