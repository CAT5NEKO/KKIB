package textnorm

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

var ErrTooLong = errors.New("text too long")
var ErrEmpty = errors.New("text empty")
var ErrInvalidEmail = errors.New("invalid email")

var emailPattern = regexp.MustCompile(`^[a-z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)

func CleanSingleLine(input string, maxRunes int) (string, error) {
	cleaned := strings.TrimSpace(stripDisallowed(input, false))
	if cleaned == "" {
		return "", ErrEmpty
	}
	if utf8.RuneCountInString(cleaned) > maxRunes {
		return "", ErrTooLong
	}
	return cleaned, nil
}

func CleanMultiLine(input string, maxRunes int) (string, error) {
	cleaned := strings.ReplaceAll(input, "\r\n", "\n")
	cleaned = strings.ReplaceAll(cleaned, "\r", "\n")
	cleaned = strings.TrimSpace(stripDisallowed(cleaned, true))
	if utf8.RuneCountInString(cleaned) > maxRunes {
		return "", ErrTooLong
	}
	return cleaned, nil
}

func NormalizeEmail(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" || len(trimmed) > 254 {
		return "", ErrInvalidEmail
	}
	for _, r := range trimmed {
		if isDisallowed(r, false) || r > 127 {
			return "", ErrInvalidEmail
		}
	}
	lowered := strings.ToLower(trimmed)
	if !emailPattern.MatchString(lowered) {
		return "", ErrInvalidEmail
	}
	return lowered, nil
}

func stripDisallowed(input string, allowMultiline bool) string {
	normalized := norm.NFC.String(input)
	var builder strings.Builder
	builder.Grow(len(normalized))
	for _, r := range normalized {
		if allowMultiline && (r == '\n' || r == '\t') {
			builder.WriteRune(r)
			continue
		}
		if isDisallowed(r, allowMultiline) {
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

func isDisallowed(r rune, allowMultiline bool) bool {
	if allowMultiline && (r == '\n' || r == '\t') {
		return false
	}
	if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
		return true
	}
	if r >= 0x202a && r <= 0x202e {
		return true
	}
	if r >= 0x2066 && r <= 0x2069 {
		return true
	}
	if r == 0x200e || r == 0x200f {
		return true
	}
	return false
}
