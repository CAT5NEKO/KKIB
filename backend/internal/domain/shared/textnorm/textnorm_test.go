package textnorm

import (
	"errors"
	"strings"
	"testing"
)

func TestCleanSingleLineNormalizesAndStrips(t *testing.T) {
	input := "  \u202eか\u3099\u0000く  "
	got, err := CleanSingleLine(input, 10)
	if err != nil {
		t.Fatalf("CleanSingleLine() error = %v", err)
	}
	if got != "がく" {
		t.Fatalf("CleanSingleLine() = %q, want %q", got, "がく")
	}
}

func TestCleanSingleLinePreservesEmoji(t *testing.T) {
	got, err := CleanSingleLine(" ゲーム🎮 ", 10)
	if err != nil {
		t.Fatalf("CleanSingleLine() error = %v", err)
	}
	if got != "ゲーム🎮" {
		t.Fatalf("CleanSingleLine() = %q", got)
	}
}

func TestCleanSingleLineRejectsEmpty(t *testing.T) {
	_, err := CleanSingleLine(" \u0000 ", 10)
	if !errors.Is(err, ErrEmpty) {
		t.Fatalf("error = %v, want ErrEmpty", err)
	}
}

func TestCleanSingleLineEnforcesRuneLimit(t *testing.T) {
	if _, err := CleanSingleLine(strings.Repeat("あ", 11), 10); !errors.Is(err, ErrTooLong) {
		t.Fatalf("error = %v, want ErrTooLong", err)
	}
	if got, err := CleanSingleLine(strings.Repeat("🎮", 10), 10); err != nil || got != strings.Repeat("🎮", 10) {
		t.Fatalf("emoji boundary got=%q err=%v", got, err)
	}
}

func TestCleanMultiLineConvertsNewlinesAndKeepsTabs(t *testing.T) {
	input := "  一行目\r\n二行目\t終了\u0007  "
	got, err := CleanMultiLine(input, 100)
	if err != nil {
		t.Fatalf("CleanMultiLine() error = %v", err)
	}
	if got != "一行目\n二行目\t終了" {
		t.Fatalf("CleanMultiLine() = %q", got)
	}
}

func TestCleanMultiLineReturnsEmptyForBlank(t *testing.T) {
	got, err := CleanMultiLine(" \n\t ", 100)
	if err != nil {
		t.Fatalf("CleanMultiLine() error = %v", err)
	}
	if got != "" {
		t.Fatalf("CleanMultiLine() = %q, want empty", got)
	}
}

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  User@Example.COM ")
	if err != nil {
		t.Fatalf("NormalizeEmail() error = %v", err)
	}
	if got != "user@example.com" {
		t.Fatalf("NormalizeEmail() = %q", got)
	}
}

func TestNormalizeEmailRejectsHeaderInjection(t *testing.T) {
	for _, input := range []string{"user@example.com\r\nBcc:evil@example.com", "user@", "a b@example.com", ""} {
		if _, err := NormalizeEmail(input); !errors.Is(err, ErrInvalidEmail) {
			t.Fatalf("NormalizeEmail(%q) error = %v, want ErrInvalidEmail", input, err)
		}
	}
}
