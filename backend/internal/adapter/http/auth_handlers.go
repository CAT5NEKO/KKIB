package httpadapter

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	authapp "kkib/backend/internal/application/auth"
	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/shared"
)

type AuthService interface {
	SignupStart(ctx context.Context, input authapp.SignupStartInput) (authapp.SignupStartResult, error)
	SignupVerify(ctx context.Context, challengeID string, otp string) (authapp.SignupResult, error)
	LoginStart(ctx context.Context, input authapp.LoginStartInput) (authapp.ChallengeResponse, error)
	LoginVerify(ctx context.Context, challengeID string, otp string, userAgent string, ipHash string) (authapp.LoginResult, error)
	Authenticate(ctx context.Context, rawSID string, proofToken string, method string, requestURL string) (authapp.Authenticated, error)
	Logout(ctx context.Context, sessionID string) error
	StepUpStart(ctx context.Context, authenticated authapp.Authenticated, password string) (authapp.StepUpStartResult, error)
	StepUpVerify(ctx context.Context, sessionID string, challengeID string, otp string) (time.Time, error)
	ResendOTP(ctx context.Context, challengeID string) (authapp.ChallengeResponse, error)
	ListSessions(ctx context.Context, userID string) ([]auth.Session, error)
	RevokeUserSession(ctx context.Context, userID string, targetSessionID string) error
	RevokeOtherSessions(ctx context.Context, userID string, currentSessionID string) error
	RevokeAllSessions(ctx context.Context, userID string) error
	PasswordResetStart(ctx context.Context, email string) (authapp.ChallengeResponse, error)
	PasswordResetComplete(ctx context.Context, challengeID string, otp string, recoveryCode string, newPassword string) error
	CreateInvite(ctx context.Context, createdBy string, email *string, role auth.Role, expiresAt time.Time) (string, auth.Invite, error)
}

type signupStartRequest struct {
	InviteCode string `json:"invite_code"`
	Email      string `json:"email"`
	Password   string `json:"password"`
}

type verifyOTPRequest struct {
	ChallengeID string `json:"challenge_id"`
	OTP         string `json:"otp"`
}

type loginStartRequest struct {
	Email        string          `json:"email"`
	Password     string          `json:"password"`
	PublicKeyJWK json.RawMessage `json:"public_key_jwk"`
}

type stepUpStartRequest struct {
	Password string `json:"password"`
}

func (s *Server) handleSignupStart(w http.ResponseWriter, r *http.Request) {
	var req signupStartRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	result, err := s.auth.SignupStart(r.Context(), authapp.SignupStartInput{
		InviteCode: req.InviteCode,
		Email:      req.Email,
		Password:   req.Password,
	})
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, challengeJSON(result.ChallengeResponse))
}

func (s *Server) handleSignupVerify(w http.ResponseWriter, r *http.Request) {
	var req verifyOTPRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	result, err := s.auth.SignupVerify(r.Context(), req.ChallengeID, req.OTP)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"user":           userJSON(result.User),
		"recovery_codes": result.RecoveryCodes,
	})
}

func (s *Server) handleLoginStart(w http.ResponseWriter, r *http.Request) {
	var req loginStartRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	result, err := s.auth.LoginStart(r.Context(), authapp.LoginStartInput{
		Email:        req.Email,
		Password:     req.Password,
		PublicKeyJWK: []byte(req.PublicKeyJWK),
	})
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, challengeJSON(result))
}

func (s *Server) handleLoginVerify(w http.ResponseWriter, r *http.Request) {
	var req verifyOTPRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	result, err := s.auth.LoginVerify(r.Context(), req.ChallengeID, req.OTP, r.UserAgent(), "")
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	http.SetCookie(w, sessionCookie(result.SessionID))
	writeJSON(w, http.StatusOK, map[string]any{
		"user":    userJSON(result.User),
		"session": sessionJSON(result.Session),
	})
}

type resendOTPRequest struct {
	ChallengeID string `json:"challenge_id"`
}

func (s *Server) handleResendOTP(w http.ResponseWriter, r *http.Request) {
	var req resendOTPRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil || req.ChallengeID == "" {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	result, err := s.auth.ResendOTP(r.Context(), req.ChallengeID)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, challengeJSON(result))
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	if err := s.auth.Logout(r.Context(), authenticated.Session.ID); err != nil {
		s.writeServiceError(w, err)
		return
	}
	clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"user":    userJSON(authenticated.User),
		"session": sessionJSON(authenticated.Session),
	})
}

func (s *Server) handleStepUpStart(w http.ResponseWriter, r *http.Request) {
	var req stepUpStartRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	result, err := s.auth.StepUpStart(r.Context(), authenticated, req.Password)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, challengeJSON(result.ChallengeResponse))
}

func (s *Server) handleStepUpVerify(w http.ResponseWriter, r *http.Request) {
	var req verifyOTPRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	elevatedUntil, err := s.auth.StepUpVerify(r.Context(), authenticated.Session.ID, req.ChallengeID, req.OTP)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"elevated_until": elevatedUntil.UTC().Format(time.RFC3339)})
}

func (s *Server) writeServiceError(w http.ResponseWriter, err error) {
	var validationError *shared.ValidationError
	if errors.As(err, &validationError) {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", map[string]string{validationError.Field: validationError.Rule})
		return
	}
	switch {
	case errors.Is(err, authapp.ErrInvalidOTP), errors.Is(err, authapp.ErrInvalidChallenge), errors.Is(err, authapp.ErrInvalidInvite), errors.Is(err, authapp.ErrInvalidRecovery):
		writeError(w, http.StatusBadRequest, "invalid_code", "入力内容を確認してください", nil)
	case errors.Is(err, authapp.ErrInvalidCredentials), errors.Is(err, shared.ErrUnauthenticated):
		writeError(w, http.StatusUnauthorized, "unauthenticated", "認証に失敗しました", nil)
	case errors.Is(err, shared.ErrStepUpRequired):
		writeError(w, http.StatusForbidden, "step_up_required", "再認証が必要です", nil)
	case errors.Is(err, shared.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "許可されていない操作です", nil)
	case errors.Is(err, shared.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "対象が見つかりません", nil)
	case errors.Is(err, shared.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "すでに処理されています", nil)
	case errors.Is(err, shared.ErrRateLimited), errors.Is(err, authapp.ErrOTPRateLimited):
		writeError(w, http.StatusTooManyRequests, "rate_limited", "時間をおいて再度お試しください", nil)
	default:
		s.logger.Error("request failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "処理に失敗しました", nil)
	}
}

func challengeJSON(challenge authapp.ChallengeResponse) map[string]any {
	return map[string]any{
		"challenge_id":   challenge.ChallengeID,
		"otp_expires_in": challenge.OTPExpiresIn,
		"resend_after":   challenge.ResendAfter,
	}
}

func userJSON(user auth.User) map[string]any {
	return map[string]any{
		"id":    user.ID,
		"email": user.Email,
		"role":  string(user.Role),
	}
}

func sessionJSON(session auth.Session) map[string]any {
	var elevatedUntil any
	if session.ElevatedUntil != nil {
		elevatedUntil = session.ElevatedUntil.UTC().Format(time.RFC3339)
	}
	return map[string]any{
		"id":             session.ID,
		"elevated_until": elevatedUntil,
		"expires_at":     session.ExpiresAt.UTC().Format(time.RFC3339),
	}
}

func writeError(w http.ResponseWriter, status int, code string, message string, fields map[string]string) {
	payload := map[string]any{
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	}
	if len(fields) > 0 {
		payload["error"].(map[string]any)["fields"] = fields
	}
	writeJSON(w, status, payload)
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	items, err := s.auth.ListSessions(r.Context(), authenticated.User.ID)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	payload := make([]map[string]any, 0, len(items))
	for _, item := range items {
		current := item.ID == authenticated.Session.ID
		payload = append(payload, map[string]any{
			"id":           item.ID,
			"current":      current,
			"user_agent":   item.UserAgent,
			"created_at":   item.CreatedAt.UTC().Format(time.RFC3339),
			"last_seen_at": item.LastSeenAt.UTC().Format(time.RFC3339),
			"expires_at":   item.ExpiresAt.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": payload, "next_cursor": nil})
}

func (s *Server) handleRevokeSession(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	targetID := r.PathValue("id")
	if targetID != authenticated.Session.ID {
		if !authenticated.Session.ElevatedAt(authenticated.Now) {
			writeError(w, http.StatusForbidden, "step_up_required", "再認証が必要です", nil)
			return
		}
	}
	if err := s.auth.RevokeUserSession(r.Context(), authenticated.User.ID, targetID); err != nil {
		s.writeServiceError(w, err)
		return
	}
	if targetID == authenticated.Session.ID {
		clearSessionCookie(w)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRevokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	if !authenticated.Session.ElevatedAt(authenticated.Now) {
		writeError(w, http.StatusForbidden, "step_up_required", "再認証が必要です", nil)
		return
	}
	if err := s.auth.RevokeOtherSessions(r.Context(), authenticated.User.ID, authenticated.Session.ID); err != nil {
		s.writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRevokeAllSessions(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	if !authenticated.Session.ElevatedAt(authenticated.Now) {
		writeError(w, http.StatusForbidden, "step_up_required", "再認証が必要です", nil)
		return
	}
	if err := s.auth.RevokeAllSessions(r.Context(), authenticated.User.ID); err != nil {
		s.writeServiceError(w, err)
		return
	}
	clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

type passwordResetStartRequest struct {
	Email string `json:"email"`
}

type passwordResetCompleteRequest struct {
	ChallengeID  string `json:"challenge_id"`
	OTP          string `json:"otp"`
	RecoveryCode string `json:"recovery_code"`
	NewPassword  string `json:"new_password"`
}

func (s *Server) handlePasswordResetStart(w http.ResponseWriter, r *http.Request) {
	var req passwordResetStartRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	result, err := s.auth.PasswordResetStart(r.Context(), req.Email)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, challengeJSON(result))
}

func (s *Server) handlePasswordResetComplete(w http.ResponseWriter, r *http.Request) {
	var req passwordResetCompleteRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	if err := s.auth.PasswordResetComplete(r.Context(), req.ChallengeID, req.OTP, req.RecoveryCode, req.NewPassword); err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}
