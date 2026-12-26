package adminapp

import (
	"context"
	"time"

	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/shared"
)

type AuditLog struct {
	ID          int64
	ActorUserID string
	Action      string
	TargetType  string
	TargetID    string
	CreatedAt   time.Time
}

type Store interface {
	ListUsers(ctx context.Context) ([]auth.User, error)
	UpdateUser(ctx context.Context, actorID string, targetID string, role *auth.Role, status *auth.UserStatus, now time.Time) (auth.User, error)
	ListInvites(ctx context.Context) ([]auth.Invite, error)
	RevokeInvite(ctx context.Context, id string, now time.Time) error
	ListAuditLogs(ctx context.Context, limit int) ([]AuditLog, error)
	InsertAuditLog(ctx context.Context, actorID string, action string, targetType string, targetID string, now time.Time) error
}

type Clock interface {
	Now() time.Time
}

type Service struct {
	store Store
	clock Clock
}

func NewService(store Store, clock Clock) *Service {
	return &Service{store: store, clock: clock}
}

func (s *Service) ListUsers(ctx context.Context) ([]auth.User, error) {
	return s.store.ListUsers(ctx)
}

func (s *Service) UpdateUser(ctx context.Context, actorID string, targetID string, role *auth.Role, status *auth.UserStatus) (auth.User, error) {
	if err := shared.ValidateUUID("id", targetID); err != nil {
		return auth.User{}, err
	}
	if role != nil && !auth.ValidRole(*role) {
		return auth.User{}, &shared.ValidationError{Field: "role", Rule: "invalid"}
	}
	if status != nil && !auth.ValidStatus(*status) {
		return auth.User{}, &shared.ValidationError{Field: "status", Rule: "invalid"}
	}
	now := s.clock.Now()
	updated, err := s.store.UpdateUser(ctx, actorID, targetID, role, status, now)
	if err != nil {
		return auth.User{}, err
	}
	action := "admin.user.update"
	if status != nil {
		if *status == auth.UserStatusDisabled {
			action = "admin.user.disable"
		} else {
			action = "admin.user.enable"
		}
	}
	if err := s.store.InsertAuditLog(ctx, actorID, action, "user", targetID, now); err != nil {
		return auth.User{}, err
	}
	return updated, nil
}

func (s *Service) ListInvites(ctx context.Context) ([]auth.Invite, error) {
	return s.store.ListInvites(ctx)
}

func (s *Service) RevokeInvite(ctx context.Context, actorID string, inviteID string) error {
	if err := shared.ValidateUUID("id", inviteID); err != nil {
		return err
	}
	now := s.clock.Now()
	if err := s.store.RevokeInvite(ctx, inviteID, now); err != nil {
		return err
	}
	return s.store.InsertAuditLog(ctx, actorID, "admin.invite.revoke", "invite", inviteID, now)
}

func (s *Service) ListAuditLogs(ctx context.Context, limit int) ([]AuditLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	return s.store.ListAuditLogs(ctx, limit)
}

func (s *Service) RecordInviteCreated(ctx context.Context, actorID string, inviteID string) error {
	return s.store.InsertAuditLog(ctx, actorID, "admin.invite.create", "invite", inviteID, s.clock.Now())
}
