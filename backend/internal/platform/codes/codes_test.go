package codes

import (
	"strings"
	"testing"
)

const otpSampleCount = 100

func TestGenerateOTPIsSixDigits(t *testing.T) {
	for range otpSampleCount {
		otp, err := GenerateOTP()
		if err != nil {
			t.Fatalf("GenerateOTP() error = %v", err)
		}
		if len(otp) != 6 {
			t.Fatalf("len(otp) = %d, want 6", len(otp))
		}
		for _, r := range otp {
			if r < '0' || r > '9' {
				t.Fatalf("otp contains non-digit: %q", otp)
			}
		}
	}
}

func TestHasherUsesPepperAndConstantTimeCompare(t *testing.T) {
	first := NewHasher([]byte("pepper-one"))
	second := NewHasher([]byte("pepper-two"))
	hash := first.Hash("123456")
	if !first.Equal(hash, "123456") {
		t.Fatal("Equal() = false, want true")
	}
	if first.Equal(hash, "123457") {
		t.Fatal("Equal() = true for different value")
	}
	if second.Equal(hash, "123456") {
		t.Fatal("different pepper must not verify")
	}
}

func TestGenerateTokenAndFormatRecoveryCode(t *testing.T) {
	token, err := GenerateToken(10)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	formatted := FormatRecoveryCode(token)
	if !strings.Contains(formatted, "-") {
		t.Fatalf("formatted = %q, want hyphens", formatted)
	}
	if formatted != strings.ToUpper(formatted) {
		t.Fatalf("formatted = %q, want uppercase", formatted)
	}
}
