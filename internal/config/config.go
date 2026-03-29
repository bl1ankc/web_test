package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Addr         string
	JWTSecret    string
	DatabasePath string
	UploadDir    string
	MaxUploadMB  int64
	ContactEmail string
	SiteIntro    string
	SiteName     string
	// PublicBaseURL is used in verification emails (no trailing slash), e.g. https://example.com
	PublicBaseURL string
	// AdminEmails lists emails that receive RoleAdmin (comma-separated, matched case-insensitively).
	AdminEmails []string
	// SMTP (optional). If host is empty, email change links are logged to stdout instead.
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt64(key string, def int64) int64 {
	s := os.Getenv(key)
	if s == "" {
		return def
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return def
	}
	return n
}

func getenvInt(key string, def int) int {
	s := os.Getenv(key)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func parseAdminEmails(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		e := strings.ToLower(strings.TrimSpace(p))
		if e != "" {
			out = append(out, e)
		}
	}
	return out
}

// Load reads configuration from the environment.
func Load() (*Config, error) {
	sec := getenv("JWT_SECRET", "")
	if sec == "" || sec == "change-me-to-a-long-random-string" {
		sec = "dev-only-secret-replace-in-production"
	}
	maxMB := getenvInt64("MAX_UPLOAD_MB", 32)
	if maxMB < 1 {
		maxMB = 32
	}
	uploadDir := getenv("UPLOAD_DIR", "./uploads")
	dbPath := getenv("DATABASE_PATH", "./data/app.db")
	smtpPort := getenvInt("SMTP_PORT", 587)
	baseURL := strings.TrimRight(getenv("PUBLIC_BASE_URL", "http://localhost:8080"), "/")
	return &Config{
		// APP_ADDR e.g. :8080 or 0.0.0.0:8080 (listen on all interfaces for Docker / LAN / public access)
	Addr:          getenv("APP_ADDR", "0.0.0.0:8080"),
		JWTSecret:     sec,
		DatabasePath:  dbPath,
		UploadDir:     uploadDir,
		MaxUploadMB:   maxMB,
		ContactEmail:  getenv("CONTACT_EMAIL", "1495401356@qq.com"),
		SiteIntro:     getenv("SITE_INTRO", "基于 Go + Gin 的博客与即时通讯演示站，支持 Markdown、私聊与群聊。"),
		SiteName:      getenv("SITE_NAME", "创作空间"),
		PublicBaseURL: baseURL,
		AdminEmails:   parseAdminEmails(getenv("ADMIN_EMAILS", "")),
		SMTPHost:      getenv("SMTP_HOST", ""),
		SMTPPort:      smtpPort,
		SMTPUser:      getenv("SMTP_USER", ""),
		SMTPPassword:  getenv("SMTP_PASSWORD", ""),
		SMTPFrom:      getenv("SMTP_FROM", ""),
	}, nil
}
