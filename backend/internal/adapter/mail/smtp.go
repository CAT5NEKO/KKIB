package mailadapter

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
	"time"

	"kkib/backend/internal/domain/auth"
)

type SMTPMailer struct {
	Addr     string
	From     string
	Username string
	Password string
}

func (m SMTPMailer) SendOTP(ctx context.Context, to string, purpose auth.OTPPurpose, code string, expiresAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.ContainsAny(to, "\r\n") {
		return fmt.Errorf("invalid recipient")
	}
	host := m.Addr
	if index := strings.LastIndex(host, ":"); index > 0 {
		host = host[:index]
	}
	var authInterface smtp.Auth
	if m.Username != "" {
		authInterface = smtp.PlainAuth("", m.Username, m.Password, host)
	}
	minutes := int(time.Until(expiresAt).Minutes())
	if minutes < 1 {
		minutes = 1
	}
	subject := "認証コードのお知らせ"
	body := fmt.Sprintf("認証コード: %s\n有効期限: %d分\n", code, minutes)
	message := "From: " + m.From + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" + body
	return smtp.SendMail(m.Addr, authInterface, m.From, []string{to}, []byte(message))
}
