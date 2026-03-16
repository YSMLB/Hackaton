package services

import (
	"fmt"
	"net/smtp"

	"github.com/example/subscription-monitor/internal/config"
)

// SendEmail отправляет простое текстовое письмо.
func SendEmail(cfg *config.Config, to, subject, body string) error {
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)

	auth := smtp.PlainAuth("", cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPHost)

	msg := []byte("To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=\"utf-8\"\r\n" +
		"\r\n" +
		body + "\r\n")

	return smtp.SendMail(addr, auth, cfg.SMTPFrom, []string{to}, msg)
}

