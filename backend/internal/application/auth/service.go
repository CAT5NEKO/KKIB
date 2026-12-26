package authapp

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/category"
	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/domain/shared/textnorm"
	"kkib/backend/internal/platform/id"
)

const (
	recoveryCodeBytes = 10
	sessionTokenBytes = 32
	inviteTokenBytes  = 16
)

const (
	otpCooldownWindow = time.Minute
	otpWindow         = 10 * time.Minute
	otpWindowLimit    = 5
)

type Service struct {
	store     Store
	passwords PasswordHasher
	codes     CodeHasher
	mailer    Mailer
	clock     Clock
	tokens    TokenGenerator
	proofs    ProofVerifier
	publicURL string
}

func NewService(store Store, passwords PasswordHasher, codes CodeHasher, mailer Mailer, clock Clock, tokens TokenGenerator, proofs ProofVerifier, publicURL string) *Service {
	return &Service{
		store:     store,
		passwords: passwords,
		codes:     codes,
		mailer:    mailer,
		clock:     clock,
		tokens:    tokens,
		proofs:    proofs,
		publicURL: strings.TrimRight(publicURL, "/"),
	}
}

type ChallengeResponse struct {
	ChallengeID  string
	OTPExpiresIn int
	ResendAfter  int
}

type SignupStartInput struct {
	InviteCode string
	Email      string
	Password   string
}

type SignupStartResult struct {
	ChallengeResponse
}

func (s *Service) SignupStart(ctx context.Context, input SignupStartInput) (SignupStartResult, error) {
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return SignupStartResult{}, err
	}
	if err := auth.ValidatePassword(input.Password); err != nil {
		return SignupStartResult{}, err
	}
	inviteHash := s.codes.Hash(normalizeCode(input.InviteCode))
	now := s.clock.Now()
	if err := s.ensureOTPAllowed(ctx, email, auth.PurposeSignup, now); err != nil {
		return SignupStartResult{}, err
	}
	invite, err := s.store.GetValidInviteByHash(ctx, inviteHash, now)
	if errors.Is(err, shared.ErrNotFound) {
		return SignupStartResult{}, ErrInvalidInvite
	}
	if err != nil {
		return SignupStartResult{}, err
	}
	if invite.Email != nil && *invite.Email != email {
		return SignupStartResult{}, ErrInvalidInvite
	}
	passwordHash, err := s.passwords.Hash(input.Password)
	if err != nil {
		return SignupStartResult{}, err
	}
	otp, err := s.tokens.OTP()
	if err != nil {
		return SignupStartResult{}, err
	}
	now = s.clock.Now()
	if err := s.store.InvalidatePendingChallenges(ctx, email, auth.PurposeSignup, now); err != nil {
		return SignupStartResult{}, err
	}
	expiresAt := now.Add(auth.OTPExpiry)
	challengeID := id.NewUUID()
	challenge := auth.AuthChallenge{
		ID:                  challengeID,
		Email:               email,
		Purpose:             auth.PurposeSignup,
		PendingPasswordHash: &passwordHash,
		InviteID:            &invite.ID,
		ExpiresAt:           expiresAt,
		CreatedAt:           now,
	}
	if err := s.store.CreateChallenge(ctx, challenge); err != nil {
		return SignupStartResult{}, err
	}
	otpRecord := auth.EmailOTP{
		ID:          id.NewUUID(),
		Email:       email,
		Purpose:     auth.PurposeSignup,
		CodeHash:    s.codes.Hash(otp),
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
		ChallengeID: &challengeID,
	}
	if err := s.store.CreateEmailOTP(ctx, otpRecord); err != nil {
		return SignupStartResult{}, err
	}
	if err := s.mailer.SendOTP(ctx, email, auth.PurposeSignup, otp, expiresAt); err != nil {
		return SignupStartResult{}, err
	}
	return SignupStartResult{ChallengeResponse: challengeResponse(challengeID)}, nil
}

type SignupResult struct {
	User          auth.User
	RecoveryCodes []string
}

func (s *Service) SignupVerify(ctx context.Context, challengeID string, otp string) (SignupResult, error) {
	if !validOTPFormat(otp) {
		return SignupResult{}, ErrInvalidOTP
	}
	now := s.clock.Now()
	challenge, otpRecord, err := s.loadChallengeOTP(ctx, challengeID, auth.PurposeSignup, now)
	if err != nil {
		return SignupResult{}, err
	}
	if !s.codes.Equal(otpRecord.CodeHash, otp) {
		if _, err := s.store.IncrementOTPAttempts(ctx, challenge.ID, otpRecord.ID, now); err != nil {
			return SignupResult{}, err
		}
		return SignupResult{}, ErrInvalidOTP
	}
	if challenge.InviteID == nil {
		return SignupResult{}, ErrInvalidInvite
	}
	invite, err := s.store.GetInviteByID(ctx, *challenge.InviteID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return SignupResult{}, ErrInvalidInvite
		}
		return SignupResult{}, err
	}
	if challenge.PendingPasswordHash == nil {
		return SignupResult{}, ErrInvalidChallenge
	}
	recoveryCodes, recoveryHashes, err := s.generateRecoveryCodes()
	if err != nil {
		return SignupResult{}, err
	}
	user := auth.User{
		ID:           id.NewUUID(),
		Email:        challenge.Email,
		PasswordHash: *challenge.PendingPasswordHash,
		Role:         invite.Role,
		Status:       auth.UserStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	params := CompleteSignupParams{
		SignupSetup: SignupSetup{
			User:               user,
			Categories:         category.SeedCategories(),
			RecoveryBatchID:    id.NewUUID(),
			RecoveryCodeHashes: recoveryHashes,
		},
		ChallengeID: challenge.ID,
		OTPID:       otpRecord.ID,
		InviteID:    challenge.InviteID,
		Now:         now,
	}
	created, err := s.store.CompleteSignup(ctx, params)
	if err != nil {
		return SignupResult{}, err
	}
	return SignupResult{User: created, RecoveryCodes: recoveryCodes}, nil
}

type LoginStartInput struct {
	Email        string
	Password     string
	PublicKeyJWK []byte
}

func (s *Service) LoginStart(ctx context.Context, input LoginStartInput) (ChallengeResponse, error) {
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return ChallengeResponse{}, ErrInvalidCredentials
	}
	now := s.clock.Now()
	user, err := s.store.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return challengeResponse(id.NewUUID()), nil
		}
		return ChallengeResponse{}, err
	}
	if !user.Active() {
		return challengeResponse(id.NewUUID()), nil
	}
	ok, err := s.passwords.Verify(input.Password, user.PasswordHash)
	if err != nil || !ok {
		return challengeResponse(id.NewUUID()), nil
	}
	thumbprint, err := s.proofs.Thumbprint(input.PublicKeyJWK)
	if err != nil {
		return ChallengeResponse{}, &shared.ValidationError{Field: "public_key_jwk", Rule: "invalid"}
	}
	if err := s.ensureOTPAllowed(ctx, email, auth.PurposeLogin, now); err != nil {
		return ChallengeResponse{}, err
	}
	otp, err := s.tokens.OTP()
	if err != nil {
		return ChallengeResponse{}, err
	}
	now = s.clock.Now()
	if err := s.store.InvalidatePendingChallenges(ctx, email, auth.PurposeLogin, now); err != nil {
		return ChallengeResponse{}, err
	}
	expiresAt := now.Add(auth.OTPExpiry)
	challengeID := id.NewUUID()
	challenge := auth.AuthChallenge{
		ID:            challengeID,
		Email:         email,
		UserID:        &user.ID,
		Purpose:       auth.PurposeLogin,
		PublicKeyJWK:  input.PublicKeyJWK,
		KeyThumbprint: &thumbprint,
		ExpiresAt:     expiresAt,
		CreatedAt:     now,
	}
	if err := s.store.CreateChallenge(ctx, challenge); err != nil {
		return ChallengeResponse{}, err
	}
	otpRecord := auth.EmailOTP{
		ID:          id.NewUUID(),
		Email:       email,
		UserID:      &user.ID,
		Purpose:     auth.PurposeLogin,
		CodeHash:    s.codes.Hash(otp),
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
		ChallengeID: &challengeID,
	}
	if err := s.store.CreateEmailOTP(ctx, otpRecord); err != nil {
		return ChallengeResponse{}, err
	}
	if err := s.mailer.SendOTP(ctx, email, auth.PurposeLogin, otp, expiresAt); err != nil {
		return ChallengeResponse{}, err
	}
	return challengeResponse(challengeID), nil
}

type LoginResult struct {
	User      auth.User
	Session   auth.Session
	SessionID string
}

func (s *Service) LoginVerify(ctx context.Context, challengeID string, otp string, userAgent string, ipHash string) (LoginResult, error) {
	if !validOTPFormat(otp) {
		return LoginResult{}, ErrInvalidOTP
	}
	now := s.clock.Now()
	challenge, otpRecord, err := s.loadChallengeOTP(ctx, challengeID, auth.PurposeLogin, now)
	if err != nil {
		return LoginResult{}, err
	}
	if !s.codes.Equal(otpRecord.CodeHash, otp) {
		if _, err := s.store.IncrementOTPAttempts(ctx, challenge.ID, otpRecord.ID, now); err != nil {
			return LoginResult{}, err
		}
		return LoginResult{}, ErrInvalidOTP
	}
	if challenge.UserID == nil || len(challenge.PublicKeyJWK) == 0 || challenge.KeyThumbprint == nil {
		return LoginResult{}, ErrInvalidChallenge
	}
	user, err := s.store.GetUserByID(ctx, *challenge.UserID)
	if err != nil || !user.Active() {
		return LoginResult{}, ErrInvalidCredentials
	}
	rawSID, err := s.tokens.Token(sessionTokenBytes)
	if err != nil {
		return LoginResult{}, err
	}
	sidHash := hashToken(rawSID)
	elevatedUntil := now.Add(auth.StepUpDuration)
	session := auth.Session{
		ID:            id.NewUUID(),
		UserID:        user.ID,
		PublicKeyJWK:  challenge.PublicKeyJWK,
		KeyThumbprint: *challenge.KeyThumbprint,
		UserAgent:     userAgent,
		IPHash:        ipHash,
		CreatedAt:     now,
		LastSeenAt:    now,
		ExpiresAt:     now.Add(auth.SessionAbsoluteTTL),
		ElevatedUntil: &elevatedUntil,
	}
	created, err := s.store.CompleteLogin(ctx, CompleteLoginParams{
		ChallengeID: challenge.ID,
		OTPID:       otpRecord.ID,
		Session:     session,
		SIDHash:     sidHash,
		Now:         now,
	})
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{User: user, Session: created, SessionID: rawSID}, nil
}

func (s *Service) PasswordResetStart(ctx context.Context, emailInput string) (ChallengeResponse, error) {
	email, err := normalizeEmail(emailInput)
	if err != nil {
		return ChallengeResponse{}, err
	}
	now := s.clock.Now()
	user, err := s.store.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return challengeResponse(id.NewUUID()), nil
		}
		return ChallengeResponse{}, err
	}
	if !user.Active() {
		return challengeResponse(id.NewUUID()), nil
	}
	if err := s.ensureOTPAllowed(ctx, email, auth.PurposeResetPassword, now); err != nil {
		return ChallengeResponse{}, err
	}
	otp, err := s.tokens.OTP()
	if err != nil {
		return ChallengeResponse{}, err
	}
	if err := s.store.InvalidatePendingChallenges(ctx, email, auth.PurposeResetPassword, now); err != nil {
		return ChallengeResponse{}, err
	}
	expiresAt := now.Add(auth.OTPExpiry)
	challengeID := id.NewUUID()
	if err := s.store.CreateChallenge(ctx, auth.AuthChallenge{
		ID:        challengeID,
		Email:     email,
		UserID:    &user.ID,
		Purpose:   auth.PurposeResetPassword,
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}); err != nil {
		return ChallengeResponse{}, err
	}
	if err := s.store.CreateEmailOTP(ctx, auth.EmailOTP{
		ID:          id.NewUUID(),
		Email:       email,
		UserID:      &user.ID,
		Purpose:     auth.PurposeResetPassword,
		CodeHash:    s.codes.Hash(otp),
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
		ChallengeID: &challengeID,
	}); err != nil {
		return ChallengeResponse{}, err
	}
	if err := s.mailer.SendOTP(ctx, email, auth.PurposeResetPassword, otp, expiresAt); err != nil {
		return ChallengeResponse{}, err
	}
	return challengeResponse(challengeID), nil
}

func (s *Service) PasswordResetComplete(ctx context.Context, challengeID string, otp string, recoveryCode string, newPassword string) error {
	if !validOTPFormat(otp) {
		return ErrInvalidOTP
	}
	if err := auth.ValidatePassword(newPassword); err != nil {
		return err
	}
	now := s.clock.Now()
	challenge, otpRecord, err := s.loadChallengeOTP(ctx, challengeID, auth.PurposeResetPassword, now)
	if err != nil {
		return err
	}
	if challenge.UserID == nil {
		return ErrInvalidChallenge
	}
	if !s.codes.Equal(otpRecord.CodeHash, otp) {
		if _, err := s.store.IncrementOTPAttempts(ctx, challenge.ID, otpRecord.ID, now); err != nil {
			return err
		}
		return ErrInvalidOTP
	}
	normalizedCode := normalizeCode(recoveryCode)
	if normalizedCode == "" {
		return ErrInvalidRecovery
	}
	newHash, err := s.passwords.Hash(newPassword)
	if err != nil {
		return err
	}
	return s.store.CompletePasswordReset(ctx, CompletePasswordResetParams{
		ChallengeID:     challenge.ID,
		OTPID:           otpRecord.ID,
		UserID:          *challenge.UserID,
		RecoveryHash:    s.codes.Hash(normalizedCode),
		NewPasswordHash: newHash,
		Now:             now,
	})
}

type Authenticated struct {
	User    auth.User
	Session auth.Session
	Now     time.Time
}

func (s *Service) Authenticate(ctx context.Context, rawSID string, proofToken string, method string, requestURL string) (Authenticated, error) {
	if rawSID == "" || proofToken == "" {
		return Authenticated{}, shared.ErrUnauthenticated
	}
	now := s.clock.Now()
	session, err := s.store.GetSessionBySIDHash(ctx, hashToken(rawSID))
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return Authenticated{}, shared.ErrUnauthenticated
		}
		return Authenticated{}, err
	}
	if !session.ActiveAt(now) {
		return Authenticated{}, shared.ErrUnauthenticated
	}
	verified, err := s.proofs.Verify(proofToken, method, requestURL, now, auth.ProofMaxSkew, auth.ProofMaxJTILen)
	if err != nil || verified.Thumbprint != session.KeyThumbprint {
		return Authenticated{}, shared.ErrUnauthenticated
	}
	recorded, err := s.store.RecordProofJTI(ctx, verified.Thumbprint, verified.JTI, now.Add(auth.ProofReplayTTL))
	if err != nil {
		return Authenticated{}, err
	}
	if !recorded {
		return Authenticated{}, shared.ErrUnauthenticated
	}
	user, err := s.store.GetUserByID(ctx, session.UserID)
	if err != nil || !user.Active() {
		return Authenticated{}, shared.ErrUnauthenticated
	}
	if err := s.store.TouchSession(ctx, session.ID, now); err != nil {
		return Authenticated{}, err
	}
	session.LastSeenAt = now
	return Authenticated{User: user, Session: session, Now: now}, nil
}

func (s *Service) Logout(ctx context.Context, sessionID string) error {
	return s.store.RevokeSession(ctx, sessionID, s.clock.Now(), "logout")
}

func (s *Service) ListSessions(ctx context.Context, userID string) ([]auth.Session, error) {
	return s.store.ListSessionsByUser(ctx, userID)
}

func (s *Service) RevokeUserSession(ctx context.Context, userID string, targetSessionID string) error {
	return s.store.RevokeUserSession(ctx, userID, targetSessionID, s.clock.Now(), "revoked_by_user")
}

func (s *Service) RevokeOtherSessions(ctx context.Context, userID string, currentSessionID string) error {
	return s.store.RevokeAllUserSessionsExcept(ctx, userID, &currentSessionID, s.clock.Now(), "revoked_by_user")
}

func (s *Service) RevokeAllSessions(ctx context.Context, userID string) error {
	return s.store.RevokeAllUserSessionsExcept(ctx, userID, nil, s.clock.Now(), "revoked_by_user")
}

type StepUpStartResult struct {
	ChallengeResponse
}

func (s *Service) StepUpStart(ctx context.Context, authenticated Authenticated, password string) (StepUpStartResult, error) {
	ok, err := s.passwords.Verify(password, authenticated.User.PasswordHash)
	if err != nil || !ok {
		return StepUpStartResult{}, ErrInvalidCredentials
	}
	now := s.clock.Now()
	if err := s.ensureOTPAllowed(ctx, authenticated.User.Email, auth.PurposeReauth, now); err != nil {
		return StepUpStartResult{}, err
	}
	otp, err := s.tokens.OTP()
	if err != nil {
		return StepUpStartResult{}, err
	}
	if err := s.store.InvalidatePendingChallenges(ctx, authenticated.User.Email, auth.PurposeReauth, now); err != nil {
		return StepUpStartResult{}, err
	}
	expiresAt := now.Add(auth.OTPExpiry)
	challengeID := id.NewUUID()
	challenge := auth.AuthChallenge{
		ID:        challengeID,
		Email:     authenticated.User.Email,
		UserID:    &authenticated.User.ID,
		Purpose:   auth.PurposeReauth,
		SessionID: &authenticated.Session.ID,
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}
	if err := s.store.CreateChallenge(ctx, challenge); err != nil {
		return StepUpStartResult{}, err
	}
	otpRecord := auth.EmailOTP{
		ID:          id.NewUUID(),
		Email:       authenticated.User.Email,
		UserID:      &authenticated.User.ID,
		Purpose:     auth.PurposeReauth,
		CodeHash:    s.codes.Hash(otp),
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
		ChallengeID: &challengeID,
	}
	if err := s.store.CreateEmailOTP(ctx, otpRecord); err != nil {
		return StepUpStartResult{}, err
	}
	if err := s.mailer.SendOTP(ctx, authenticated.User.Email, auth.PurposeReauth, otp, expiresAt); err != nil {
		return StepUpStartResult{}, err
	}
	return StepUpStartResult{ChallengeResponse: challengeResponse(challengeID)}, nil
}

func (s *Service) StepUpVerify(ctx context.Context, sessionID string, challengeID string, otp string) (time.Time, error) {
	if !validOTPFormat(otp) {
		return time.Time{}, ErrInvalidOTP
	}
	now := s.clock.Now()
	challenge, otpRecord, err := s.loadChallengeOTP(ctx, challengeID, auth.PurposeReauth, now)
	if err != nil {
		return time.Time{}, err
	}
	if challenge.SessionID == nil || *challenge.SessionID != sessionID {
		return time.Time{}, ErrInvalidChallenge
	}
	if !s.codes.Equal(otpRecord.CodeHash, otp) {
		if _, err := s.store.IncrementOTPAttempts(ctx, challenge.ID, otpRecord.ID, now); err != nil {
			return time.Time{}, err
		}
		return time.Time{}, ErrInvalidOTP
	}
	elevatedTo := now.Add(auth.StepUpDuration)
	if err := s.store.CompleteStepUp(ctx, CompleteStepUpParams{
		ChallengeID: challenge.ID,
		OTPID:       otpRecord.ID,
		SessionID:   sessionID,
		Now:         now,
		ElevatedTo:  elevatedTo,
	}); err != nil {
		return time.Time{}, err
	}
	return elevatedTo, nil
}

func (s *Service) ResendOTP(ctx context.Context, challengeID string) (ChallengeResponse, error) {
	if challengeID == "" {
		return ChallengeResponse{}, ErrInvalidChallenge
	}
	now := s.clock.Now()
	challenge, err := s.store.GetChallengeByID(ctx, challengeID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return ChallengeResponse{}, ErrInvalidChallenge
		}
		return ChallengeResponse{}, err
	}
	if challenge.ConsumedAt != nil || !now.Before(challenge.ExpiresAt) || challenge.Attempts >= auth.OTPMaxAttempts {
		return ChallengeResponse{}, ErrInvalidChallenge
	}
	if err := s.validateResendTarget(ctx, challenge, now); err != nil {
		return ChallengeResponse{}, err
	}
	if err := s.ensureOTPAllowed(ctx, challenge.Email, challenge.Purpose, now); err != nil {
		return ChallengeResponse{}, err
	}
	otp, err := s.tokens.OTP()
	if err != nil {
		return ChallengeResponse{}, err
	}
	expiresAt := now.Add(auth.OTPExpiry)
	otpRecord := auth.EmailOTP{
		ID:          id.NewUUID(),
		Email:       challenge.Email,
		UserID:      challenge.UserID,
		Purpose:     challenge.Purpose,
		CodeHash:    s.codes.Hash(otp),
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
		ChallengeID: &challenge.ID,
	}
	if err := s.store.ReplaceChallengeOTP(ctx, challenge.ID, otpRecord, expiresAt, now); err != nil {
		if errors.Is(err, shared.ErrConflict) {
			return ChallengeResponse{}, ErrInvalidChallenge
		}
		return ChallengeResponse{}, err
	}
	if err := s.mailer.SendOTP(ctx, challenge.Email, challenge.Purpose, otp, expiresAt); err != nil {
		return ChallengeResponse{}, err
	}
	return challengeResponse(challenge.ID), nil
}

func (s *Service) validateResendTarget(ctx context.Context, challenge auth.AuthChallenge, now time.Time) error {
	switch challenge.Purpose {
	case auth.PurposeSignup:
		if challenge.InviteID == nil {
			return ErrInvalidChallenge
		}
		invite, err := s.store.GetInviteByID(ctx, *challenge.InviteID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return ErrInvalidChallenge
			}
			return err
		}
		if invite.UsedAt != nil || invite.RevokedAt != nil || !now.Before(invite.ExpiresAt) {
			return ErrInvalidChallenge
		}
	case auth.PurposeLogin, auth.PurposeResetPassword, auth.PurposeReauth:
		if challenge.UserID == nil {
			return ErrInvalidChallenge
		}
		if challenge.Purpose == auth.PurposeReauth && challenge.SessionID == nil {
			return ErrInvalidChallenge
		}
		user, err := s.store.GetUserByID(ctx, *challenge.UserID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return ErrInvalidChallenge
			}
			return err
		}
		if !user.Active() {
			return ErrInvalidChallenge
		}
	default:
		return ErrInvalidChallenge
	}
	return nil
}

func (s *Service) CreateInvite(ctx context.Context, createdBy string, email *string, role auth.Role, expiresAt time.Time) (string, auth.Invite, error) {
	if !auth.ValidRole(role) {
		return "", auth.Invite{}, &shared.ValidationError{Field: "role", Rule: "invalid"}
	}
	var normalizedEmail *string
	if email != nil && strings.TrimSpace(*email) != "" {
		normalized, err := normalizeEmail(*email)
		if err != nil {
			return "", auth.Invite{}, err
		}
		normalizedEmail = &normalized
	}
	now := s.clock.Now()
	if !expiresAt.After(now) {
		return "", auth.Invite{}, &shared.ValidationError{Field: "expires_at", Rule: "invalid"}
	}
	token, err := s.tokens.Token(inviteTokenBytes)
	if err != nil {
		return "", auth.Invite{}, err
	}
	code := normalizeCode(token)
	invite := auth.Invite{
		ID:        id.NewUUID(),
		Email:     normalizedEmail,
		Role:      role,
		CreatedBy: createdBy,
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}
	if err := s.store.CreateInvite(ctx, invite, s.codes.Hash(code)); err != nil {
		return "", auth.Invite{}, err
	}
	return code, invite, nil
}

func (s *Service) CreateInitialAdmin(ctx context.Context, emailInput string, password string) (auth.User, []string, error) {
	email, err := normalizeEmail(emailInput)
	if err != nil {
		return auth.User{}, nil, err
	}
	if err := auth.ValidatePassword(password); err != nil {
		return auth.User{}, nil, err
	}
	if _, err := s.store.GetUserByEmail(ctx, email); err == nil {
		return auth.User{}, nil, shared.ErrConflict
	} else if !errors.Is(err, shared.ErrNotFound) {
		return auth.User{}, nil, err
	}
	passwordHash, err := s.passwords.Hash(password)
	if err != nil {
		return auth.User{}, nil, err
	}
	recoveryCodes, recoveryHashes, err := s.generateRecoveryCodes()
	if err != nil {
		return auth.User{}, nil, err
	}
	now := s.clock.Now()
	user := auth.User{
		ID:           id.NewUUID(),
		Email:        email,
		PasswordHash: passwordHash,
		Role:         auth.RoleAdmin,
		Status:       auth.UserStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	created, err := s.store.CreateUserWithSetup(ctx, SignupSetup{
		User:               user,
		Categories:         category.SeedCategories(),
		RecoveryBatchID:    id.NewUUID(),
		RecoveryCodeHashes: recoveryHashes,
	}, now)
	if err != nil {
		return auth.User{}, nil, err
	}
	return created, recoveryCodes, nil
}

func (s *Service) ensureOTPAllowed(ctx context.Context, email string, purpose auth.OTPPurpose, now time.Time) error {
	cooldownCount, err := s.store.CountRecentOTPs(ctx, email, purpose, now.Add(-otpCooldownWindow))
	if err != nil {
		return err
	}
	if cooldownCount > 0 {
		return ErrOTPRateLimited
	}
	windowCount, err := s.store.CountRecentOTPs(ctx, email, purpose, now.Add(-otpWindow))
	if err != nil {
		return err
	}
	if windowCount >= otpWindowLimit {
		return ErrOTPRateLimited
	}
	return nil
}

func (s *Service) loadChallengeOTP(ctx context.Context, challengeID string, purpose auth.OTPPurpose, now time.Time) (auth.AuthChallenge, auth.EmailOTP, error) {
	if challengeID == "" {
		return auth.AuthChallenge{}, auth.EmailOTP{}, ErrInvalidChallenge
	}
	challenge, err := s.store.GetChallengeByID(ctx, challengeID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return auth.AuthChallenge{}, auth.EmailOTP{}, ErrInvalidChallenge
		}
		return auth.AuthChallenge{}, auth.EmailOTP{}, err
	}
	if challenge.Purpose != purpose || challenge.ConsumedAt != nil || !now.Before(challenge.ExpiresAt) || challenge.Attempts >= auth.OTPMaxAttempts {
		return auth.AuthChallenge{}, auth.EmailOTP{}, ErrInvalidChallenge
	}
	otpRecord, err := s.store.GetEmailOTPByChallengeID(ctx, challengeID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return auth.AuthChallenge{}, auth.EmailOTP{}, ErrInvalidChallenge
		}
		return auth.AuthChallenge{}, auth.EmailOTP{}, err
	}
	if otpRecord.ConsumedAt != nil || !now.Before(otpRecord.ExpiresAt) || otpRecord.Attempts >= auth.OTPMaxAttempts {
		return auth.AuthChallenge{}, auth.EmailOTP{}, ErrInvalidChallenge
	}
	return challenge, otpRecord, nil
}

func (s *Service) generateRecoveryCodes() ([]string, [][]byte, error) {
	codes := make([]string, 0, auth.RecoveryCodeCount)
	hashes := make([][]byte, 0, auth.RecoveryCodeCount)
	for i := 0; i < auth.RecoveryCodeCount; i++ {
		token, err := s.tokens.Token(recoveryCodeBytes)
		if err != nil {
			return nil, nil, err
		}
		normalized := normalizeCode(token)
		codes = append(codes, formatRecoveryCode(normalized))
		hashes = append(hashes, s.codes.Hash(normalized))
	}
	return codes, hashes, nil
}

func challengeResponse(challengeID string) ChallengeResponse {
	return ChallengeResponse{
		ChallengeID:  challengeID,
		OTPExpiresIn: int(auth.OTPExpiry.Seconds()),
		ResendAfter:  int(auth.OTPResendCooldown.Seconds()),
	}
}

func validOTPFormat(otp string) bool {
	if len(otp) != auth.OTPDigits {
		return false
	}
	for _, r := range otp {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func normalizeCode(input string) string {
	replacer := strings.NewReplacer("-", "", " ", "")
	return strings.ToUpper(strings.TrimSpace(replacer.Replace(input)))
}

func formatRecoveryCode(normalized string) string {
	if len(normalized) <= 4 {
		return normalized
	}
	var builder strings.Builder
	for i, r := range normalized {
		if i > 0 && i%4 == 0 {
			builder.WriteByte('-')
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

func normalizeEmail(input string) (string, error) {
	normalized, err := textnorm.NormalizeEmail(input)
	if err != nil {
		return "", &shared.ValidationError{Field: "email", Rule: "invalid"}
	}
	return normalized, nil
}

func hashToken(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}
