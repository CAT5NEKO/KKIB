package httpadapter

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"kkib/backend/internal/config"
)

const (
	maxJSONBodyBytes        = 64 * 1024
	maxHeaderBytes          = 64 * 1024
	serverReadHeaderTimeout = 5 * time.Second
	serverReadTimeout       = 15 * time.Second
	serverWriteTimeout      = 15 * time.Second
	serverIdleTimeout       = 60 * time.Second
)

type Server struct {
	config config.Config
	logger *slog.Logger
	auth   AuthService
	ledger LedgerService
	admin  AdminService
}

func New(cfg config.Config, logger *slog.Logger, authService AuthService, ledgerService LedgerService, adminService AdminService) *Server {
	return &Server{config: cfg, logger: logger, auth: authService, ledger: ledgerService, admin: adminService}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /robots.txt", s.handleRobotsTxt)
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("POST /api/auth/signup/start", s.requireOrigin(s.handleSignupStart))
	mux.HandleFunc("POST /api/auth/signup/verify", s.requireOrigin(s.handleSignupVerify))
	mux.HandleFunc("POST /api/auth/login/start", s.requireOrigin(s.handleLoginStart))
	mux.HandleFunc("POST /api/auth/login/verify", s.requireOrigin(s.handleLoginVerify))
	mux.HandleFunc("POST /api/auth/resend", s.requireOrigin(s.handleResendOTP))
	mux.HandleFunc("POST /api/auth/password/reset/start", s.requireOrigin(s.handlePasswordResetStart))
	mux.HandleFunc("POST /api/auth/password/reset/complete", s.requireOrigin(s.handlePasswordResetComplete))
	mux.HandleFunc("POST /api/auth/logout", s.requireOrigin(s.authenticate(s.handleLogout)))
	mux.HandleFunc("GET /api/auth/me", s.requireOrigin(s.authenticate(s.handleMe)))
	mux.HandleFunc("POST /api/auth/step-up/start", s.requireOrigin(s.authenticate(s.handleStepUpStart)))
	mux.HandleFunc("POST /api/auth/step-up/verify", s.requireOrigin(s.authenticate(s.handleStepUpVerify)))
	mux.HandleFunc("GET /api/auth/sessions", s.requireOrigin(s.authenticate(s.handleListSessions)))
	mux.HandleFunc("DELETE /api/auth/sessions/{id}", s.requireOrigin(s.authenticate(s.handleRevokeSession)))
	mux.HandleFunc("POST /api/auth/sessions/revoke-others", s.requireOrigin(s.authenticate(s.handleRevokeOtherSessions)))
	mux.HandleFunc("POST /api/auth/sessions/revoke-all", s.requireOrigin(s.authenticate(s.handleRevokeAllSessions)))
	mux.HandleFunc("GET /api/categories", s.requireOrigin(s.authenticate(s.handleListCategories)))
	mux.HandleFunc("POST /api/categories", s.requireOrigin(s.authenticate(s.handleCreateCategory)))
	mux.HandleFunc("PATCH /api/categories/{id}", s.requireOrigin(s.authenticate(s.handleUpdateCategory)))
	mux.HandleFunc("DELETE /api/categories/{id}", s.requireOrigin(s.authenticate(s.handleDeleteCategory)))
	mux.HandleFunc("PUT /api/categories/order", s.requireOrigin(s.authenticate(s.handleReorderCategories)))
	mux.HandleFunc("GET /api/presets", s.requireOrigin(s.authenticate(s.handleListPresets)))
	mux.HandleFunc("POST /api/presets", s.requireOrigin(s.authenticate(s.handleCreatePreset)))
	mux.HandleFunc("PATCH /api/presets/{id}", s.requireOrigin(s.authenticate(s.handleUpdatePreset)))
	mux.HandleFunc("PUT /api/presets/order", s.requireOrigin(s.authenticate(s.handleReorderPresets)))
	mux.HandleFunc("GET /api/entries", s.requireOrigin(s.authenticate(s.handleListEntries)))
	mux.HandleFunc("POST /api/entries", s.requireOrigin(s.authenticate(s.handleCreateEntry)))
	mux.HandleFunc("GET /api/entries/{id}", s.requireOrigin(s.authenticate(s.handleGetEntry)))
	mux.HandleFunc("PATCH /api/entries/{id}", s.requireOrigin(s.authenticate(s.handleUpdateEntry)))
	mux.HandleFunc("DELETE /api/entries/{id}", s.requireOrigin(s.authenticate(s.handleDeleteEntry)))
	mux.HandleFunc("GET /api/dashboard", s.requireOrigin(s.authenticate(s.handleDashboard)))
	mux.HandleFunc("GET /api/stats/trend", s.requireOrigin(s.authenticate(s.handleTrend)))
	mux.HandleFunc("GET /api/admin/users", s.requireOrigin(s.authenticate(s.requireAdmin(s.handleAdminListUsers))))
	mux.HandleFunc("PATCH /api/admin/users/{id}", s.requireOrigin(s.authenticate(s.requireAdmin(s.handleAdminUpdateUser))))
	mux.HandleFunc("GET /api/admin/invites", s.requireOrigin(s.authenticate(s.requireAdmin(s.handleAdminListInvites))))
	mux.HandleFunc("POST /api/admin/invites", s.requireOrigin(s.authenticate(s.requireAdmin(s.handleAdminCreateInvite))))
	mux.HandleFunc("DELETE /api/admin/invites/{id}", s.requireOrigin(s.authenticate(s.requireAdmin(s.handleAdminRevokeInvite))))
	mux.HandleFunc("GET /api/admin/audit-logs", s.requireOrigin(s.authenticate(s.requireAdmin(s.handleAdminAuditLogs))))
	return withSecurityHeaders(withRecovery(s.logger, s.rejectCrawlers(mux)))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleRobotsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(robotsPolicy))
}

func NewHTTPServer(cfg config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: serverReadHeaderTimeout,
		ReadTimeout:       serverReadTimeout,
		WriteTimeout:      serverWriteTimeout,
		IdleTimeout:       serverIdleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive, nosnippet, noimageindex, notranslate")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func DecodeStrictJSON(reader io.Reader, target any) error {
	payload, err := io.ReadAll(io.LimitReader(reader, maxJSONBodyBytes+1))
	if err != nil {
		return err
	}
	if len(payload) > maxJSONBodyBytes {
		return errors.New("request body too large")
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing JSON")
	}
	return nil
}
