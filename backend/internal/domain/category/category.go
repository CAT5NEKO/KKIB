package category

import (
	"time"

	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/domain/shared/textnorm"
)

const MaxNameLen = 30

var allowedColors = map[string]struct{}{
	"red":    {},
	"orange": {},
	"amber":  {},
	"green":  {},
	"teal":   {},
	"cyan":   {},
	"blue":   {},
	"indigo": {},
	"violet": {},
	"purple": {},
	"pink":   {},
	"brown":  {},
	"gray":   {},
}

type Category struct {
	ID               string
	UserID           string
	Name             string
	Color            string
	ExcludeFromTotal bool
	SortOrder        int
	ArchivedAt       *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (c Category) Archived() bool {
	return c.ArchivedAt != nil
}

func ValidateName(input string) (string, error) {
	name, err := textnorm.CleanSingleLine(input, MaxNameLen)
	if err != nil {
		return "", &shared.ValidationError{Field: "name", Rule: "invalid"}
	}
	return name, nil
}

func ValidateColor(input string) (string, error) {
	if _, ok := allowedColors[input]; !ok {
		return "", &shared.ValidationError{Field: "color", Rule: "invalid"}
	}
	return input, nil
}

func AllowedColors() []string {
	return []string{"red", "orange", "amber", "green", "teal", "cyan", "blue", "indigo", "violet", "purple", "pink", "brown", "gray"}
}
