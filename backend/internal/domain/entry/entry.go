package entry

import (
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/domain/shared/textnorm"
)

const (
	MaxAmount   int64 = 10_000_000
	MinAmount   int64 = -10_000_000
	MaxTitleLen       = 100
	MaxMemoLen        = 2000
	dateLayout        = "2006-01-02"
)

type Entry struct {
	ID               string
	UserID           string
	Title            string
	Amount           int64
	CategoryID       string
	SpentOn          string
	Memo             *string
	IsExcluded       bool
	CategoryExcluded bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (e Entry) EffectiveExcluded() bool {
	return e.IsExcluded || e.CategoryExcluded
}

func ValidateAmount(amount int64) error {
	if amount < MinAmount || amount > MaxAmount {
		return &shared.ValidationError{Field: "amount", Rule: "range"}
	}
	return nil
}

func ValidateTitle(input string) (string, error) {
	title, err := textnorm.CleanSingleLine(input, MaxTitleLen)
	if err != nil {
		return "", &shared.ValidationError{Field: "title", Rule: "invalid"}
	}
	return title, nil
}

func ValidateMemo(input *string) (*string, error) {
	if input == nil {
		return nil, nil
	}
	memo, err := textnorm.CleanMultiLine(*input, MaxMemoLen)
	if err != nil {
		return nil, &shared.ValidationError{Field: "memo", Rule: "invalid"}
	}
	if memo == "" {
		return nil, nil
	}
	return &memo, nil
}

func ValidateSpentOn(input string) (string, error) {
	parsed, err := time.Parse(dateLayout, input)
	if err != nil || parsed.Format(dateLayout) != input {
		return "", &shared.ValidationError{Field: "spent_on", Rule: "invalid"}
	}
	return input, nil
}

func Validate(input Entry) error {
	if _, err := ValidateTitle(input.Title); err != nil {
		return err
	}
	if err := ValidateAmount(input.Amount); err != nil {
		return err
	}
	if _, err := ValidateSpentOn(input.SpentOn); err != nil {
		return err
	}
	if input.CategoryID == "" {
		return &shared.ValidationError{Field: "category_id", Rule: "required"}
	}
	if input.Memo != nil && utf8.RuneCountInString(*input.Memo) > MaxMemoLen {
		return &shared.ValidationError{Field: "memo", Rule: "invalid"}
	}
	return nil
}

func EffectiveExcluded(categoryExcluded bool, entryExcluded bool) bool {
	return categoryExcluded || entryExcluded
}

var ErrInvalidPeriod = errors.New("invalid period")

func ValidatePeriod(from string, to string) error {
	fromDate, err := time.Parse(dateLayout, from)
	if err != nil {
		return fmt.Errorf("%w: from", ErrInvalidPeriod)
	}
	toDate, err := time.Parse(dateLayout, to)
	if err != nil || toDate.Before(fromDate) {
		return fmt.Errorf("%w: to", ErrInvalidPeriod)
	}
	if toDate.Sub(fromDate) > 366*24*time.Hour {
		return fmt.Errorf("%w: too long", ErrInvalidPeriod)
	}
	return nil
}
