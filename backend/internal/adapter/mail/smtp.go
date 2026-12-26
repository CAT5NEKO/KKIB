package mailadapter

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"kkib/backend/internal/domain/auth"
)

const (
	smtpMaxAttempts   = 3
	smtpRetryBaseWait = 250 * time.Millisecond
)

type SMTPMailer struct {
	Addr     string
	From     string
	Username string
	Password string
	Timeout  time.Duration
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
	timeout := m.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	var lastErr error
	for attempt := 1; attempt <= smtpMaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := m.send(ctx, host, authInterface, timeout, to, message)
		if err == nil {
			return nil
		}
		lastErr = err
		if attempt == smtpMaxAttempts {
			break
		}
		timer := time.NewTimer(time.Duration(attempt) * smtpRetryBaseWait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return fmt.Errorf("send otp: %w", lastErr)
}

func (m SMTPMailer) send(ctx context.Context, host string, authInterface smtp.Auth, timeout time.Duration, to string, message string) error {
	dialer := &net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", m.Addr)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	deadline := time.Now().Add(timeout)
	if contextDeadline, ok := ctx.Deadline(); ok && contextDeadline.Before(deadline) {
		deadline = contextDeadline
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return err
		}
	}
	if authInterface != nil {
		if err := client.Auth(authInterface); err != nil {
			return err
		}
	}
	if err := client.Mail(m.From); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write([]byte(message)); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}
