package postgresadapter_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	urlpkg "net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	cryptoadapter "kkib/backend/internal/adapter/crypto"
	postgresadapter "kkib/backend/internal/adapter/postgres"
	adminapp "kkib/backend/internal/application/admin"
	authapp "kkib/backend/internal/application/auth"
	ledgerapp "kkib/backend/internal/application/ledger"
	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/platform/codes"
	"kkib/backend/internal/platform/password"
)

type testClock struct {
	now time.Time
}

func (c *testClock) Now() time.Time {
	return c.now
}

type testMailer struct {
	sent []string
}

func (m *testMailer) SendOTP(_ context.Context, _ string, _ auth.OTPPurpose, code string, _ time.Time) error {
	m.sent = append(m.sent, code)
	return nil
}

func (m *testMailer) last() string {
	return m.sent[len(m.sent)-1]
}

func setupStore(t *testing.T) *postgresadapter.Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	parsedURL, err := urlpkg.Parse(url)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	if !strings.HasSuffix(parsedURL.Path, "_test") {
		t.Fatalf("refusing to reset non-test database: %s", parsedURL.Path)
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	pool.Close()
	migrationsDir := filepath.Join("..", "..", "..", "migrations")
	if err := postgresadapter.Migrate(ctx, url, migrationsDir); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	store, err := postgresadapter.NewStore(ctx, url)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	t.Cleanup(store.Close)
	return store
}

func newAuthService(store *postgresadapter.Store, clock *testClock, mailer *testMailer) *authapp.Service {
	return authapp.NewService(
		store,
		password.New(),
		codes.NewHasher([]byte("integration-test-pepper-0123456789")),
		mailer,
		clock,
		codes.Generator{},
		cryptoadapter.ProofVerifier{},
		"https://app.example.com",
	)
}

func generateKey(t *testing.T) (*ecdsa.PrivateKey, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	x := base64.RawURLEncoding.EncodeToString(key.PublicKey.X.FillBytes(make([]byte, 32)))
	y := base64.RawURLEncoding.EncodeToString(key.PublicKey.Y.FillBytes(make([]byte, 32)))
	raw, err := json.Marshal(map[string]string{"kty": "EC", "crv": "P-256", "x": x, "y": y})
	if err != nil {
		t.Fatalf("marshal jwk: %v", err)
	}
	return key, raw
}

func signProof(t *testing.T, key *ecdsa.PrivateKey, method string, target string, now time.Time, jti string) string {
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

func TestAuthFlowWithPostgres(t *testing.T) {
	store := setupStore(t)
	clock := &testClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	mailer := &testMailer{}
	service := newAuthService(store, clock, mailer)
	ctx := context.Background()
	admin, recoveryCodes, err := service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin: %v", err)
	}
	if len(recoveryCodes) != auth.RecoveryCodeCount {
		t.Fatalf("recovery codes = %d", len(recoveryCodes))
	}
	categories, err := store.ListCategories(ctx, admin.ID, false)
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	if len(categories) != 13 {
		t.Fatalf("seeded categories = %d, want 13", len(categories))
	}
	inviteCode, _, err := service.CreateInvite(ctx, admin.ID, nil, auth.RoleUser, clock.now.Add(time.Hour))
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	signup, err := service.SignupStart(ctx, authapp.SignupStartInput{InviteCode: inviteCode, Email: "user@example.com", Password: "user password 123"})
	if err != nil {
		t.Fatalf("SignupStart: %v", err)
	}
	signupOTP := mailer.last()
	created, err := service.SignupVerify(ctx, signup.ChallengeID, signupOTP)
	if err != nil {
		t.Fatalf("SignupVerify: %v", err)
	}
	if created.User.Email != "user@example.com" {
		t.Fatalf("email = %q", created.User.Email)
	}
	if _, err := service.LoginStart(ctx, authapp.LoginStartInput{Email: "user@example.com", Password: "wrong password 123"}); err != nil {
		t.Fatalf("LoginStart(wrong): %v", err)
	}
	key, jwk := generateKey(t)
	login, err := service.LoginStart(ctx, authapp.LoginStartInput{Email: "user@example.com", Password: "user password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart: %v", err)
	}
	loginOTP := mailer.last()
	if _, err := service.LoginVerify(ctx, login.ChallengeID, "000000", "agent", ""); !errors.Is(err, authapp.ErrInvalidOTP) {
		t.Fatalf("wrong OTP error = %v", err)
	}
	clock.now = clock.now.Add(2 * time.Minute)
	login, err = service.LoginStart(ctx, authapp.LoginStartInput{Email: "user@example.com", Password: "user password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart retry: %v", err)
	}
	loginOTP = mailer.last()
	result, err := service.LoginVerify(ctx, login.ChallengeID, loginOTP, "agent", "")
	if err != nil {
		t.Fatalf("LoginVerify: %v", err)
	}
	proofToken := signProof(t, key, "GET", "https://app.example.com/api/auth/me", clock.now, "jti-1")
	authenticated, err := service.Authenticate(ctx, result.SessionID, proofToken, "GET", "https://app.example.com/api/auth/me")
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if authenticated.User.ID != created.User.ID {
		t.Fatalf("authenticated id = %q", authenticated.User.ID)
	}
	if _, err := service.Authenticate(ctx, result.SessionID, proofToken, "GET", "https://app.example.com/api/auth/me"); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Fatalf("replay error = %v", err)
	}
	stepUp, err := service.StepUpStart(ctx, authenticated, "user password 123")
	if err != nil {
		t.Fatalf("StepUpStart: %v", err)
	}
	stepUpOTP := mailer.last()
	until, err := service.StepUpVerify(ctx, result.Session.ID, stepUp.ChallengeID, stepUpOTP)
	if err != nil {
		t.Fatalf("StepUpVerify: %v", err)
	}
	if !until.Equal(clock.now.Add(auth.StepUpDuration)) {
		t.Fatalf("elevated until = %v", until)
	}
	if err := service.Logout(ctx, result.Session.ID); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	proofTwo := signProof(t, key, "GET", "https://app.example.com/api/auth/me", clock.now, "jti-2")
	if _, err := service.Authenticate(ctx, result.SessionID, proofTwo, "GET", "https://app.example.com/api/auth/me"); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Fatalf("after logout error = %v", err)
	}
}

func TestLedgerFlowWithPostgres(t *testing.T) {
	store := setupStore(t)
	clock := &testClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	mailer := &testMailer{}
	authService := newAuthService(store, clock, mailer)
	ctx := context.Background()
	admin, _, err := authService.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin: %v", err)
	}
	ledger := ledgerapp.NewService(store, clock)
	categories, err := ledger.ListCategories(ctx, admin.ID, false)
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	var foodID string
	var nisaID string
	for _, item := range categories {
		if item.Name == "食費" {
			foodID = item.ID
		}
		if item.Name == "NISA" {
			nisaID = item.ID
		}
	}
	if foodID == "" || nisaID == "" {
		t.Fatal("seed categories missing")
	}
	createdCat, err := ledger.CreateCategory(ctx, admin.ID, "  外食  ", "orange", false)
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	if createdCat.Name != "外食" {
		t.Fatalf("category name = %q", createdCat.Name)
	}
	if _, err := ledger.CreateCategory(ctx, admin.ID, "外食", "red", false); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("duplicate category error = %v", err)
	}
	entryOne, err := ledger.CreateEntry(ctx, admin.ID, ledgerapp.EntryInput{Title: " ランチ ", Amount: 1000, CategoryID: foodID, SpentOn: "2026-12-01"})
	if err != nil {
		t.Fatalf("CreateEntry: %v", err)
	}
	if entryOne.Title != "ランチ" || entryOne.EffectiveExcluded() {
		t.Fatalf("entryOne = %+v", entryOne)
	}
	cashback, memo := " 交通費キャッシュバック ", " 返金 "
	negative := int64(-200)
	entryTwo, err := ledger.CreateEntry(ctx, admin.ID, ledgerapp.EntryInput{Title: cashback, Amount: negative, CategoryID: foodID, SpentOn: "2026-12-31", Memo: &memo})
	if err != nil {
		t.Fatalf("CreateEntry negative: %v", err)
	}
	if entryTwo.Memo == nil || *entryTwo.Memo != "返金" {
		t.Fatalf("memo = %v", entryTwo.Memo)
	}
	if _, err := ledger.CreateEntry(ctx, admin.ID, ledgerapp.EntryInput{Title: "NISA", Amount: 30000, CategoryID: nisaID, SpentOn: "2026-12-10"}); err != nil {
		t.Fatalf("CreateEntry excluded: %v", err)
	}
	if _, err := ledger.CreateEntry(ctx, admin.ID, ledgerapp.EntryInput{Title: "over", Amount: 10000001, CategoryID: foodID, SpentOn: "2026-12-10"}); err == nil {
		t.Fatal("amount over limit error = nil")
	}
	dashboard, err := ledger.Dashboard(ctx, admin.ID, "2026-12")
	if err != nil {
		t.Fatalf("Dashboard: %v", err)
	}
	if dashboard.Included != 800 || dashboard.Excluded != 30000 {
		t.Fatalf("dashboard totals included=%d excluded=%d", dashboard.Included, dashboard.Excluded)
	}
	if dashboard.Today != "2026-12-26" {
		t.Fatalf("dashboard today = %q", dashboard.Today)
	}
	if len(dashboard.Categories) != 1 || dashboard.Categories[0].TotalIncluded != 800 {
		t.Fatalf("dashboard categories = %+v", dashboard.Categories)
	}
	trend, err := ledger.Trend(ctx, admin.ID, "month")
	if err != nil {
		t.Fatalf("Trend: %v", err)
	}
	if len(trend) != 12 || trend[11].Label != "2026-12" || trend[11].Included != 800 {
		t.Fatalf("trend = %+v", trend)
	}
	yearly, err := ledger.Trend(ctx, admin.ID, "year")
	if err != nil {
		t.Fatalf("Trend year: %v", err)
	}
	if len(yearly) != 1 || yearly[0].Label != "2026" || yearly[0].Included != 800 {
		t.Fatalf("yearly = %+v", yearly)
	}
	listed, err := ledger.ListEntries(ctx, admin.ID, ledgerapp.EntryFilter{From: "2026-12-01", To: "2026-12-31", Query: "ランチ"})
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	if len(listed.Items) != 1 || listed.Items[0].ID != entryOne.ID {
		t.Fatalf("listed = %+v", listed)
	}
	listed, err = ledger.ListEntries(ctx, admin.ID, ledgerapp.EntryFilter{From: "2026-12-01", To: "2026-12-31", Query: "%"})
	if err != nil {
		t.Fatalf("ListEntries wildcard: %v", err)
	}
	if len(listed.Items) != 0 {
		t.Fatalf("wildcard query should be escaped, got %d", len(listed.Items))
	}
	firstPage, err := ledger.ListEntries(ctx, admin.ID, ledgerapp.EntryFilter{From: "2026-12-01", To: "2026-12-31", Limit: 2})
	if err != nil {
		t.Fatalf("ListEntries page one: %v", err)
	}
	if len(firstPage.Items) != 2 || firstPage.NextCursor == "" {
		t.Fatalf("first page = %+v", firstPage)
	}
	secondPage, err := ledger.ListEntries(ctx, admin.ID, ledgerapp.EntryFilter{From: "2026-12-01", To: "2026-12-31", Limit: 2, Cursor: firstPage.NextCursor})
	if err != nil {
		t.Fatalf("ListEntries page two: %v", err)
	}
	if len(secondPage.Items) != 1 || secondPage.NextCursor != "" {
		t.Fatalf("second page = %+v", secondPage)
	}
	if firstPage.Items[0].ID == secondPage.Items[0].ID || firstPage.Items[1].ID == secondPage.Items[0].ID {
		t.Fatal("pagination returned duplicate entries")
	}
	if _, err := ledger.ListEntries(ctx, admin.ID, ledgerapp.EntryFilter{From: "2026-12-01", To: "2026-12-31", Cursor: "invalid"}); !errors.As(err, new(*shared.ValidationError)) {
		t.Fatalf("invalid cursor error = %v", err)
	}
	updatedTitle := " 更新済み "
	updated, err := ledger.UpdateEntry(ctx, admin.ID, entryOne.ID, ledgerapp.EntryPatch{Title: &updatedTitle})
	if err != nil {
		t.Fatalf("UpdateEntry: %v", err)
	}
	if updated.Title != "更新済み" {
		t.Fatalf("updated title = %q", updated.Title)
	}
	if err := ledger.DeleteCategory(ctx, admin.ID, foodID); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("delete used category error = %v", err)
	}
	if err := ledger.DeleteCategory(ctx, admin.ID, createdCat.ID); err != nil {
		t.Fatalf("delete unused category error = %v", err)
	}
	archived := true
	if _, err := ledger.UpdateCategory(ctx, admin.ID, foodID, ledgerapp.CategoryPatch{Archived: &archived}); err != nil {
		t.Fatalf("archive category: %v", err)
	}
	if _, err := ledger.CreateEntry(ctx, admin.ID, ledgerapp.EntryInput{Title: "archived", Amount: 100, CategoryID: foodID, SpentOn: "2026-12-05"}); err == nil {
		t.Fatal("create entry in archived category error = nil")
	}
	if err := ledger.DeleteEntry(ctx, admin.ID, entryTwo.ID); err != nil {
		t.Fatalf("DeleteEntry: %v", err)
	}
	if _, err := ledger.GetEntry(ctx, admin.ID, entryTwo.ID); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("deleted entry lookup error = %v", err)
	}
}

func TestAdminFlowWithPostgres(t *testing.T) {
	store := setupStore(t)
	clock := &testClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	mailer := &testMailer{}
	authService := newAuthService(store, clock, mailer)
	adminService := adminapp.NewService(store, clock)
	ctx := context.Background()
	admin, _, err := authService.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin: %v", err)
	}
	users, err := adminService.ListUsers(ctx)
	if err != nil || len(users) != 1 {
		t.Fatalf("ListUsers = %d, %v", len(users), err)
	}
	disabled := auth.UserStatusDisabled
	if _, err := adminService.UpdateUser(ctx, admin.ID, admin.ID, nil, &disabled); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("self disable error = %v", err)
	}
	userRole := auth.RoleUser
	if _, err := adminService.UpdateUser(ctx, admin.ID, admin.ID, &userRole, nil); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("last admin demote error = %v", err)
	}
	adminInviteCode, _, err := authService.CreateInvite(ctx, admin.ID, nil, auth.RoleAdmin, clock.now.Add(time.Hour))
	if err != nil {
		t.Fatalf("CreateInvite(admin): %v", err)
	}
	adminSignup, err := authService.SignupStart(ctx, authapp.SignupStartInput{InviteCode: adminInviteCode, Email: "second-admin@example.com", Password: "second admin password 123"})
	if err != nil {
		t.Fatalf("SignupStart(second admin): %v", err)
	}
	if _, err := authService.SignupVerify(ctx, adminSignup.ChallengeID, mailer.last()); err != nil {
		t.Fatalf("SignupVerify(second admin): %v", err)
	}
	if _, err := adminService.UpdateUser(ctx, admin.ID, admin.ID, &userRole, nil); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("self admin demote with other admin error = %v", err)
	}
	inviteCode, invite, err := authService.CreateInvite(ctx, admin.ID, nil, auth.RoleUser, clock.now.Add(time.Hour))
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	invites, err := adminService.ListInvites(ctx)
	if err != nil || len(invites) != 2 {
		t.Fatalf("ListInvites = %d, %v", len(invites), err)
	}
	if err := adminService.RevokeInvite(ctx, admin.ID, invite.ID); err != nil {
		t.Fatalf("RevokeInvite: %v", err)
	}
	if _, err := authService.SignupStart(ctx, authapp.SignupStartInput{InviteCode: inviteCode, Email: "user@example.com", Password: "user password 123"}); !errors.Is(err, authapp.ErrInvalidInvite) {
		t.Fatalf("revoked invite signup error = %v", err)
	}
	logs, err := adminService.ListAuditLogs(ctx, 100)
	if err != nil || len(logs) == 0 {
		t.Fatalf("ListAuditLogs = %d, %v", len(logs), err)
	}
}

func TestResendOTPWithPostgres(t *testing.T) {
	store := setupStore(t)
	clock := &testClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	mailer := &testMailer{}
	service := newAuthService(store, clock, mailer)
	ctx := context.Background()
	if _, _, err := service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123"); err != nil {
		t.Fatalf("CreateInitialAdmin: %v", err)
	}
	_, jwk := generateKey(t)
	login, err := service.LoginStart(ctx, authapp.LoginStartInput{Email: "admin@example.com", Password: "admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart: %v", err)
	}
	firstOTP := mailer.last()
	clock.now = clock.now.Add(auth.OTPResendCooldown + time.Second)
	resend, err := service.ResendOTP(ctx, login.ChallengeID)
	if err != nil {
		t.Fatalf("ResendOTP: %v", err)
	}
	if resend.ChallengeID != login.ChallengeID {
		t.Fatalf("challenge id = %q", resend.ChallengeID)
	}
	secondOTP := mailer.last()
	if secondOTP == firstOTP {
		t.Fatal("resend returned same OTP")
	}
	if _, err := service.LoginVerify(ctx, login.ChallengeID, firstOTP, "agent", ""); !errors.Is(err, authapp.ErrInvalidOTP) {
		t.Fatalf("old OTP error = %v", err)
	}
	if _, err := service.LoginVerify(ctx, login.ChallengeID, secondOTP, "agent", ""); err != nil {
		t.Fatalf("new OTP verify: %v", err)
	}
}

func TestCleanupExpiredWithPostgres(t *testing.T) {
	store := setupStore(t)
	clock := &testClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	mailer := &testMailer{}
	service := newAuthService(store, clock, mailer)
	ctx := context.Background()
	if _, _, err := service.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123"); err != nil {
		t.Fatalf("CreateInitialAdmin: %v", err)
	}
	key, jwk := generateKey(t)
	login, err := service.LoginStart(ctx, authapp.LoginStartInput{Email: "admin@example.com", Password: "admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart: %v", err)
	}
	result, err := service.LoginVerify(ctx, login.ChallengeID, mailer.last(), "agent", "")
	if err != nil {
		t.Fatalf("LoginVerify: %v", err)
	}
	proofToken := signProof(t, key, "GET", "https://app.example.com/api/auth/me", clock.now, "cleanup-jti")
	if _, err := service.Authenticate(ctx, result.SessionID, proofToken, "GET", "https://app.example.com/api/auth/me"); err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	clock.now = clock.now.Add(31 * 24 * time.Hour)
	if err := store.CleanupExpired(ctx, clock.now); err != nil {
		t.Fatalf("CleanupExpired: %v", err)
	}
	for _, table := range []string{"proof_replays", "email_otps", "auth_challenges", "sessions"} {
		var count int
		if err := store.Pool().QueryRow(ctx, "SELECT COUNT(*)::int FROM "+table).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("%s count after cleanup = %d", table, count)
		}
	}
	login, err = service.LoginStart(ctx, authapp.LoginStartInput{Email: "admin@example.com", Password: "admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart fresh: %v", err)
	}
	if _, err := service.LoginVerify(ctx, login.ChallengeID, mailer.last(), "agent", ""); err != nil {
		t.Fatalf("LoginVerify fresh: %v", err)
	}
	if err := store.CleanupExpired(ctx, clock.now); err != nil {
		t.Fatalf("CleanupExpired fresh: %v", err)
	}
	var sessionCount int
	if err := store.Pool().QueryRow(ctx, "SELECT COUNT(*)::int FROM sessions").Scan(&sessionCount); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if sessionCount != 1 {
		t.Fatalf("fresh session count = %d", sessionCount)
	}
}

func TestValidationBoundariesWithPostgres(t *testing.T) {
	store := setupStore(t)
	clock := &testClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	mailer := &testMailer{}
	authService := newAuthService(store, clock, mailer)
	ledger := ledgerapp.NewService(store, clock)
	adminService := adminapp.NewService(store, clock)
	ctx := context.Background()
	admin, _, err := authService.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin: %v", err)
	}
	if err := ledger.DeleteCategory(ctx, admin.ID, "invalid"); !errors.As(err, new(*shared.ValidationError)) {
		t.Fatalf("DeleteCategory invalid id error = %v", err)
	}
	if _, err := ledger.CreateEntry(ctx, admin.ID, ledgerapp.EntryInput{Title: "ランチ", Amount: 100, CategoryID: "invalid", SpentOn: "2026-12-26"}); !errors.As(err, new(*shared.ValidationError)) {
		t.Fatalf("CreateEntry invalid category error = %v", err)
	}
	if _, err := ledger.GetEntry(ctx, admin.ID, "invalid"); !errors.As(err, new(*shared.ValidationError)) {
		t.Fatalf("GetEntry invalid id error = %v", err)
	}
	if _, err := ledger.ListEntries(ctx, admin.ID, ledgerapp.EntryFilter{From: "2026-12-01", To: "2026-12-31", CategoryID: "invalid"}); !errors.As(err, new(*shared.ValidationError)) {
		t.Fatalf("ListEntries invalid category error = %v", err)
	}
	role := auth.RoleUser
	if _, err := adminService.UpdateUser(ctx, admin.ID, "invalid", &role, nil); !errors.As(err, new(*shared.ValidationError)) {
		t.Fatalf("UpdateUser invalid id error = %v", err)
	}
	if err := adminService.RevokeInvite(ctx, admin.ID, "invalid"); !errors.As(err, new(*shared.ValidationError)) {
		t.Fatalf("RevokeInvite invalid id error = %v", err)
	}
	if _, err := authService.ResendOTP(ctx, "invalid"); !errors.Is(err, authapp.ErrInvalidChallenge) {
		t.Fatalf("ResendOTP invalid challenge error = %v", err)
	}
	if _, err := authService.LoginVerify(ctx, "invalid", "000000", "agent", ""); !errors.Is(err, authapp.ErrInvalidChallenge) {
		t.Fatalf("LoginVerify invalid challenge error = %v", err)
	}
	if err := authService.RevokeUserSession(ctx, admin.ID, "invalid"); !errors.As(err, new(*shared.ValidationError)) {
		t.Fatalf("RevokeUserSession invalid id error = %v", err)
	}
}

func TestAdminConcurrentDemotionsKeepOneAdminWithPostgres(t *testing.T) {
	store := setupStore(t)
	clock := &testClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	mailer := &testMailer{}
	authService := newAuthService(store, clock, mailer)
	adminService := adminapp.NewService(store, clock)
	ctx := context.Background()
	firstAdmin, _, err := authService.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123")
	if err != nil {
		t.Fatalf("CreateInitialAdmin: %v", err)
	}
	inviteCode, _, err := authService.CreateInvite(ctx, firstAdmin.ID, nil, auth.RoleAdmin, clock.now.Add(time.Hour))
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	signup, err := authService.SignupStart(ctx, authapp.SignupStartInput{InviteCode: inviteCode, Email: "second-admin@example.com", Password: "second admin password 123"})
	if err != nil {
		t.Fatalf("SignupStart: %v", err)
	}
	secondAdmin, err := authService.SignupVerify(ctx, signup.ChallengeID, mailer.last())
	if err != nil {
		t.Fatalf("SignupVerify: %v", err)
	}
	role := auth.RoleUser
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	pairs := [][2]string{
		{firstAdmin.ID, secondAdmin.User.ID},
		{secondAdmin.User.ID, firstAdmin.ID},
	}
	for _, pair := range pairs {
		wg.Add(1)
		go func(actorID string, targetID string) {
			defer wg.Done()
			<-start
			_, err := adminService.UpdateUser(ctx, actorID, targetID, &role, nil)
			results <- err
		}(pair[0], pair[1])
	}
	close(start)
	wg.Wait()
	close(results)
	succeeded := 0
	conflicted := 0
	for err := range results {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, shared.ErrConflict):
			conflicted++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 || conflicted != 1 {
		t.Fatalf("succeeded=%d conflicted=%d", succeeded, conflicted)
	}
	var activeAdmins int
	if err := store.Pool().QueryRow(ctx, `SELECT COUNT(*)::int FROM users WHERE role = 'admin' AND status = 'active'`).Scan(&activeAdmins); err != nil {
		t.Fatalf("count admins: %v", err)
	}
	if activeAdmins != 1 {
		t.Fatalf("active admins = %d, want 1", activeAdmins)
	}
}

func TestOTPConcurrentAttemptsWithPostgres(t *testing.T) {
	store := setupStore(t)
	clock := &testClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	mailer := &testMailer{}
	authService := newAuthService(store, clock, mailer)
	ctx := context.Background()
	if _, _, err := authService.CreateInitialAdmin(ctx, "admin@example.com", "admin password 123"); err != nil {
		t.Fatalf("CreateInitialAdmin: %v", err)
	}
	_, jwk := generateKey(t)
	login, err := authService.LoginStart(ctx, authapp.LoginStartInput{Email: "admin@example.com", Password: "admin password 123", PublicKeyJWK: jwk})
	if err != nil {
		t.Fatalf("LoginStart: %v", err)
	}
	correctOTP := mailer.last()
	wrongOTP := "000000"
	if correctOTP == wrongOTP {
		wrongOTP = "999999"
	}
	start := make(chan struct{})
	results := make(chan error, 10)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := authService.LoginVerify(ctx, login.ChallengeID, wrongOTP, "agent", "")
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	invalidOTP := 0
	invalidChallenge := 0
	for err := range results {
		switch {
		case errors.Is(err, authapp.ErrInvalidOTP):
			invalidOTP++
		case errors.Is(err, authapp.ErrInvalidChallenge):
			invalidChallenge++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if invalidOTP != auth.OTPMaxAttempts || invalidChallenge != 10-auth.OTPMaxAttempts {
		t.Fatalf("invalidOTP=%d invalidChallenge=%d", invalidOTP, invalidChallenge)
	}
	if _, err := authService.LoginVerify(ctx, login.ChallengeID, correctOTP, "agent", ""); !errors.Is(err, authapp.ErrInvalidChallenge) {
		t.Fatalf("correct OTP after limit error = %v", err)
	}
}
