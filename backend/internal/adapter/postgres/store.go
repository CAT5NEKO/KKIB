package postgresadapter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	authapp "kkib/backend/internal/application/auth"
	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/platform/id"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(ctx context.Context, databaseURL string) (*Store, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

func mapStoreError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return shared.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505", "23503", "23514":
			return shared.ErrConflict
		}
	}
	return err
}

func jsonbOrNil(raw []byte) any {
	if len(raw) == 0 {
		return nil
	}
	return string(raw)
}

func nullString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

const createUsersTableMigration = `
CREATE TABLE IF NOT EXISTS schema_migrations (
  name text PRIMARY KEY,
  applied_at timestamptz NOT NULL DEFAULT now()
)`

func Migrate(ctx context.Context, databaseURL string, migrationsDir string) error {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return err
	}
	config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return err
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, createUsersTableMigration); err != nil {
		return err
	}
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return err
	}
	names := make([]string, 0)
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".up.sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		sqlBytes, err := os.ReadFile(filepath.Join(migrationsDir, name))
		if err != nil {
			return err
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext(@lock_name))`, pgx.NamedArgs{"lock_name": "kkib_schema_migrations"}); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		var applied bool
		err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = @name)`, pgx.NamedArgs{"name": name}).Scan(&applied)
		if err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if applied {
			_ = tx.Rollback(ctx)
			continue
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES (@name)`, pgx.NamedArgs{"name": name}); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

const getUserByEmailQuery = `
SELECT id::text, email::text, password_hash, role, status, created_at, updated_at, last_login_at
FROM users
WHERE email = CAST(@email AS citext)`

const getUserByIDQuery = `
SELECT id::text, email::text, password_hash, role, status, created_at, updated_at, last_login_at
FROM users
WHERE id = CAST(@id AS uuid)`

func scanUser(row pgx.Row) (auth.User, error) {
	var user auth.User
	var role string
	var status string
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &role, &status, &user.CreatedAt, &user.UpdatedAt, &user.LastLoginAt)
	if err != nil {
		return auth.User{}, mapStoreError(err)
	}
	user.Role = auth.Role(role)
	user.Status = auth.UserStatus(status)
	return user, nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (auth.User, error) {
	return scanUser(s.pool.QueryRow(ctx, getUserByEmailQuery, pgx.NamedArgs{"email": email}))
}

func (s *Store) GetUserByID(ctx context.Context, userID string) (auth.User, error) {
	return scanUser(s.pool.QueryRow(ctx, getUserByIDQuery, pgx.NamedArgs{"id": userID}))
}

func (s *Store) insertUserSetup(ctx context.Context, tx pgx.Tx, setup authapp.SignupSetup, now time.Time) (auth.User, error) {
	_, err := tx.Exec(ctx, `
INSERT INTO users (id, email, password_hash, role, status, created_at, updated_at)
VALUES (CAST(@id AS uuid), CAST(@email AS citext), @password_hash, @role, @status, @created_at, @updated_at)`,
		pgx.NamedArgs{
			"id":            setup.User.ID,
			"email":         setup.User.Email,
			"password_hash": setup.User.PasswordHash,
			"role":          string(setup.User.Role),
			"status":        string(setup.User.Status),
			"created_at":    now,
			"updated_at":    now,
		})
	if err != nil {
		return auth.User{}, mapStoreError(err)
	}
	for index, seed := range setup.Categories {
		_, err := tx.Exec(ctx, `
INSERT INTO categories (id, user_id, name, color, exclude_from_total, sort_order)
VALUES (CAST(@id AS uuid), CAST(@user_id AS uuid), @name, @color, @exclude_from_total, @sort_order)`,
			pgx.NamedArgs{
				"id":                 id.NewUUID(),
				"user_id":            setup.User.ID,
				"name":               seed.Name,
				"color":              seed.Color,
				"exclude_from_total": seed.ExcludeFromTotal,
				"sort_order":         (index + 1) * 10,
			})
		if err != nil {
			return auth.User{}, mapStoreError(err)
		}
	}
	for _, hash := range setup.RecoveryCodeHashes {
		_, err := tx.Exec(ctx, `
INSERT INTO recovery_codes (id, user_id, batch_id, code_hash, created_at)
VALUES (CAST(@id AS uuid), CAST(@user_id AS uuid), CAST(@batch_id AS uuid), @code_hash, @created_at)`,
			pgx.NamedArgs{
				"id":         id.NewUUID(),
				"user_id":    setup.User.ID,
				"batch_id":   setup.RecoveryBatchID,
				"code_hash":  hash,
				"created_at": now,
			})
		if err != nil {
			return auth.User{}, mapStoreError(err)
		}
	}
	setup.User.CreatedAt = now
	setup.User.UpdatedAt = now
	return setup.User, nil
}

func (s *Store) CreateUserWithSetup(ctx context.Context, setup authapp.SignupSetup, now time.Time) (auth.User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return auth.User{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	user, err := s.insertUserSetup(ctx, tx, setup, now)
	if err != nil {
		return auth.User{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return auth.User{}, err
	}
	return user, nil
}

func (s *Store) CompleteSignup(ctx context.Context, params authapp.CompleteSignupParams) (auth.User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return auth.User{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `UPDATE auth_challenges SET consumed_at = @now WHERE id = CAST(@id AS uuid) AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "id": params.ChallengeID})
	if err != nil {
		return auth.User{}, mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return auth.User{}, shared.ErrConflict
	}
	tag, err = tx.Exec(ctx, `UPDATE email_otps SET consumed_at = @now WHERE id = CAST(@id AS uuid) AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "id": params.OTPID})
	if err != nil {
		return auth.User{}, mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return auth.User{}, shared.ErrConflict
	}
	if params.InviteID != nil {
		tag, err = tx.Exec(ctx, `
UPDATE invites SET used_at = @now
WHERE id = CAST(@id AS uuid) AND used_at IS NULL AND revoked_at IS NULL AND expires_at > @now`,
			pgx.NamedArgs{"now": params.Now, "id": *params.InviteID})
		if err != nil {
			return auth.User{}, mapStoreError(err)
		}
		if tag.RowsAffected() != 1 {
			return auth.User{}, shared.ErrConflict
		}
	}
	user, err := s.insertUserSetup(ctx, tx, params.SignupSetup, params.Now)
	if err != nil {
		return auth.User{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return auth.User{}, err
	}
	return user, nil
}

const createInviteQuery = `
INSERT INTO invites (id, code_hash, email, role, created_by, expires_at, created_at)
VALUES (CAST(@id AS uuid), @code_hash, CAST(@email AS citext), @role, CAST(@created_by AS uuid), @expires_at, @created_at)`

func (s *Store) CreateInvite(ctx context.Context, invite auth.Invite, codeHash []byte) error {
	var email any
	if invite.Email != nil {
		email = *invite.Email
	}
	_, err := s.pool.Exec(ctx, createInviteQuery, pgx.NamedArgs{
		"id":         invite.ID,
		"code_hash":  codeHash,
		"email":      email,
		"role":       string(invite.Role),
		"created_by": invite.CreatedBy,
		"expires_at": invite.ExpiresAt,
		"created_at": invite.CreatedAt,
	})
	return mapStoreError(err)
}

const getInviteColumns = `id::text, COALESCE(email::text, ''), role, COALESCE(created_by::text, ''), expires_at, used_at, revoked_at, created_at`

func scanInvite(row pgx.Row) (auth.Invite, error) {
	var invite auth.Invite
	var role string
	var email string
	var createdBy string
	err := row.Scan(&invite.ID, &email, &role, &createdBy, &invite.ExpiresAt, &invite.UsedAt, &invite.RevokedAt, &invite.CreatedAt)
	if err != nil {
		return auth.Invite{}, mapStoreError(err)
	}
	invite.Email = nullString(email)
	invite.Role = auth.Role(role)
	invite.CreatedBy = createdBy
	return invite, nil
}

func (s *Store) GetInviteByID(ctx context.Context, inviteID string) (auth.Invite, error) {
	return scanInvite(s.pool.QueryRow(ctx, `SELECT `+getInviteColumns+` FROM invites WHERE id = CAST(@id AS uuid)`, pgx.NamedArgs{"id": inviteID}))
}

func (s *Store) GetValidInviteByHash(ctx context.Context, codeHash []byte, now time.Time) (auth.Invite, error) {
	return scanInvite(s.pool.QueryRow(ctx, `
SELECT `+getInviteColumns+`
FROM invites
WHERE code_hash = @code_hash AND used_at IS NULL AND revoked_at IS NULL AND expires_at > @now`,
		pgx.NamedArgs{"code_hash": codeHash, "now": now}))
}

func (s *Store) CreateChallenge(ctx context.Context, challenge auth.AuthChallenge) error {
	var thumbprint any
	if challenge.KeyThumbprint != nil {
		thumbprint = *challenge.KeyThumbprint
	}
	var pendingPassword any
	if challenge.PendingPasswordHash != nil {
		pendingPassword = *challenge.PendingPasswordHash
	}
	var sessionID any
	if challenge.SessionID != nil {
		sessionID = *challenge.SessionID
	}
	var inviteID any
	if challenge.InviteID != nil {
		inviteID = *challenge.InviteID
	}
	var userID any
	if challenge.UserID != nil {
		userID = *challenge.UserID
	}
	_, err := s.pool.Exec(ctx, `
INSERT INTO auth_challenges (id, email, user_id, purpose, public_key_jwk, key_thumbprint, pending_password_hash, session_id, invite_id, expires_at, created_at)
VALUES (CAST(@id AS uuid), CAST(@email AS citext), CAST(@user_id AS uuid), @purpose, CAST(@public_key_jwk AS jsonb), @key_thumbprint, @pending_password_hash, CAST(@session_id AS uuid), CAST(@invite_id AS uuid), @expires_at, @created_at)`,
		pgx.NamedArgs{
			"id":                    challenge.ID,
			"email":                 challenge.Email,
			"user_id":               userID,
			"purpose":               string(challenge.Purpose),
			"public_key_jwk":        jsonbOrNil(challenge.PublicKeyJWK),
			"key_thumbprint":        thumbprint,
			"pending_password_hash": pendingPassword,
			"session_id":            sessionID,
			"invite_id":             inviteID,
			"expires_at":            challenge.ExpiresAt,
			"created_at":            challenge.CreatedAt,
		})
	return mapStoreError(err)
}

func (s *Store) GetChallengeByID(ctx context.Context, challengeID string) (auth.AuthChallenge, error) {
	var challenge auth.AuthChallenge
	var purpose string
	var publicKey string
	var thumbprint string
	var pendingPassword string
	var sessionID string
	var inviteID string
	err := s.pool.QueryRow(ctx, `
SELECT id::text, email::text, COALESCE(user_id::text, ''), purpose, COALESCE(public_key_jwk::text, ''), COALESCE(key_thumbprint, ''),
       COALESCE(pending_password_hash, ''), COALESCE(session_id::text, ''), COALESCE(invite_id::text, ''), expires_at, attempts, consumed_at, created_at
FROM auth_challenges
WHERE id = CAST(@id AS uuid)`, pgx.NamedArgs{"id": challengeID}).Scan(
		&challenge.ID,
		&challenge.Email,
		&challenge.UserID,
		&purpose,
		&publicKey,
		&thumbprint,
		&pendingPassword,
		&sessionID,
		&inviteID,
		&challenge.ExpiresAt,
		&challenge.Attempts,
		&challenge.ConsumedAt,
		&challenge.CreatedAt,
	)
	if err != nil {
		return auth.AuthChallenge{}, mapStoreError(err)
	}
	challenge.Purpose = auth.OTPPurpose(purpose)
	if publicKey != "" {
		challenge.PublicKeyJWK = []byte(publicKey)
	}
	challenge.KeyThumbprint = nullString(thumbprint)
	challenge.PendingPasswordHash = nullString(pendingPassword)
	challenge.SessionID = nullString(sessionID)
	challenge.InviteID = nullString(inviteID)
	return challenge, nil
}

func (s *Store) CreateEmailOTP(ctx context.Context, otp auth.EmailOTP) error {
	var userID any
	if otp.UserID != nil {
		userID = *otp.UserID
	}
	var challengeID any
	if otp.ChallengeID != nil {
		challengeID = *otp.ChallengeID
	}
	_, err := s.pool.Exec(ctx, `
INSERT INTO email_otps (id, email, user_id, purpose, code_hash, expires_at, created_at, request_ip_hash, challenge_id)
VALUES (CAST(@id AS uuid), CAST(@email AS citext), CAST(@user_id AS uuid), @purpose, @code_hash, @expires_at, @created_at, @request_ip_hash, CAST(@challenge_id AS uuid))`,
		pgx.NamedArgs{
			"id":              otp.ID,
			"email":           otp.Email,
			"user_id":         userID,
			"purpose":         string(otp.Purpose),
			"code_hash":       otp.CodeHash,
			"expires_at":      otp.ExpiresAt,
			"created_at":      otp.CreatedAt,
			"request_ip_hash": otp.RequestIPHash,
			"challenge_id":    challengeID,
		})
	return mapStoreError(err)
}

func (s *Store) ReplaceChallengeOTP(ctx context.Context, challengeID string, otp auth.EmailOTP, expiresAt time.Time, now time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
UPDATE auth_challenges SET expires_at = @expires_at, attempts = 0
WHERE id = CAST(@id AS uuid) AND consumed_at IS NULL AND expires_at > @now`,
		pgx.NamedArgs{"expires_at": expiresAt, "id": challengeID, "now": now})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrConflict
	}
	if _, err := tx.Exec(ctx, `
UPDATE email_otps SET consumed_at = @now
WHERE challenge_id = CAST(@challenge_id AS uuid) AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": now, "challenge_id": challengeID}); err != nil {
		return mapStoreError(err)
	}
	var userID any
	if otp.UserID != nil {
		userID = *otp.UserID
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO email_otps (id, email, user_id, purpose, code_hash, expires_at, created_at, request_ip_hash, challenge_id)
VALUES (CAST(@id AS uuid), CAST(@email AS citext), CAST(@user_id AS uuid), @purpose, @code_hash, @expires_at, @created_at, @request_ip_hash, CAST(@challenge_id AS uuid))`,
		pgx.NamedArgs{
			"id":              otp.ID,
			"email":           otp.Email,
			"user_id":         userID,
			"purpose":         string(otp.Purpose),
			"code_hash":       otp.CodeHash,
			"expires_at":      otp.ExpiresAt,
			"created_at":      otp.CreatedAt,
			"request_ip_hash": otp.RequestIPHash,
			"challenge_id":    challengeID,
		}); err != nil {
		return mapStoreError(err)
	}
	return tx.Commit(ctx)
}

func (s *Store) GetEmailOTPByChallengeID(ctx context.Context, challengeID string) (auth.EmailOTP, error) {
	var otp auth.EmailOTP
	var purpose string
	var requestIP string
	var userID string
	var linkedChallengeID string
	err := s.pool.QueryRow(ctx, `
SELECT id::text, email::text, COALESCE(user_id::text, ''), purpose, code_hash, expires_at, attempts, consumed_at, created_at,
       COALESCE(request_ip_hash, ''), COALESCE(challenge_id::text, '')
FROM email_otps
WHERE challenge_id = CAST(@challenge_id AS uuid)
ORDER BY created_at DESC
LIMIT 1`, pgx.NamedArgs{"challenge_id": challengeID}).Scan(
		&otp.ID,
		&otp.Email,
		&userID,
		&purpose,
		&otp.CodeHash,
		&otp.ExpiresAt,
		&otp.Attempts,
		&otp.ConsumedAt,
		&otp.CreatedAt,
		&requestIP,
		&linkedChallengeID,
	)
	if err != nil {
		return auth.EmailOTP{}, mapStoreError(err)
	}
	otp.UserID = nullString(userID)
	otp.Purpose = auth.OTPPurpose(purpose)
	otp.RequestIPHash = requestIP
	otp.ChallengeID = nullString(linkedChallengeID)
	return otp, nil
}

func (s *Store) ReserveOTPAttempt(ctx context.Context, challengeID string, otpID string, maxAttempts int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
UPDATE auth_challenges SET attempts = attempts + 1
WHERE id = CAST(@id AS uuid) AND consumed_at IS NULL AND attempts < @max_attempts`,
		pgx.NamedArgs{"id": challengeID, "max_attempts": maxAttempts})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrConflict
	}
	tag, err = tx.Exec(ctx, `
UPDATE email_otps SET attempts = attempts + 1
WHERE id = CAST(@id AS uuid) AND consumed_at IS NULL AND attempts < @max_attempts`,
		pgx.NamedArgs{"id": otpID, "max_attempts": maxAttempts})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrConflict
	}
	return tx.Commit(ctx)
}

func (s *Store) CompleteLogin(ctx context.Context, params authapp.CompleteLoginParams) (auth.Session, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return auth.Session{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `UPDATE auth_challenges SET consumed_at = @now WHERE id = CAST(@id AS uuid) AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "id": params.ChallengeID})
	if err != nil {
		return auth.Session{}, mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return auth.Session{}, shared.ErrConflict
	}
	tag, err = tx.Exec(ctx, `UPDATE email_otps SET consumed_at = @now WHERE id = CAST(@id AS uuid) AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "id": params.OTPID})
	if err != nil {
		return auth.Session{}, mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return auth.Session{}, shared.ErrConflict
	}
	_, err = tx.Exec(ctx, `UPDATE users SET last_login_at = @now, updated_at = @now WHERE id = CAST(@id AS uuid)`,
		pgx.NamedArgs{"now": params.Now, "id": params.Session.UserID})
	if err != nil {
		return auth.Session{}, mapStoreError(err)
	}
	_, err = tx.Exec(ctx, `
INSERT INTO sessions (id, user_id, sid_hash, public_key_jwk, key_thumbprint, user_agent, ip_hash, created_at, last_seen_at, expires_at, elevated_until)
VALUES (CAST(@id AS uuid), CAST(@user_id AS uuid), @sid_hash, CAST(@public_key_jwk AS jsonb), @key_thumbprint, @user_agent, @ip_hash, @created_at, @last_seen_at, @expires_at, @elevated_until)`,
		pgx.NamedArgs{
			"id":             params.Session.ID,
			"user_id":        params.Session.UserID,
			"sid_hash":       params.SIDHash,
			"public_key_jwk": string(params.Session.PublicKeyJWK),
			"key_thumbprint": params.Session.KeyThumbprint,
			"user_agent":     params.Session.UserAgent,
			"ip_hash":        params.Session.IPHash,
			"created_at":     params.Session.CreatedAt,
			"last_seen_at":   params.Session.LastSeenAt,
			"expires_at":     params.Session.ExpiresAt,
			"elevated_until": params.Session.ElevatedUntil,
		})
	if err != nil {
		return auth.Session{}, mapStoreError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return auth.Session{}, err
	}
	return params.Session, nil
}

func (s *Store) CompleteStepUp(ctx context.Context, params authapp.CompleteStepUpParams) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
UPDATE auth_challenges SET consumed_at = @now
WHERE id = CAST(@id AS uuid) AND session_id = CAST(@session_id AS uuid) AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "id": params.ChallengeID, "session_id": params.SessionID})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrConflict
	}
	tag, err = tx.Exec(ctx, `UPDATE email_otps SET consumed_at = @now WHERE id = CAST(@id AS uuid) AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "id": params.OTPID})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrConflict
	}
	tag, err = tx.Exec(ctx, `UPDATE sessions SET elevated_until = @elevated_until WHERE id = CAST(@id AS uuid) AND revoked_at IS NULL`,
		pgx.NamedArgs{"elevated_until": params.ElevatedTo, "id": params.SessionID})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrNotFound
	}
	return tx.Commit(ctx)
}

func (s *Store) GetSessionBySIDHash(ctx context.Context, sidHash []byte) (auth.Session, error) {
	var session auth.Session
	var publicKey string
	var userAgent string
	var ipHash string
	err := s.pool.QueryRow(ctx, `
SELECT id::text, user_id::text, public_key_jwk::text, key_thumbprint, COALESCE(user_agent, ''), COALESCE(ip_hash, ''),
       created_at, last_seen_at, expires_at, elevated_until, rotated_at, revoked_at, revoked_reason
FROM sessions
WHERE sid_hash = @sid_hash`, pgx.NamedArgs{"sid_hash": sidHash}).Scan(
		&session.ID,
		&session.UserID,
		&publicKey,
		&session.KeyThumbprint,
		&userAgent,
		&ipHash,
		&session.CreatedAt,
		&session.LastSeenAt,
		&session.ExpiresAt,
		&session.ElevatedUntil,
		&session.RotatedAt,
		&session.RevokedAt,
		&session.RevokedReason,
	)
	if err != nil {
		return auth.Session{}, mapStoreError(err)
	}
	session.PublicKeyJWK = []byte(publicKey)
	session.UserAgent = userAgent
	session.IPHash = ipHash
	return session, nil
}

func (s *Store) TouchSession(ctx context.Context, sessionID string, now time.Time) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET last_seen_at = @now WHERE id = CAST(@id AS uuid)`,
		pgx.NamedArgs{"now": now, "id": sessionID})
	return mapStoreError(err)
}

func (s *Store) RevokeSession(ctx context.Context, sessionID string, now time.Time, reason string) error {
	_, err := s.pool.Exec(ctx, `
UPDATE sessions SET revoked_at = @now, revoked_reason = @reason
WHERE id = CAST(@id AS uuid) AND revoked_at IS NULL`,
		pgx.NamedArgs{"now": now, "reason": reason, "id": sessionID})
	return mapStoreError(err)
}

func (s *Store) RecordProofJTI(ctx context.Context, keyThumbprint string, jti string, expiresAt time.Time) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
INSERT INTO proof_replays (key_thumbprint, jti, expires_at)
VALUES (@key_thumbprint, @jti, @expires_at)
ON CONFLICT (key_thumbprint, jti) DO NOTHING`,
		pgx.NamedArgs{"key_thumbprint": keyThumbprint, "jti": jti, "expires_at": expiresAt})
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (s *Store) ListSessionsByUser(ctx context.Context, userID string) ([]auth.Session, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id::text, user_id::text, public_key_jwk::text, key_thumbprint, COALESCE(user_agent, ''), COALESCE(ip_hash, ''),
       created_at, last_seen_at, expires_at, elevated_until, rotated_at, revoked_at, revoked_reason
FROM sessions
WHERE user_id = CAST(@user_id AS uuid) AND revoked_at IS NULL
ORDER BY last_seen_at DESC`, pgx.NamedArgs{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]auth.Session, 0)
	for rows.Next() {
		var session auth.Session
		var publicKey string
		var userAgent string
		var ipHash string
		if err := rows.Scan(&session.ID, &session.UserID, &publicKey, &session.KeyThumbprint, &userAgent, &ipHash,
			&session.CreatedAt, &session.LastSeenAt, &session.ExpiresAt, &session.ElevatedUntil, &session.RotatedAt, &session.RevokedAt, &session.RevokedReason); err != nil {
			return nil, err
		}
		session.PublicKeyJWK = []byte(publicKey)
		session.UserAgent = userAgent
		session.IPHash = ipHash
		items = append(items, session)
	}
	return items, rows.Err()
}

func (s *Store) RevokeUserSession(ctx context.Context, userID string, sessionID string, now time.Time, reason string) error {
	tag, err := s.pool.Exec(ctx, `
UPDATE sessions SET revoked_at = @now, revoked_reason = @reason
WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid) AND revoked_at IS NULL`,
		pgx.NamedArgs{"now": now, "reason": reason, "id": sessionID, "user_id": userID})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrNotFound
	}
	return nil
}

func (s *Store) RevokeAllUserSessionsExcept(ctx context.Context, userID string, keepSessionID *string, now time.Time, reason string) error {
	var keep any
	if keepSessionID != nil {
		keep = *keepSessionID
	}
	_, err := s.pool.Exec(ctx, `
UPDATE sessions SET revoked_at = @now, revoked_reason = @reason
WHERE user_id = CAST(@user_id AS uuid) AND revoked_at IS NULL
  AND (CAST(@keep_session_id AS uuid) IS NULL OR id <> CAST(@keep_session_id AS uuid))`,
		pgx.NamedArgs{"now": now, "reason": reason, "user_id": userID, "keep_session_id": keep})
	return mapStoreError(err)
}

func (s *Store) CompletePasswordReset(ctx context.Context, params authapp.CompletePasswordResetParams) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
UPDATE auth_challenges SET consumed_at = @now
WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid) AND purpose = 'reset_password' AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "id": params.ChallengeID, "user_id": params.UserID})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrConflict
	}
	tag, err = tx.Exec(ctx, `UPDATE email_otps SET consumed_at = @now WHERE id = CAST(@id AS uuid) AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "id": params.OTPID})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrConflict
	}
	tag, err = tx.Exec(ctx, `
UPDATE recovery_codes SET used_at = @now
WHERE user_id = CAST(@user_id AS uuid) AND code_hash = @code_hash AND used_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "user_id": params.UserID, "code_hash": params.RecoveryHash})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return authapp.ErrInvalidRecovery
	}
	_, err = tx.Exec(ctx, `UPDATE users SET password_hash = @password_hash, updated_at = @now WHERE id = CAST(@id AS uuid)`,
		pgx.NamedArgs{"password_hash": params.NewPasswordHash, "now": params.Now, "id": params.UserID})
	if err != nil {
		return mapStoreError(err)
	}
	_, err = tx.Exec(ctx, `
UPDATE sessions SET revoked_at = @now, revoked_reason = 'password_reset'
WHERE user_id = CAST(@user_id AS uuid) AND revoked_at IS NULL`,
		pgx.NamedArgs{"now": params.Now, "user_id": params.UserID})
	if err != nil {
		return mapStoreError(err)
	}
	return tx.Commit(ctx)
}

func (s *Store) CleanupExpired(ctx context.Context, now time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM proof_replays WHERE expires_at <= @now`, pgx.NamedArgs{"now": now}); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM email_otps WHERE expires_at <= @now`, pgx.NamedArgs{"now": now}); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM auth_challenges WHERE expires_at <= @now`, pgx.NamedArgs{"now": now}); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
DELETE FROM sessions
WHERE expires_at <= @now OR revoked_at IS NOT NULL OR last_seen_at <= @idle_cutoff`,
		pgx.NamedArgs{"now": now, "idle_cutoff": now.Add(-auth.SessionIdleTimeout)}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) CountRecentOTPs(ctx context.Context, email string, purpose auth.OTPPurpose, since time.Time) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `
SELECT COUNT(*)::int FROM email_otps
WHERE email = CAST(@email AS citext) AND purpose = @purpose AND created_at > @since`,
		pgx.NamedArgs{"email": email, "purpose": string(purpose), "since": since}).Scan(&count)
	if err != nil {
		return 0, mapStoreError(err)
	}
	return count, nil
}

func (s *Store) InvalidatePendingChallenges(ctx context.Context, email string, purpose auth.OTPPurpose, now time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
UPDATE auth_challenges SET consumed_at = @now
WHERE email = CAST(@email AS citext) AND purpose = @purpose AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": now, "email": email, "purpose": string(purpose)}); err != nil {
		return mapStoreError(err)
	}
	if _, err := tx.Exec(ctx, `
UPDATE email_otps SET consumed_at = @now
WHERE email = CAST(@email AS citext) AND purpose = @purpose AND consumed_at IS NULL`,
		pgx.NamedArgs{"now": now, "email": email, "purpose": string(purpose)}); err != nil {
		return mapStoreError(err)
	}
	return tx.Commit(ctx)
}
