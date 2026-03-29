package mail

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"github.com/example/webapp/internal/config"
)

// SendEmailChangeVerification delivers the verification link or logs it when SMTP is not configured.
func SendEmailChangeVerification(cfg *config.Config, to, verifyURL, siteName string) error {
	if cfg.SMTPHost == "" {
		log.Printf("[mail] SMTP 未配置，邮箱验证链接（%s）：%s", to, verifyURL)
		return nil
	}
	from := strings.TrimSpace(cfg.SMTPFrom)
	if from == "" {
		from = cfg.SMTPUser
	}
	subject := fmt.Sprintf("[%s] 确认邮箱变更", siteName)
	body := fmt.Sprintf("您好，\n\n请点击以下链接确认新邮箱（24 小时内有效）：\n%s\n\n如非本人操作，请忽略。\n", verifyURL)
	msg := []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		from, to, subject, body))
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPHost)
	return smtp.SendMail(addr, auth, from, []string{to}, msg)
}

// RandomToken returns a hex token suitable for email verification.
func RandomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
