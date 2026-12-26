package preset

import (
	"testing"
)

func TestValidateTitleNormalizes(t *testing.T) {
	title, err := ValidateTitle("  Steam ゲーム ")
	if err != nil || title != "Steam ゲーム" {
		t.Fatalf("ValidateTitle() = %q, %v", title, err)
	}
}

func TestValidateDefaultAmountBoundaries(t *testing.T) {
	min := int64(-10_000_000)
	max := int64(10_000_000)
	if _, err := ValidateDefaultAmount(&min); err != nil {
		t.Fatalf("min error = %v", err)
	}
	if _, err := ValidateDefaultAmount(&max); err != nil {
		t.Fatalf("max error = %v", err)
	}
	over := int64(10_000_001)
	if _, err := ValidateDefaultAmount(&over); err == nil {
		t.Fatal("over error = nil")
	}
	if got, err := ValidateDefaultAmount(nil); err != nil || got != nil {
		t.Fatalf("nil = %v, %v", got, err)
	}
}
