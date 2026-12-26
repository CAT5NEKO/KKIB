package authapp

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/category"
	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/platform/codes"
	"kkib/backend/internal/platform/password"
	"kkib/backend/internal/platform/proof"
)

type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	return c.now
}

type sentOTP struct {
	to      string
	purpose auth.OTPPurpose
	code    string
}

type fakeMailer struct {
	sent []sentOTP
}

func (m *fakeMailer) SendOTP(_ context.Context, to string, purpose auth.OTPPurpose, code string, _ time.Time) error {
	m.sent = append(m.sent, sentOTP{to: to, purpose: purpose, code: code})
	return nil
}

func (m *fakeMailer) last() sentOTP {
	return m.sent[len(m.sent)-1]
}

type fakeStore struct {
	users          map[string]auth.User
	usersByEmail   map[string]string
	invites        map[string]auth.Invite
	inviteHashes   map[string]string
	challenges     map[string]auth.AuthChallenge
	otps           map[string]auth.EmailOTP
	otpByChallenge map[string]string
	sessions       map[string]auth.Session
	sessionHashes  map[string]string
	replays        map[string]bool
	categories     map[string][]category.Seed
	recoveryHashes map[string][][]byte
	recentOTPCount int
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		users:          map[string]auth.User{},
		usersByEmail:   map[string]string{},
		invites:        map[string]auth.Invite{},
		inviteHashes:   map[string]string{},
		challenges:     map[string]auth.AuthChallenge{},
		otps:           map[string]auth.EmailOTP{},
		otpByChallenge: map[string]string{},
		sessions:       map[string]auth.Session{},
		sessionHashes:  map[string]string{},
		replays:        map[string]bool{},
		categories:     map[string][]category.Seed{},
		recoveryHashes: map[string][][]byte{},
	}
}

func (s *fakeStore) GetUserByEmail(_ context.Context, email string) (auth.User, error) {
	id, ok := s.usersByEmail[email]
	if !ok {
		return auth.User{}, shared.ErrNotFound
	}
	return s.users[id], nil
}

func (s *fakeStore) GetUserByID(_ context.Context, id string) (auth.User, error) {
	user, ok := s.users[id]
	if !ok {
		return auth.User{}, shared.ErrNotFound
	}
	return user, nil
}

func (s *fakeStore) CreateUserWithSetup(_ context.Context, setup SignupSetup, _ time.Time) (auth.User, error) {
	if _, ok := s.usersByEmail[setup.User.Email]; ok {
		return auth.User{}, shared.ErrConflict
	}
	s.users[setup.User.ID] = setup.User
	s.usersByEmail[setup.User.Email] = setup.User.ID
	s.categories[setup.User.ID] = append([]category.Seed(nil), setup.Categories...)
	s.recoveryHashes[setup.User.ID] = append([][]byte(nil), setup.RecoveryCodeHashes...)
	return setup.User, nil
}

func (s *fakeStore) CompleteSignup(_ context.Context, params CompleteSignupParams) (auth.User, error) {
	challenge, ok := s.challenges[params.ChallengeID]
	if !ok || challenge.ConsumedAt != nil {
		return auth.User{}, shared.ErrConflict
	}
	otp := s.otps[params.OTPID]
	if otp.ConsumedAt != nil {
		return auth.User{}, shared.ErrConflict
	}
	now := params.Now
	challenge.ConsumedAt = &now
	otp.ConsumedAt = &now
	s.challenges[challenge.ID] = challenge
	s.otps[otp.ID] = otp
	if params.InviteID != nil {
		invite, ok := s.invites[*params.InviteID]
		if !ok || invite.UsedAt != nil || invite.RevokedAt != nil || !now.Before(invite.ExpiresAt) {
			return auth.User{}, shared.ErrConflict
		}
		invite.UsedAt = &now
		s.invites[invite.ID] = invite
	}
	return s.CreateUserWithSetup(context.Background(), params.SignupSetup, now)
}

func (s *fakeStore) CreateInvite(_ context.Context, invite auth.Invite, codeHash []byte) error {
	s.invites[invite.ID] = invite
	s.inviteHashes[string(codeHash)] = invite.ID
	return nil
}

func (s *fakeStore) GetInviteByID(_ context.Context, id string) (auth.Invite, error) {
	invite, ok := s.invites[id]
	if !ok {
		return auth.Invite{}, shared.ErrNotFound
	}
	return invite, nil
}

func (s *fakeStore) GetValidInviteByHash(_ context.Context, codeHash []byte, now time.Time) (auth.Invite, error) {
	id, ok := s.inviteHashes[string(codeHash)]
	if !ok {
		return auth.Invite{}, shared.ErrNotFound
	}
	invite := s.invites[id]
	if invite.UsedAt != nil || invite.RevokedAt != nil || !now.Before(invite.ExpiresAt) {
		return auth.Invite{}, shared.ErrNotFound
	}
	return invite, nil
}

func (s *fakeStore) CreateChallenge(_ context.Context, challenge auth.AuthChallenge) error {
	s.challenges[challenge.ID] = challenge
	return nil
}

func (s *fakeStore) GetChallengeByID(_ context.Context, id string) (auth.AuthChallenge, error) {
	challenge, ok := s.challenges[id]
	if !ok {
		return auth.AuthChallenge{}, shared.ErrNotFound
	}
	return challenge, nil
}

func (s *fakeStore) CreateEmailOTP(_ context.Context, otp auth.EmailOTP) error {
	s.otps[otp.ID] = otp
	if otp.ChallengeID != nil {
		s.otpByChallenge[*otp.ChallengeID] = otp.ID
	}
	return nil
}

func (s *fakeStore) ReplaceChallengeOTP(_ context.Context, challengeID string, otp auth.EmailOTP, expiresAt time.Time, now time.Time) error {
	challenge, ok := s.challenges[challengeID]
	if !ok || challenge.ConsumedAt != nil || !now.Before(challenge.ExpiresAt) {
		return shared.ErrConflict
	}
	challenge.ExpiresAt = expiresAt
	challenge.Attempts = 0
	s.challenges[challengeID] = challenge
	for id, existing := range s.otps {
		if existing.ChallengeID != nil && *existing.ChallengeID == challengeID && existing.ConsumedAt == nil {
			consumedAt := now
			existing.ConsumedAt = &consumedAt
			s.otps[id] = existing
		}
	}
	s.otps[otp.ID] = otp
	s.otpByChallenge[challengeID] = otp.ID
	return nil
}

func (s *fakeStore) GetEmailOTPByChallengeID(_ context.Context, challengeID string) (auth.EmailOTP, error) {
	id, ok := s.otpByChallenge[challengeID]
	if !ok {
		return auth.EmailOTP{}, shared.ErrNotFound
	}
	return s.otps[id], nil
}

func (s *fakeStore) ReserveOTPAttempt(_ context.Context, challengeID string, otpID string, maxAttempts int) error {
	challenge, ok := s.challenges[challengeID]
	if !ok || challenge.ConsumedAt != nil || challenge.Attempts >= maxAttempts {
		return shared.ErrConflict
	}
	otp, ok := s.otps[otpID]
	if !ok || otp.ConsumedAt != nil || otp.Attempts >= maxAttempts {
		return shared.ErrConflict
	}
	challenge.Attempts++
	otp.Attempts++
	s.challenges[challengeID] = challenge
	s.otps[otpID] = otp
	return nil
}

func (s *fakeStore) CompleteLogin(_ context.Context, params CompleteLoginParams) (auth.Session, error) {
	challenge, ok := s.challenges[params.ChallengeID]
	if !ok || challenge.ConsumedAt != nil {
		return auth.Session{}, shared.ErrConflict
	}
	otp := s.otps[params.OTPID]
	if otp.ConsumedAt != nil {
		return auth.Session{}, shared.ErrConflict
	}
	now := params.Now
	challenge.ConsumedAt = &now
	otp.ConsumedAt = &now
	s.challenges[challenge.ID] = challenge
	s.otps[otp.ID] = otp
	user := s.users[params.Session.UserID]
	user.LastLoginAt = &now
	user.UpdatedAt = now
	s.users[user.ID] = user
	s.sessions[params.Session.ID] = params.Session
	s.sessionHashes[string(params.SIDHash)] = params.Session.ID
	return params.Session, nil
}

func (s *fakeStore) CompleteStepUp(_ context.Context, params CompleteStepUpParams) error {
	challenge := s.challenges[params.ChallengeID]
	if challenge.ConsumedAt != nil {
		return shared.ErrConflict
	}
	otp := s.otps[params.OTPID]
	if otp.ConsumedAt != nil {
		return shared.ErrConflict
	}
	now := params.Now
	challenge.ConsumedAt = &now
	otp.ConsumedAt = &now
	s.challenges[challenge.ID] = challenge
	s.otps[otp.ID] = otp
	session := s.sessions[params.SessionID]
	session.ElevatedUntil = &params.ElevatedTo
	s.sessions[session.ID] = session
	return nil
}

func (s *fakeStore) CompletePasswordReset(_ context.Context, params CompletePasswordResetParams) error {
	challenge, ok := s.challenges[params.ChallengeID]
	if !ok || challenge.ConsumedAt != nil {
		return shared.ErrConflict
	}
	otp := s.otps[params.OTPID]
	if otp.ConsumedAt != nil {
		return shared.ErrConflict
	}
	matched := false
	for index, hash := range s.recoveryHashes[params.UserID] {
		if string(hash) == string(params.RecoveryHash) {
			matched = true
			s.recoveryHashes[params.UserID] = append(s.recoveryHashes[params.UserID][:index], s.recoveryHashes[params.UserID][index+1:]...)
			break
		}
	}
	if !matched {
		return ErrInvalidRecovery
	}
	now := params.Now
	challenge.ConsumedAt = &now
	otp.ConsumedAt = &now
	s.challenges[challenge.ID] = challenge
	s.otps[otp.ID] = otp
	user := s.users[params.UserID]
	user.PasswordHash = params.NewPasswordHash
	s.users[params.UserID] = user
	for id, session := range s.sessions {
		if session.UserID == params.UserID && session.RevokedAt == nil {
			session.RevokedAt = &now
			s.sessions[id] = session
		}
	}
	return nil
}

func (s *fakeStore) GetSessionBySIDHash(_ context.Context, sidHash []byte) (auth.Session, error) {
	id, ok := s.sessionHashes[string(sidHash)]
	if !ok {
		return auth.Session{}, shared.ErrNotFound
	}
	return s.sessions[id], nil
}

func (s *fakeStore) TouchSession(_ context.Context, id string, now time.Time) error {
	session, ok := s.sessions[id]
	if !ok {
		return shared.ErrNotFound
	}
	session.LastSeenAt = now
	s.sessions[id] = session
	return nil
}

func (s *fakeStore) RevokeSession(_ context.Context, id string, now time.Time, reason string) error {
	session := s.sessions[id]
	session.RevokedAt = &now
	session.RevokedReason = &reason
	s.sessions[id] = session
	return nil
}

func (s *fakeStore) ListSessionsByUser(_ context.Context, userID string) ([]auth.Session, error) {
	items := make([]auth.Session, 0)
	for _, session := range s.sessions {
		if session.UserID == userID && session.RevokedAt == nil {
			items = append(items, session)
		}
	}
	return items, nil
}

func (s *fakeStore) RevokeUserSession(_ context.Context, userID string, sessionID string, now time.Time, reason string) error {
	session, ok := s.sessions[sessionID]
	if !ok || session.UserID != userID {
		return shared.ErrNotFound
	}
	session.RevokedAt = &now
	session.RevokedReason = &reason
	s.sessions[sessionID] = session
	return nil
}

func (s *fakeStore) RevokeAllUserSessionsExcept(_ context.Context, userID string, keepSessionID *string, now time.Time, reason string) error {
	for id, session := range s.sessions {
		if session.UserID != userID {
			continue
		}
		if keepSessionID != nil && id == *keepSessionID {
			continue
		}
		session := session
		session.RevokedAt = &now
		session.RevokedReason = &reason
		s.sessions[id] = session
	}
	return nil
}

func (s *fakeStore) CountRecentOTPs(_ context.Context, _ string, _ auth.OTPPurpose, _ time.Time) (int, error) {
	return s.recentOTPCount, nil
}

func (s *fakeStore) InvalidatePendingChallenges(_ context.Context, email string, purpose auth.OTPPurpose, now time.Time) error {
	for id, challenge := range s.challenges {
		if challenge.Email == email && challenge.Purpose == purpose && challenge.ConsumedAt == nil {
			consumedAt := now
			challenge.ConsumedAt = &consumedAt
			s.challenges[id] = challenge
		}
	}
	for id, otp := range s.otps {
		if otp.Email == email && otp.Purpose == purpose && otp.ConsumedAt == nil {
			consumedAt := now
			otp.ConsumedAt = &consumedAt
			s.otps[id] = otp
		}
	}
	return nil
}

func (s *fakeStore) RecordProofJTI(_ context.Context, keyThumbprint string, jti string, _ time.Time) (bool, error) {
	key := keyThumbprint + ":" + jti
	if s.replays[key] {
		return false, nil
	}
	s.replays[key] = true
	return true, nil
}

type testEnv struct {
	service *Service
	store   *fakeStore
	mailer  *fakeMailer
	clock   *fakeClock
}

func newTestEnv(t *testing.T) testEnv {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	store := newFakeStore()
	mailer := &fakeMailer{}
	service := NewService(
		store,
		password.New(),
		codes.NewHasher([]byte("test-pepper")),
		mailer,
		clock,
		codes.Generator{},
		testProofVerifier{},
		"https://app.example.com",
	)
	return testEnv{service: service, store: store, mailer: mailer, clock: clock}
}

func generateTestKey(t *testing.T) (*ecdsa.PrivateKey, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	x := base64.RawURLEncoding.EncodeToString(key.PublicKey.X.FillBytes(make([]byte, 32)))
	y := base64.RawURLEncoding.EncodeToString(key.PublicKey.Y.FillBytes(make([]byte, 32)))
	raw, err := json.Marshal(map[string]string{"kty": "EC", "crv": "P-256", "x": x, "y": y})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return key, raw
}

func signTestProof(t *testing.T, key *ecdsa.PrivateKey, method string, target string, now time.Time, jti string) string {
	t.Helper()
	x := base64.RawURLEncoding.EncodeToString(key.PublicKey.X.FillBytes(make([]byte, 32)))
	y := base64.RawURLEncoding.EncodeToString(key.PublicKey.Y.FillBytes(make([]byte, 32)))
	jwkJSON, err := json.Marshal(map[string]string{"kty": "EC", "crv": "P-256", "x": x, "y": y})
	if err != nil {
		t.Fatalf("marshal jwk: %v", err)
	}
	headerJSON, err := json.Marshal(map[string]any{"typ": "dpop+jwt", "alg": "ES256", "jwk": json.RawMessage(jwkJSON)})
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	payloadJSON, err := json.Marshal(map[string]any{"htm": method, "htu": target, "iat": now.Unix(), "jti": jti})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(payloadJSON)
	digest := sha256.Sum256([]byte(signingInput))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	signature := append(r.FillBytes(make([]byte, 32)), s.FillBytes(make([]byte, 32))...)
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func TestSignupAndLoginFlow(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	admin, _, err := env.service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin() error = %v", err)
	}
	if len(env.store.categories[admin.ID]) != len(category.SeedCategories()) {
		t.Fatalf("seeded categories = %d", len(env.store.categories[admin.ID]))
	}
	inviteCode, _, err := env.service.CreateInvite(ctx, admin.ID, nil, auth.RoleUser, env.clock.now.Add(time.Hour))
	if err != nil {
		t.Fatalf("CreateInvite() error = %v", err)
	}
	signup, err := env.service.SignupStart(ctx, SignupStartInput{InviteCode: inviteCode, Email: " user@example.com ", Password: "user password 123"})
	if err != nil {
		t.Fatalf("SignupStart() error = %v", err)
	}
	otp := env.mailer.last()
	if otp.to != "user@example.com" || otp.purpose != auth.PurposeSignup {
		t.Fatalf("unexpected mail: %+v", otp)
	}
	result, err := env.service.SignupVerify(ctx, signup.ChallengeID, otp.code)
	if err != nil {
		t.Fatalf("SignupVerify() error = %v", err)
	}
	if len(result.RecoveryCodes) != auth.RecoveryCodeCount {
		t.Fatalf("recovery codes = %d", len(result.RecoveryCodes))
	}
	if _, err := env.service.SignupVerify(ctx, signup.ChallengeID, otp.code); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("reuse error = %v, want ErrInvalidChallenge", err)
	}
	if _, err := env.service.SignupStart(ctx, SignupStartInput{InviteCode: inviteCode, Email: "second@example.com", Password: "user password 123"}); !errors.Is(err, ErrInvalidInvite) {
		t.Fatalf("used invite error = %v, want ErrInvalidInvite", err)
	}
	key, jwk := generateTestKey(t)
	login, err := env.service.LoginStart(ctx, LoginStartInput{Email: "user@example.com", Password: "user password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart() error = %v", err)
	}
	if _, err := env.service.LoginVerify(ctx, login.ChallengeID, "000000", "agent", "ip"); !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("wrong OTP error = %v, want ErrInvalidOTP", err)
	}
	if env.mailer.last().purpose != auth.PurposeLogin {
		t.Fatalf("last mail purpose = %q", env.mailer.last().purpose)
	}
	loginAgain, err := env.service.LoginStart(ctx, LoginStartInput{Email: "user@example.com", Password: "user password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart() error = %v", err)
	}
	loginOTP := env.mailer.last().code
	sessionResult, err := env.service.LoginVerify(ctx, loginAgain.ChallengeID, loginOTP, "agent", "ip")
	if err != nil {
		t.Fatalf("LoginVerify() error = %v", err)
	}
	if sessionResult.SessionID == "" || sessionResult.Session.KeyThumbprint == "" {
		t.Fatal("session result empty")
	}
	if _, err := env.service.Authenticate(ctx, sessionResult.SessionID, "", "GET", "https://app.example.com/api/entries"); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Fatalf("empty proof error = %v", err)
	}
	proofToken := signTestProof(t, key, "GET", "https://app.example.com/api/entries", env.clock.now, "jti-1")
	authenticated, err := env.service.Authenticate(ctx, sessionResult.SessionID, proofToken, "GET", "https://app.example.com/api/entries")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if authenticated.User.ID != result.User.ID {
		t.Fatalf("authenticated user = %q", authenticated.User.ID)
	}
	if _, err := env.service.Authenticate(ctx, sessionResult.SessionID, proofToken, "GET", "https://app.example.com/api/entries"); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Fatalf("replay error = %v, want ErrUnauthenticated", err)
	}
	if _, err := env.service.Authenticate(ctx, sessionResult.SessionID, signTestProof(t, key, "GET", "https://other.example.com/api/entries", env.clock.now, "jti-2"), "GET", "https://app.example.com/api/entries"); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Fatalf("wrong htu error = %v", err)
	}
}

func TestOTPAttemptsAreLimitedEvenWithCorrectCodeAfterFailures(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	admin, _, err := env.service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin() error = %v", err)
	}
	_, jwk := generateTestKey(t)
	login, err := env.service.LoginStart(ctx, LoginStartInput{Email: admin.Email, Password: "admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart() error = %v", err)
	}
	otp := env.mailer.last().code
	for i := 0; i < auth.OTPMaxAttempts; i++ {
		if _, err := env.service.LoginVerify(ctx, login.ChallengeID, "000000", "agent", "ip"); !errors.Is(err, ErrInvalidOTP) {
			t.Fatalf("wrong OTP attempt %d error = %v, want ErrInvalidOTP", i+1, err)
		}
	}
	if _, err := env.service.LoginVerify(ctx, login.ChallengeID, otp, "agent", "ip"); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("attempts exceeded error = %v, want ErrInvalidChallenge", err)
	}
}

func TestStepUpRequiresMatchingSessionAndCachesElevation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	admin, _, err := env.service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin() error = %v", err)
	}
	key, jwk := generateTestKey(t)
	login, err := env.service.LoginStart(ctx, LoginStartInput{Email: admin.Email, Password: "admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart() error = %v", err)
	}
	loginOTP := env.mailer.last().code
	sessionResult, err := env.service.LoginVerify(ctx, login.ChallengeID, loginOTP, "agent", "ip")
	if err != nil {
		t.Fatalf("LoginVerify() error = %v", err)
	}
	authn, err := env.service.Authenticate(ctx, sessionResult.SessionID, signTestProof(t, key, "GET", "https://app.example.com/api/auth/me", env.clock.now, "jti-a"), "GET", "https://app.example.com/api/auth/me")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if _, err := env.service.StepUpStart(ctx, authn, "wrong password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password error = %v", err)
	}
	start, err := env.service.StepUpStart(ctx, authn, "admin password 123")
	if err != nil {
		t.Fatalf("StepUpStart() error = %v", err)
	}
	otp := env.mailer.last()
	if otp.purpose != auth.PurposeReauth {
		t.Fatalf("purpose = %q", otp.purpose)
	}
	if _, err := env.service.StepUpVerify(ctx, "other-session", start.ChallengeID, otp.code); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("other session error = %v", err)
	}
	until, err := env.service.StepUpVerify(ctx, sessionResult.Session.ID, start.ChallengeID, otp.code)
	if err != nil {
		t.Fatalf("StepUpVerify() error = %v", err)
	}
	if !until.Equal(env.clock.now.Add(auth.StepUpDuration)) {
		t.Fatalf("until = %v", until)
	}
	stored := env.store.sessions[sessionResult.Session.ID]
	if !stored.ElevatedAt(env.clock.now) {
		t.Fatal("session not elevated")
	}
}

type testProofVerifier struct{}

func (testProofVerifier) Verify(token string, method string, expectedURL string, now time.Time, maxSkew time.Duration, maxJTILen int) (VerifiedProof, error) {
	verified, err := proof.Verify(token, method, expectedURL, now, maxSkew, maxJTILen)
	if err != nil {
		return VerifiedProof{}, err
	}
	return VerifiedProof{Thumbprint: verified.Thumbprint, JTI: verified.JTI}, nil
}

func (testProofVerifier) Thumbprint(rawJWK []byte) (string, error) {
	return proof.Thumbprint(rawJWK)
}

func TestPasswordResetRevokesSessionsAndConsumesRecoveryCode(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	admin, recoveryCodes, err := env.service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin() error = %v", err)
	}
	_, jwk := generateTestKey(t)
	login, err := env.service.LoginStart(ctx, LoginStartInput{Email: admin.Email, Password: "admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart() error = %v", err)
	}
	loginOTP := env.mailer.last().code
	session, err := env.service.LoginVerify(ctx, login.ChallengeID, loginOTP, "agent", "")
	if err != nil {
		t.Fatalf("LoginVerify() error = %v", err)
	}
	reset, err := env.service.PasswordResetStart(ctx, admin.Email)
	if err != nil {
		t.Fatalf("PasswordResetStart() error = %v", err)
	}
	resetOTP := env.mailer.last().code
	if err := env.service.PasswordResetComplete(ctx, reset.ChallengeID, resetOTP, recoveryCodes[0], "new admin password 123"); err != nil {
		t.Fatalf("PasswordResetComplete() error = %v", err)
	}
	stored := env.store.sessions[session.Session.ID]
	if stored.RevokedAt == nil {
		t.Fatal("session was not revoked after password reset")
	}
	if _, err := env.service.LoginStart(ctx, LoginStartInput{Email: admin.Email, Password: "admin password 123", PublicKeyJWK: jwk}); err != nil {
		t.Fatalf("LoginStart(old password) error = %v", err)
	}
	resetAgain, err := env.service.PasswordResetStart(ctx, admin.Email)
	if err != nil {
		t.Fatalf("PasswordResetStart(again) error = %v", err)
	}
	if err := env.service.PasswordResetComplete(ctx, resetAgain.ChallengeID, env.mailer.last().code, recoveryCodes[0], "another admin password 123"); !errors.Is(err, ErrInvalidRecovery) {
		t.Fatalf("reuse recovery code error = %v, want ErrInvalidRecovery", err)
	}
	loginNew, err := env.service.LoginStart(ctx, LoginStartInput{Email: admin.Email, Password: "new admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart(new password) error = %v", err)
	}
	if loginNew.ChallengeID == "" {
		t.Fatal("new password login challenge missing")
	}
	if env.mailer.last().purpose != auth.PurposeLogin {
		t.Fatalf("purpose = %q", env.mailer.last().purpose)
	}
}

func TestResendOTPRotatesCodeAndKeepsChallenge(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	admin, _, err := env.service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin() error = %v", err)
	}
	_, jwk := generateTestKey(t)
	login, err := env.service.LoginStart(ctx, LoginStartInput{Email: admin.Email, Password: "admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart() error = %v", err)
	}
	firstOTP := env.mailer.last().code
	env.clock.now = env.clock.now.Add(auth.OTPResendCooldown + time.Second)
	resend, err := env.service.ResendOTP(ctx, login.ChallengeID)
	if err != nil {
		t.Fatalf("ResendOTP() error = %v", err)
	}
	if resend.ChallengeID != login.ChallengeID {
		t.Fatalf("challenge id changed: %s != %s", resend.ChallengeID, login.ChallengeID)
	}
	secondOTP := env.mailer.last().code
	if secondOTP == firstOTP {
		t.Fatal("resend returned same OTP")
	}
	if _, err := env.service.LoginVerify(ctx, login.ChallengeID, firstOTP, "agent", "ip"); !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("old OTP error = %v, want ErrInvalidOTP", err)
	}
	if _, err := env.service.LoginVerify(ctx, login.ChallengeID, secondOTP, "agent", "ip"); err != nil {
		t.Fatalf("new OTP verify error = %v", err)
	}
}

func TestResendOTPRejectsInvalidChallengeAndRateLimit(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	if _, err := env.service.ResendOTP(ctx, ""); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("empty challenge error = %v, want ErrInvalidChallenge", err)
	}
	if _, err := env.service.ResendOTP(ctx, "missing"); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("missing challenge error = %v, want ErrInvalidChallenge", err)
	}
	admin, _, err := env.service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin() error = %v", err)
	}
	_, jwk := generateTestKey(t)
	login, err := env.service.LoginStart(ctx, LoginStartInput{Email: admin.Email, Password: "admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart() error = %v", err)
	}
	env.store.recentOTPCount = 1
	if _, err := env.service.ResendOTP(ctx, login.ChallengeID); !errors.Is(err, ErrOTPRateLimited) {
		t.Fatalf("rate limit error = %v, want ErrOTPRateLimited", err)
	}
}

func TestLoginFailuresAreRateLimitedWithoutUserEnumeration(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	if _, _, err := env.service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123"); err != nil {
		t.Fatalf("CreateInitialAdmin() error = %v", err)
	}
	_, jwk := generateTestKey(t)
	for i := 0; i < loginFailureLimit; i++ {
		if _, err := env.service.LoginStart(ctx, LoginStartInput{Email: "admin@example.com", Password: "wrong password 123", PublicKeyJWK: jwk}); err != nil {
			t.Fatalf("wrong password attempt %d error = %v", i+1, err)
		}
	}
	if _, err := env.service.LoginStart(ctx, LoginStartInput{Email: "admin@example.com", Password: "admin password 123", PublicKeyJWK: jwk}); !errors.Is(err, ErrOTPRateLimited) {
		t.Fatalf("blocked login error = %v, want ErrOTPRateLimited", err)
	}
	for i := 0; i < loginFailureLimit; i++ {
		if _, err := env.service.LoginStart(ctx, LoginStartInput{Email: "unknown@example.com", Password: "wrong password 123", PublicKeyJWK: jwk}); err != nil {
			t.Fatalf("unknown email attempt %d error = %v", i+1, err)
		}
	}
	if _, err := env.service.LoginStart(ctx, LoginStartInput{Email: "unknown@example.com", Password: "wrong password 123", PublicKeyJWK: jwk}); !errors.Is(err, ErrOTPRateLimited) {
		t.Fatalf("unknown email block error = %v, want ErrOTPRateLimited", err)
	}
	env.clock.now = env.clock.now.Add(loginFailureWindow + time.Second)
	if _, err := env.service.LoginStart(ctx, LoginStartInput{Email: "admin@example.com", Password: "admin password 123", PublicKeyJWK: jwk}); err != nil {
		t.Fatalf("login after window error = %v", err)
	}
}

func TestConcurrentLoginFailuresRespectLimit(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	_, jwk := generateTestKey(t)
	start := make(chan struct{})
	results := make(chan error, 10)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := env.service.LoginStart(ctx, LoginStartInput{Email: "unknown@example.com", Password: "wrong password 123", PublicKeyJWK: jwk})
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	allowed := 0
	limited := 0
	for err := range results {
		switch {
		case err == nil:
			allowed++
		case errors.Is(err, ErrOTPRateLimited):
			limited++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if allowed != loginFailureLimit || limited != 10-loginFailureLimit {
		t.Fatalf("allowed=%d limited=%d", allowed, limited)
	}
}

func TestLoginStartRateLimited(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	if _, _, err := env.service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123"); err != nil {
		t.Fatalf("CreateInitialAdmin() error = %v", err)
	}
	env.store.recentOTPCount = 5
	_, jwk := generateTestKey(t)
	if _, err := env.service.LoginStart(ctx, LoginStartInput{Email: "admin@example.com", Password: "admin password 123", PublicKeyJWK: jwk}); !errors.Is(err, ErrOTPRateLimited) {
		t.Fatalf("LoginStart rate limit error = %v, want ErrOTPRateLimited", err)
	}
}
