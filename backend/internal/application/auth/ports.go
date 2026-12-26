package authapp

import (
	"context"
	"time"

	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/category"
)

type Clock interface {
	Now() time.Time
}

type PasswordHasher interface {
	Hash(plain string) (string, error)
	Verify(plain string, encoded string) (bool, error)
}

type CodeHasher interface {
	Hash(value string) []byte
	Equal(hash []byte, value string) bool
}

type Mailer interface {
	SendOTP(ctx context.Context, to string, purpose auth.OTPPurpose, code string, expiresAt time.Time) error
}

type TokenGenerator interface {
	OTP() (string, error)
	Token(bytes int) (string, error)
}

type VerifiedProof struct {
	Thumbprint string
	JTI        string
}

type ProofVerifier interface {
	Verify(token string, method string, expectedURL string, now time.Time, maxSkew time.Duration, maxJTILen int) (VerifiedProof, error)
	Thumbprint(rawJWK []byte) (string, error)
}

type SignupSetup struct {
	User               auth.User
	Categories         []category.Seed
	RecoveryBatchID    string
	RecoveryCodeHashes [][]byte
}

type CompleteSignupParams struct {
	SignupSetup
	ChallengeID string
	OTPID       string
	InviteID    *string
	Now         time.Time
}

type CompleteLoginParams struct {
	ChallengeID string
	OTPID       string
	Session     auth.Session
	SIDHash     []byte
	Now         time.Time
}

type CompleteStepUpParams struct {
	ChallengeID string
	OTPID       string
	SessionID   string
	Now         time.Time
	ElevatedTo  time.Time
}

type CompletePasswordResetParams struct {
	ChallengeID     string
	OTPID           string
	UserID          string
	RecoveryHash    []byte
	NewPasswordHash string
	Now             time.Time
}

type Store interface {
	GetUserByEmail(ctx context.Context, email string) (auth.User, error)
	GetUserByID(ctx context.Context, id string) (auth.User, error)
	CreateUserWithSetup(ctx context.Context, setup SignupSetup, now time.Time) (auth.User, error)
	CompleteSignup(ctx context.Context, params CompleteSignupParams) (auth.User, error)

	CreateInvite(ctx context.Context, invite auth.Invite, codeHash []byte) error
	GetInviteByID(ctx context.Context, id string) (auth.Invite, error)
	GetValidInviteByHash(ctx context.Context, codeHash []byte, now time.Time) (auth.Invite, error)

	CreateChallenge(ctx context.Context, challenge auth.AuthChallenge) error
	GetChallengeByID(ctx context.Context, id string) (auth.AuthChallenge, error)
	CreateEmailOTP(ctx context.Context, otp auth.EmailOTP) error
	ReplaceChallengeOTP(ctx context.Context, challengeID string, otp auth.EmailOTP, expiresAt time.Time, now time.Time) error
	GetEmailOTPByChallengeID(ctx context.Context, challengeID string) (auth.EmailOTP, error)
	IncrementOTPAttempts(ctx context.Context, challengeID string, otpID string, now time.Time) (int, error)
	CompleteLogin(ctx context.Context, params CompleteLoginParams) (auth.Session, error)
	CompleteStepUp(ctx context.Context, params CompleteStepUpParams) error
	CompletePasswordReset(ctx context.Context, params CompletePasswordResetParams) error

	GetSessionBySIDHash(ctx context.Context, sidHash []byte) (auth.Session, error)
	TouchSession(ctx context.Context, id string, now time.Time) error
	RevokeSession(ctx context.Context, id string, now time.Time, reason string) error
	ListSessionsByUser(ctx context.Context, userID string) ([]auth.Session, error)
	RevokeUserSession(ctx context.Context, userID string, sessionID string, now time.Time, reason string) error
	RevokeAllUserSessionsExcept(ctx context.Context, userID string, keepSessionID *string, now time.Time, reason string) error

	RecordProofJTI(ctx context.Context, keyThumbprint string, jti string, expiresAt time.Time) (bool, error)
	CountRecentOTPs(ctx context.Context, email string, purpose auth.OTPPurpose, since time.Time) (int, error)
	InvalidatePendingChallenges(ctx context.Context, email string, purpose auth.OTPPurpose, now time.Time) error
}
