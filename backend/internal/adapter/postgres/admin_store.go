package postgresadapter

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	adminapp "kkib/backend/internal/application/admin"
	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/shared"
)

const adminUpdateLockName = "kkib_admin_update_guard"

func (s *Store) ListUsers(ctx context.Context) ([]auth.User, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id::text, email::text, password_hash, role, status, created_at, updated_at, last_login_at
FROM users
ORDER BY created_at, email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]auth.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (s *Store) UpdateUser(ctx context.Context, actorID string, targetID string, role *auth.Role, status *auth.UserStatus, now time.Time) (auth.User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return auth.User{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext(@lock_name))`, pgx.NamedArgs{"lock_name": adminUpdateLockName}); err != nil {
		return auth.User{}, err
	}
	target, err := scanUser(tx.QueryRow(ctx, `
SELECT id::text, email::text, password_hash, role, status, created_at, updated_at, last_login_at
FROM users WHERE id = CAST(@id AS uuid) FOR UPDATE`, pgx.NamedArgs{"id": targetID}))
	if err != nil {
		return auth.User{}, err
	}
	if actorID == targetID && status != nil && *status == auth.UserStatusDisabled {
		return auth.User{}, shared.ErrConflict
	}
	if actorID == targetID && target.Role == auth.RoleAdmin && role != nil && *role != auth.RoleAdmin {
		return auth.User{}, shared.ErrConflict
	}
	nextRole := target.Role
	if role != nil {
		nextRole = *role
	}
	nextStatus := target.Status
	if status != nil {
		nextStatus = *status
	}
	losesAdmin := target.Role == auth.RoleAdmin && target.Status == auth.UserStatusActive &&
		(nextRole != auth.RoleAdmin || nextStatus != auth.UserStatusActive)
	if losesAdmin {
		var otherAdmins int
		if err := tx.QueryRow(ctx, `
SELECT COUNT(*)::int FROM users
WHERE role = 'admin' AND status = 'active' AND id <> CAST(@id AS uuid)`, pgx.NamedArgs{"id": targetID}).Scan(&otherAdmins); err != nil {
			return auth.User{}, err
		}
		if otherAdmins == 0 {
			return auth.User{}, shared.ErrConflict
		}
	}
	updated, err := scanUser(tx.QueryRow(ctx, `
UPDATE users SET role = @role, status = @status, updated_at = @now
WHERE id = CAST(@id AS uuid)
RETURNING id::text, email::text, password_hash, role, status, created_at, updated_at, last_login_at`,
		pgx.NamedArgs{"role": string(nextRole), "status": string(nextStatus), "now": now, "id": targetID}))
	if err != nil {
		return auth.User{}, err
	}
	if nextStatus == auth.UserStatusDisabled {
		if _, err := tx.Exec(ctx, `
UPDATE sessions SET revoked_at = @now, revoked_reason = 'admin_disabled'
WHERE user_id = CAST(@id AS uuid) AND revoked_at IS NULL`, pgx.NamedArgs{"now": now, "id": targetID}); err != nil {
			return auth.User{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return auth.User{}, err
	}
	return updated, nil
}

func (s *Store) ListInvites(ctx context.Context) ([]auth.Invite, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id::text, COALESCE(email::text, ''), role, COALESCE(created_by::text, ''), expires_at, used_at, revoked_at, created_at
FROM invites
ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	invites := make([]auth.Invite, 0)
	for rows.Next() {
		var invite auth.Invite
		var email string
		var role string
		var createdBy string
		if err := rows.Scan(&invite.ID, &email, &role, &createdBy, &invite.ExpiresAt, &invite.UsedAt, &invite.RevokedAt, &invite.CreatedAt); err != nil {
			return nil, err
		}
		invite.Email = nullString(email)
		invite.Role = auth.Role(role)
		invite.CreatedBy = createdBy
		invites = append(invites, invite)
	}
	return invites, rows.Err()
}

func (s *Store) RevokeInvite(ctx context.Context, id string, now time.Time) error {
	tag, err := s.pool.Exec(ctx, `
UPDATE invites SET revoked_at = @now
WHERE id = CAST(@id AS uuid) AND used_at IS NULL AND revoked_at IS NULL`, pgx.NamedArgs{"now": now, "id": id})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrConflict
	}
	return nil
}

func (s *Store) ListAuditLogs(ctx context.Context, limit int) ([]adminapp.AuditLog, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id, COALESCE(actor_user_id::text, ''), action, COALESCE(target_type, ''), COALESCE(target_id::text, ''), created_at
FROM audit_logs
ORDER BY created_at DESC
LIMIT @limit`, pgx.NamedArgs{"limit": limit})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]adminapp.AuditLog, 0)
	for rows.Next() {
		var item adminapp.AuditLog
		if err := rows.Scan(&item.ID, &item.ActorUserID, &item.Action, &item.TargetType, &item.TargetID, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) InsertAuditLog(ctx context.Context, actorID string, action string, targetType string, targetID string, now time.Time) error {
	_, err := s.pool.Exec(ctx, `
INSERT INTO audit_logs (actor_user_id, action, target_type, target_id, created_at)
VALUES (CAST(@actor_user_id AS uuid), @action, @target_type, CAST(@target_id AS uuid), @created_at)`,
		pgx.NamedArgs{"actor_user_id": actorID, "action": action, "target_type": targetType, "target_id": targetID, "created_at": now})
	return mapStoreError(err)
}
