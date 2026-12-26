package mailadapter

import (
	"bufio"
	"context"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"kkib/backend/internal/domain/auth"
)

type fakeSMTPServer struct {
	listener    net.Listener
	mu          sync.Mutex
	connections int
	messages    []string
	recipients  []string
	failFirst   int
}

func startFakeSMTP(t *testing.T) *fakeSMTPServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	server := &fakeSMTPServer{listener: listener}
	go server.serve()
	t.Cleanup(func() { _ = listener.Close() })
	return server
}

func (s *fakeSMTPServer) addr() string {
	return s.listener.Addr().String()
}

func (s *fakeSMTPServer) serve() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.connections++
		shouldFail := s.connections <= s.failFirst
		s.mu.Unlock()
		if shouldFail {
			_ = conn.Close()
			continue
		}
		go s.handle(conn)
	}
}

func (s *fakeSMTPServer) handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)
	writeLine := func(line string) bool {
		if _, err := writer.WriteString(line + "\r\n"); err != nil {
			return false
		}
		return writer.Flush() == nil
	}
	if !writeLine("220 localhost ESMTP") {
		return
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		trimmed := strings.TrimRight(line, "\r\n")
		upper := strings.ToUpper(trimmed)
		switch {
		case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
			if !writeLine("250 localhost") {
				return
			}
		case strings.HasPrefix(upper, "MAIL FROM"):
			if !writeLine("250 ok") {
				return
			}
		case strings.HasPrefix(upper, "RCPT TO"):
			s.mu.Lock()
			s.recipients = append(s.recipients, trimmed)
			s.mu.Unlock()
			if !writeLine("250 ok") {
				return
			}
		case upper == "DATA":
			if !writeLine("354 end with .") {
				return
			}
			var message strings.Builder
			for {
				dataLine, err := reader.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimRight(dataLine, "\r\n") == "." {
					break
				}
				message.WriteString(dataLine)
			}
			s.mu.Lock()
			s.messages = append(s.messages, message.String())
			s.mu.Unlock()
			if !writeLine("250 queued") {
				return
			}
		case upper == "QUIT":
			_ = writeLine("221 bye")
			return
		default:
			if !writeLine("250 ok") {
				return
			}
		}
	}
}

func TestSMTPMailerRetriesAfterTransientFailure(t *testing.T) {
	server := startFakeSMTP(t)
	server.failFirst = 1
	mailer := SMTPMailer{Addr: server.addr(), From: "no-reply@example.com", Timeout: 2 * time.Second}
	expiresAt := time.Now().Add(5 * time.Minute)
	if err := mailer.SendOTP(context.Background(), "user@example.com", auth.PurposeLogin, "123456", expiresAt); err != nil {
		t.Fatalf("SendOTP() error = %v", err)
	}
	server.mu.Lock()
	defer server.mu.Unlock()
	if server.connections != 2 {
		t.Fatalf("connections = %d, want 2", server.connections)
	}
	if len(server.messages) != 1 || !strings.Contains(server.messages[0], "123456") {
		t.Fatalf("messages = %v", server.messages)
	}
	if len(server.recipients) != 1 || !strings.Contains(server.recipients[0], "user@example.com") {
		t.Fatalf("recipients = %v", server.recipients)
	}
}

func TestSMTPMailerFailsAfterRetriesAndRespectsTimeout(t *testing.T) {
	server := startFakeSMTP(t)
	server.failFirst = 100
	mailer := SMTPMailer{Addr: server.addr(), From: "no-reply@example.com", Timeout: 200 * time.Millisecond}
	err := mailer.SendOTP(context.Background(), "user@example.com", auth.PurposeLogin, "123456", time.Now().Add(time.Minute))
	if err == nil {
		t.Fatal("SendOTP() error = nil, want error")
	}
	server.mu.Lock()
	connections := server.connections
	server.mu.Unlock()
	if connections != smtpMaxAttempts {
		t.Fatalf("connections = %d, want %d", connections, smtpMaxAttempts)
	}
	stalled, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen stalled: %v", err)
	}
	defer func() { _ = stalled.Close() }()
	go func() {
		conn, err := stalled.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		time.Sleep(time.Second)
	}()
	timeoutMailer := SMTPMailer{Addr: stalled.Addr().String(), From: "no-reply@example.com", Timeout: 100 * time.Millisecond}
	started := time.Now()
	if err := timeoutMailer.SendOTP(context.Background(), "user@example.com", auth.PurposeLogin, "123456", time.Now().Add(time.Minute)); err == nil {
		t.Fatal("stalled SendOTP() error = nil, want error")
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("stalled SendOTP took %v", elapsed)
	}
}
