package httpadapter

import (
	"context"
	"net/http"
	"time"

	adminapp "kkib/backend/internal/application/admin"
	authapp "kkib/backend/internal/application/auth"
	"kkib/backend/internal/domain/auth"
)

type AdminService interface {
	ListUsers(ctx context.Context) ([]auth.User, error)
	UpdateUser(ctx context.Context, actorID string, targetID string, role *auth.Role, status *auth.UserStatus) (auth.User, error)
	ListInvites(ctx context.Context) ([]auth.Invite, error)
	RevokeInvite(ctx context.Context, actorID string, inviteID string) error
	ListAuditLogs(ctx context.Context, limit int) ([]adminapp.AuditLog, error)
	RecordInviteCreated(ctx context.Context, actorID string, inviteID string) error
}

type updateAdminUserRequest struct {
	Role   *string `json:"role"`
	Status *string `json:"status"`
}

type createInviteRequest struct {
	Email *string `json:"email"`
	Role  *string `json:"role"`
	Days  *int    `json:"days"`
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authenticated := authenticatedFromContext(r.Context())
		if authenticated.User.Role != auth.RoleAdmin {
			writeError(w, http.StatusForbidden, "forbidden", "管理者権限が必要です", nil)
			return
		}
		next(w, r)
	}
}

func requireAdminElevated(authenticated authapp.Authenticated, w http.ResponseWriter) bool {
	if !authenticated.Session.ElevatedAt(authenticated.Now) {
		writeError(w, http.StatusForbidden, "step_up_required", "再認証が必要です", nil)
		return false
	}
	return true
}

func (s *Server) handleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	if s.admin == nil {
		writeError(w, http.StatusServiceUnavailable, "internal_error", "管理機能が利用できません", nil)
		return
	}
	users, err := s.admin.ListUsers(r.Context())
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(users))
	for _, user := range users {
		var lastLogin any
		if user.LastLoginAt != nil {
			lastLogin = user.LastLoginAt.UTC().Format(time.RFC3339)
		}
		items = append(items, map[string]any{
			"id":            user.ID,
			"email":         user.Email,
			"role":          string(user.Role),
			"status":        string(user.Status),
			"created_at":    user.CreatedAt.UTC().Format(time.RFC3339),
			"last_login_at": lastLogin,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": nil})
}

func (s *Server) handleAdminUpdateUser(w http.ResponseWriter, r *http.Request) {
	if s.admin == nil {
		writeError(w, http.StatusServiceUnavailable, "internal_error", "管理機能が利用できません", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	if !requireAdminElevated(authenticated, w) {
		return
	}
	var req updateAdminUserRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil || (req.Role == nil && req.Status == nil) {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	var role *auth.Role
	if req.Role != nil {
		value := auth.Role(*req.Role)
		role = &value
	}
	var status *auth.UserStatus
	if req.Status != nil {
		value := auth.UserStatus(*req.Status)
		status = &value
	}
	user, err := s.admin.UpdateUser(r.Context(), authenticated.User.ID, r.PathValue("id"), role, status)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": userJSON(user)})
}

func (s *Server) handleAdminListInvites(w http.ResponseWriter, r *http.Request) {
	if s.admin == nil {
		writeError(w, http.StatusServiceUnavailable, "internal_error", "管理機能が利用できません", nil)
		return
	}
	invites, err := s.admin.ListInvites(r.Context())
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(invites))
	for _, invite := range invites {
		items = append(items, inviteJSON(invite))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": nil})
}

func (s *Server) handleAdminCreateInvite(w http.ResponseWriter, r *http.Request) {
	if s.admin == nil {
		writeError(w, http.StatusServiceUnavailable, "internal_error", "管理機能が利用できません", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	if !requireAdminElevated(authenticated, w) {
		return
	}
	var req createInviteRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	role := auth.RoleUser
	if req.Role != nil && *req.Role != "" {
		role = auth.Role(*req.Role)
	}
	days := 7
	if req.Days != nil {
		if *req.Days <= 0 || *req.Days > 365 {
			writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", map[string]string{"days": "invalid"})
			return
		}
		days = *req.Days
	}
	expiresAt := authenticated.Now.Add(time.Duration(days) * 24 * time.Hour)
	code, invite, err := s.auth.CreateInvite(r.Context(), authenticated.User.ID, req.Email, role, expiresAt)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	if err := s.admin.RecordInviteCreated(r.Context(), authenticated.User.ID, invite.ID); err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"invite": inviteJSON(invite), "code": code})
}

func (s *Server) handleAdminRevokeInvite(w http.ResponseWriter, r *http.Request) {
	if s.admin == nil {
		writeError(w, http.StatusServiceUnavailable, "internal_error", "管理機能が利用できません", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	if !requireAdminElevated(authenticated, w) {
		return
	}
	if err := s.admin.RevokeInvite(r.Context(), authenticated.User.ID, r.PathValue("id")); err != nil {
		s.writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAdminAuditLogs(w http.ResponseWriter, r *http.Request) {
	if s.admin == nil {
		writeError(w, http.StatusServiceUnavailable, "internal_error", "管理機能が利用できません", nil)
		return
	}
	logs, err := s.admin.ListAuditLogs(r.Context(), 100)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(logs))
	for _, item := range logs {
		items = append(items, map[string]any{
			"id":            item.ID,
			"actor_user_id": item.ActorUserID,
			"action":        item.Action,
			"target_type":   item.TargetType,
			"target_id":     item.TargetID,
			"created_at":    item.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": nil})
}

func inviteJSON(invite auth.Invite) map[string]any {
	var usedAt any
	if invite.UsedAt != nil {
		usedAt = invite.UsedAt.UTC().Format(time.RFC3339)
	}
	var revokedAt any
	if invite.RevokedAt != nil {
		revokedAt = invite.RevokedAt.UTC().Format(time.RFC3339)
	}
	return map[string]any{
		"id":         invite.ID,
		"email":      invite.Email,
		"role":       string(invite.Role),
		"expires_at": invite.ExpiresAt.UTC().Format(time.RFC3339),
		"used_at":    usedAt,
		"revoked_at": revokedAt,
		"created_at": invite.CreatedAt.UTC().Format(time.RFC3339),
	}
}
