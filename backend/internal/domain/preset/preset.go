package preset

import (
	"time"

	"kkib/backend/internal/domain/entry"
	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/domain/shared/textnorm"
)

const MaxTitleLen = 100

type Preset struct {
	ID                string
	UserID            string
	Title             string
	DefaultCategoryID *string
	DefaultAmount     *int64
	DefaultIsExcluded bool
	SortOrder         int
	ArchivedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (p Preset) Archived() bool {
	return p.ArchivedAt != nil
}

func ValidateTitle(input string) (string, error) {
	title, err := textnorm.CleanSingleLine(input, MaxTitleLen)
	if err != nil {
		return "", &shared.ValidationError{Field: "title", Rule: "invalid"}
	}
	return title, nil
}

func ValidateDefaultAmount(amount *int64) (*int64, error) {
	if amount == nil {
		return nil, nil
	}
	if *amount < entry.MinAmount || *amount > entry.MaxAmount {
		return nil, &shared.ValidationError{Field: "default_amount", Rule: "range"}
	}
	return amount, nil
}
