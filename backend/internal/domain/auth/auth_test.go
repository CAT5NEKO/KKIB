package auth

import (
	"strings"
	"testing"
	"time"
)

func TestSessionActiveAtHonorsIdleAndAbsoluteTimeouts(t *testing.T) {
	created := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	session := Session{
		LastSeenAt: created,
		ExpiresAt:  created.Add(SessionAbsoluteTTL),
	}
	if !session.ActiveAt(created.Add(SessionIdleTimeout - time.Second)) {
		t.Fatal("session should be active before idle timeout")
	}
	if session.ActiveAt(created.Add(SessionIdleTimeout)) {
		t.Fatal("session should expire at idle timeout boundary")
	}
	recent := created.Add(SessionAbsoluteTTL - time.Minute)
	session.LastSeenAt = recent
	if session.ActiveAt(created.Add(SessionAbsoluteTTL)) {
		t.Fatal("session should expire at absolute timeout")
	}
}

func TestSessionActiveAtHonorsRevocation(t *testing.T) {
	now := time.Now().UTC()
	revoked := now
	session := Session{
		LastSeenAt: now,
		ExpiresAt:  now.Add(time.Hour),
		RevokedAt:  &revoked,
	}
	if session.ActiveAt(now) {
		t.Fatal("revoked session must not be active")
	}
}

func TestSessionElevatedAt(t *testing.T) {
	now := time.Now().UTC()
	until := now.Add(StepUpDuration)
	session := Session{ElevatedUntil: &until}
	if !session.ElevatedAt(now) {
		t.Fatal("session should be elevated before deadline")
	}
	if session.ElevatedAt(until) {
		t.Fatal("session should not be elevated at deadline")
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("correct horse battery staple"); err != nil {
		t.Fatalf("ValidatePassword() error = %v", err)
	}
	for _, password := range []string{strings.Repeat("a", 11), strings.Repeat("a", PasswordMaxBytes+1)} {
		if err := ValidatePassword(password); err == nil {
			t.Fatalf("ValidatePassword(len=%d) error = nil", len(password))
		}
	}
}

func TestValidators(t *testing.T) {
	if ValidRole("admin") != true || ValidRole("owner") {
		t.Fatal("ValidRole failed")
	}
	if ValidStatus("active") != true || ValidStatus("deleted") {
		t.Fatal("ValidStatus failed")
	}
	if ValidPurpose(PurposeLogin) != true || ValidPurpose("unknown") {
		t.Fatal("ValidPurpose failed")
	}
}
