package entry

import (
	"errors"
	"testing"

	"kkib/backend/internal/domain/shared"
)

func TestEffectiveExcluded(t *testing.T) {
	tests := []struct {
		name     string
		category bool
		entry    bool
		want     bool
	}{
		{name: "both false", category: false, entry: false, want: false},
		{name: "category only", category: true, entry: false, want: true},
		{name: "entry only", category: false, entry: true, want: true},
		{name: "both true", category: true, entry: true, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := Entry{CategoryExcluded: tt.category, IsExcluded: tt.entry}
			if got := e.EffectiveExcluded(); got != tt.want {
				t.Fatalf("EffectiveExcluded() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateAmountBoundaries(t *testing.T) {
	for _, amount := range []int64{MinAmount, -1, 0, 1, MaxAmount} {
		if err := ValidateAmount(amount); err != nil {
			t.Fatalf("ValidateAmount(%d) error = %v", amount, err)
		}
	}
	for _, amount := range []int64{MinAmount - 1, MaxAmount + 1} {
		var validationError *shared.ValidationError
		err := ValidateAmount(amount)
		if !errors.As(err, &validationError) || validationError.Field != "amount" {
			t.Fatalf("ValidateAmount(%d) error = %v", amount, err)
		}
	}
}

func TestValidateMemoNormalizesEmptyToNil(t *testing.T) {
	empty := " \n\t "
	memo, err := ValidateMemo(&empty)
	if err != nil {
		t.Fatalf("ValidateMemo() error = %v", err)
	}
	if memo != nil {
		t.Fatalf("ValidateMemo() = %v, want nil", *memo)
	}
}

func TestValidateMemoKeepsContent(t *testing.T) {
	input := "一行目\r\n二行目"
	memo, err := ValidateMemo(&input)
	if err != nil {
		t.Fatalf("ValidateMemo() error = %v", err)
	}
	if memo == nil || *memo != "一行目\n二行目" {
		t.Fatalf("ValidateMemo() = %v", memo)
	}
}

func TestValidateSpentOn(t *testing.T) {
	if _, err := ValidateSpentOn("2026-02-28"); err != nil {
		t.Fatalf("ValidateSpentOn() error = %v", err)
	}
	for _, input := range []string{"2026-02-30", "2026-2-3", "", "2026-02-28T00:00:00Z"} {
		if _, err := ValidateSpentOn(input); err == nil {
			t.Fatalf("ValidateSpentOn(%q) error = nil", input)
		}
	}
}

func TestValidatePeriodAcceptsYearRangeAndSingleDay(t *testing.T) {
	if err := ValidatePeriod("2026-01-01", "2027-01-01"); err != nil {
		t.Fatalf("ValidatePeriod() error = %v", err)
	}
	if err := ValidatePeriod("2026-01-01", "2026-01-01"); err != nil {
		t.Fatalf("ValidatePeriod(single day) error = %v", err)
	}
}

func TestValidatePeriodRejectsTooLong(t *testing.T) {
	if err := ValidatePeriod("2025-01-01", "2026-01-03"); err == nil {
		t.Fatal("ValidatePeriod() error = nil, want error")
	}
}
