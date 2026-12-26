package category

import (
	"errors"
	"strings"
	"testing"

	"kkib/backend/internal/domain/shared"
)

func TestValidateNameNormalizesAndLimits(t *testing.T) {
	name, err := ValidateName("  食費  ")
	if err != nil || name != "食費" {
		t.Fatalf("ValidateName() = %q, %v", name, err)
	}
	var validationError *shared.ValidationError
	if _, err := ValidateName(strings.Repeat("あ", MaxNameLen+1)); !errors.As(err, &validationError) || validationError.Field != "name" {
		t.Fatalf("ValidateName(long) error = %v", err)
	}
}

func TestValidateColorRejectsUnknown(t *testing.T) {
	if _, err := ValidateColor("red"); err != nil {
		t.Fatalf("ValidateColor(red) error = %v", err)
	}
	if _, err := ValidateColor("rainbow"); err == nil {
		t.Fatal("ValidateColor(rainbow) error = nil")
	}
}

func TestSeedCategoriesAreUnique(t *testing.T) {
	seeds := SeedCategories()
	if len(seeds) != 13 {
		t.Fatalf("len(seeds) = %d, want 13", len(seeds))
	}
	names := map[string]bool{}
	colors := map[string]bool{}
	for _, seed := range seeds {
		if names[seed.Name] {
			t.Fatalf("duplicate name %q", seed.Name)
		}
		if colors[seed.Color] {
			t.Fatalf("duplicate color %q", seed.Color)
		}
		names[seed.Name] = true
		colors[seed.Color] = true
		if _, err := ValidateColor(seed.Color); err != nil {
			t.Fatalf("invalid seed color %q: %v", seed.Color, err)
		}
	}
}
