package auth

import (
	"time"
	"unicode/utf8"

	"kkib/backend/internal/domain/shared"
)

type Role string
type UserStatus string
type OTPPurpose string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"

	UserStatusActive   UserStatus = "active"
	UserStatusDisabled UserStatus = "disabled"

	PurposeLogin         OTPPurpose = "login"
	PurposeSignup        OTPPurpose = "signup"
	PurposeResetPassword OTPPurpose = "reset_password"
	PurposeReauth        OTPPurpose = "reauth"
	PurposeChangeEmail   OTPPurpose = "change_email"

	OTPDigits           = 6
	OTPExpiry           = 5 * time.Minute
	OTPMaxAttempts      = 5
	OTPResendCooldown   = 60 * time.Second
	SessionIdleTimeout  = 7 * 24 * time.Hour
	SessionAbsoluteTTL  = 30 * 24 * time.Hour
	StepUpDuration      = 15 * time.Minute
	PasswordMinRunes    = 12
	PasswordMaxBytes    = 1024
	InviteDefaultExpiry = 7 * 24 * time.Hour
	RecoveryCodeCount   = 10
	ProofMaxSkew        = 60 * time.Second
	ProofReplayTTL      = 120 * time.Second
	ProofMaxJTILen      = 128
	SessionIDBytes      = 32
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
	Role         Role
	Status       UserStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
	LastLoginAt  *time.Time
}

func (u User) Active() bool {
	return u.Status == UserStatusActive
}

type Session struct {
	ID            string
	UserID        string
	PublicKeyJWK  []byte
	KeyThumbprint string
	UserAgent     string
	IPHash        string
	CreatedAt     time.Time
	LastSeenAt    time.Time
	ExpiresAt     time.Time
	ElevatedUntil *time.Time
	RotatedAt     *time.Time
	RevokedAt     *time.Time
	RevokedReason *string
}

func (s Session) ActiveAt(now time.Time) bool {
	if s.RevokedAt != nil || !now.Before(s.ExpiresAt) {
		return false
	}
	return now.Before(s.LastSeenAt.Add(SessionIdleTimeout))
}

func (s Session) ElevatedAt(now time.Time) bool {
	return s.ElevatedUntil != nil && now.Before(*s.ElevatedUntil)
}

func ValidRole(role Role) bool {
	return role == RoleAdmin || role == RoleUser
}

func ValidStatus(status UserStatus) bool {
	return status == UserStatusActive || status == UserStatusDisabled
}

func ValidPurpose(purpose OTPPurpose) bool {
	switch purpose {
	case PurposeLogin, PurposeSignup, PurposeResetPassword, PurposeReauth, PurposeChangeEmail:
		return true
	default:
		return false
	}
}

func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < PasswordMinRunes || len(password) > PasswordMaxBytes {
		return &shared.ValidationError{Field: "password", Rule: "invalid"}
	}
	return nil
}

type Invite struct {
	ID        string
	Email     *string
	Role      Role
	CreatedBy string
	ExpiresAt time.Time
	UsedAt    *time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type AuthChallenge struct {
	ID                  string
	Email               string
	UserID              *string
	Purpose             OTPPurpose
	PublicKeyJWK        []byte
	KeyThumbprint       *string
	PendingPasswordHash *string
	SessionID           *string
	InviteID            *string
	ExpiresAt           time.Time
	Attempts            int
	ConsumedAt          *time.Time
	CreatedAt           time.Time
}

type EmailOTP struct {
	ID            string
	Email         string
	UserID        *string
	Purpose       OTPPurpose
	CodeHash      []byte
	ExpiresAt     time.Time
	Attempts      int
	ConsumedAt    *time.Time
	CreatedAt     time.Time
	RequestIPHash string
	ChallengeID   *string
}

type RecoveryCode struct {
	ID        string
	UserID    string
	BatchID   string
	CodeHash  []byte
	UsedAt    *time.Time
	CreatedAt time.Time
}
