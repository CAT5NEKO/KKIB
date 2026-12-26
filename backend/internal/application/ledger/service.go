package ledgerapp

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"kkib/backend/internal/domain/category"
	"kkib/backend/internal/domain/entry"
	"kkib/backend/internal/domain/preset"
	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/domain/shared/textnorm"
	"kkib/backend/internal/platform/id"
)

const (
	maxListLimit = 500
	defaultLimit = 200
)

type Service struct {
	store Store
	clock interface{ Now() time.Time }
}

func NewService(store Store, clock interface{ Now() time.Time }) *Service {
	return &Service{store: store, clock: clock}
}

type CategoryPatch struct {
	Name             *string
	Color            *string
	ExcludeFromTotal *bool
	Archived         *bool
}

func (s *Service) ListCategories(ctx context.Context, userID string, includeArchived bool) ([]category.Category, error) {
	return s.store.ListCategories(ctx, userID, includeArchived)
}

func (s *Service) CreateCategory(ctx context.Context, userID string, name string, color string, exclude bool) (category.Category, error) {
	cleanName, err := category.ValidateName(name)
	if err != nil {
		return category.Category{}, err
	}
	cleanColor, err := category.ValidateColor(color)
	if err != nil {
		return category.Category{}, err
	}
	return s.store.CreateCategory(ctx, category.Category{
		ID:               id.NewUUID(),
		UserID:           userID,
		Name:             cleanName,
		Color:            cleanColor,
		ExcludeFromTotal: exclude,
	})
}

func (s *Service) UpdateCategory(ctx context.Context, userID string, categoryID string, patch CategoryPatch) (category.Category, error) {
	if err := shared.ValidateUUID("id", categoryID); err != nil {
		return category.Category{}, err
	}
	item, err := s.store.GetCategory(ctx, userID, categoryID)
	if err != nil {
		return category.Category{}, err
	}
	if patch.Name != nil {
		cleanName, err := category.ValidateName(*patch.Name)
		if err != nil {
			return category.Category{}, err
		}
		item.Name = cleanName
	}
	if patch.Color != nil {
		cleanColor, err := category.ValidateColor(*patch.Color)
		if err != nil {
			return category.Category{}, err
		}
		item.Color = cleanColor
	}
	if patch.ExcludeFromTotal != nil {
		item.ExcludeFromTotal = *patch.ExcludeFromTotal
	}
	if patch.Archived != nil {
		if *patch.Archived && item.ArchivedAt == nil {
			now := s.clock.Now()
			item.ArchivedAt = &now
		}
		if !*patch.Archived {
			item.ArchivedAt = nil
		}
	}
	item.UpdatedAt = s.clock.Now()
	return s.store.UpdateCategory(ctx, item)
}

func (s *Service) DeleteCategory(ctx context.Context, userID string, categoryID string) error {
	if err := shared.ValidateUUID("id", categoryID); err != nil {
		return err
	}
	return s.store.DeleteCategory(ctx, userID, categoryID)
}

func (s *Service) ReorderCategories(ctx context.Context, userID string, ids []string) error {
	if err := validateOrderIDs(ids); err != nil {
		return err
	}
	return s.store.ReorderCategories(ctx, userID, ids)
}

type PresetPatch struct {
	Title             *string
	DefaultCategoryID *string
	ClearCategory     bool
	DefaultAmount     *int64
	DefaultIsExcluded *bool
	Archived          *bool
}

func (s *Service) ListPresets(ctx context.Context, userID string, includeArchived bool) ([]preset.Preset, error) {
	return s.store.ListPresets(ctx, userID, includeArchived)
}

func (s *Service) CreatePreset(ctx context.Context, userID string, title string, defaultCategoryID *string, defaultAmount *int64, defaultExcluded bool) (preset.Preset, error) {
	cleanTitle, err := preset.ValidateTitle(title)
	if err != nil {
		return preset.Preset{}, err
	}
	cleanAmount, err := preset.ValidateDefaultAmount(defaultAmount)
	if err != nil {
		return preset.Preset{}, err
	}
	if defaultCategoryID != nil {
		if err := shared.ValidateUUID("default_category_id", *defaultCategoryID); err != nil {
			return preset.Preset{}, err
		}
		if err := s.validateActiveCategory(ctx, userID, *defaultCategoryID); err != nil {
			return preset.Preset{}, err
		}
	}
	return s.store.CreatePreset(ctx, preset.Preset{
		ID:                id.NewUUID(),
		UserID:            userID,
		Title:             cleanTitle,
		DefaultCategoryID: defaultCategoryID,
		DefaultAmount:     cleanAmount,
		DefaultIsExcluded: defaultExcluded,
	})
}

func (s *Service) UpdatePreset(ctx context.Context, userID string, presetID string, patch PresetPatch) (preset.Preset, error) {
	if err := shared.ValidateUUID("id", presetID); err != nil {
		return preset.Preset{}, err
	}
	item, err := s.store.GetPreset(ctx, userID, presetID)
	if err != nil {
		return preset.Preset{}, err
	}
	if patch.Title != nil {
		cleanTitle, err := preset.ValidateTitle(*patch.Title)
		if err != nil {
			return preset.Preset{}, err
		}
		item.Title = cleanTitle
	}
	if patch.ClearCategory {
		item.DefaultCategoryID = nil
	} else if patch.DefaultCategoryID != nil {
		if err := shared.ValidateUUID("default_category_id", *patch.DefaultCategoryID); err != nil {
			return preset.Preset{}, err
		}
		if err := s.validateActiveCategory(ctx, userID, *patch.DefaultCategoryID); err != nil {
			return preset.Preset{}, err
		}
		item.DefaultCategoryID = patch.DefaultCategoryID
	}
	if patch.DefaultAmount != nil {
		cleanAmount, err := preset.ValidateDefaultAmount(patch.DefaultAmount)
		if err != nil {
			return preset.Preset{}, err
		}
		item.DefaultAmount = cleanAmount
	}
	if patch.DefaultIsExcluded != nil {
		item.DefaultIsExcluded = *patch.DefaultIsExcluded
	}
	if patch.Archived != nil {
		if *patch.Archived && item.ArchivedAt == nil {
			now := s.clock.Now()
			item.ArchivedAt = &now
		}
		if !*patch.Archived {
			item.ArchivedAt = nil
		}
	}
	item.UpdatedAt = s.clock.Now()
	return s.store.UpdatePreset(ctx, item)
}

func (s *Service) ReorderPresets(ctx context.Context, userID string, ids []string) error {
	if err := validateOrderIDs(ids); err != nil {
		return err
	}
	return s.store.ReorderPresets(ctx, userID, ids)
}

type EntryInput struct {
	Title      string
	Amount     int64
	CategoryID string
	SpentOn    string
	Memo       *string
	IsExcluded bool
}

func (s *Service) CreateEntry(ctx context.Context, userID string, input EntryInput) (entry.Entry, error) {
	title, err := entry.ValidateTitle(input.Title)
	if err != nil {
		return entry.Entry{}, err
	}
	if err := entry.ValidateAmount(input.Amount); err != nil {
		return entry.Entry{}, err
	}
	spentOn, err := entry.ValidateSpentOn(input.SpentOn)
	if err != nil {
		return entry.Entry{}, err
	}
	memo, err := entry.ValidateMemo(input.Memo)
	if err != nil {
		return entry.Entry{}, err
	}
	if err := shared.ValidateUUID("category_id", input.CategoryID); err != nil {
		return entry.Entry{}, err
	}
	cat, err := s.store.GetCategory(ctx, userID, input.CategoryID)
	if err != nil {
		return entry.Entry{}, err
	}
	if cat.Archived() {
		return entry.Entry{}, &shared.ValidationError{Field: "category_id", Rule: "archived"}
	}
	return s.store.CreateEntry(ctx, entry.Entry{
		ID:         id.NewUUID(),
		UserID:     userID,
		Title:      title,
		Amount:     input.Amount,
		CategoryID: input.CategoryID,
		SpentOn:    spentOn,
		Memo:       memo,
		IsExcluded: input.IsExcluded,
	})
}

type EntryPatch struct {
	Title      *string
	Amount     *int64
	CategoryID *string
	SpentOn    *string
	Memo       *string
	IsExcluded *bool
}

func (s *Service) UpdateEntry(ctx context.Context, userID string, entryID string, patch EntryPatch) (entry.Entry, error) {
	if err := shared.ValidateUUID("id", entryID); err != nil {
		return entry.Entry{}, err
	}
	item, err := s.store.GetEntry(ctx, userID, entryID)
	if err != nil {
		return entry.Entry{}, err
	}
	if patch.Title != nil {
		title, err := entry.ValidateTitle(*patch.Title)
		if err != nil {
			return entry.Entry{}, err
		}
		item.Title = title
	}
	if patch.Amount != nil {
		if err := entry.ValidateAmount(*patch.Amount); err != nil {
			return entry.Entry{}, err
		}
		item.Amount = *patch.Amount
	}
	if patch.CategoryID != nil {
		if err := shared.ValidateUUID("category_id", *patch.CategoryID); err != nil {
			return entry.Entry{}, err
		}
	}
	if patch.CategoryID != nil && *patch.CategoryID != item.CategoryID {
		cat, err := s.store.GetCategory(ctx, userID, *patch.CategoryID)
		if err != nil {
			return entry.Entry{}, err
		}
		if cat.Archived() {
			return entry.Entry{}, &shared.ValidationError{Field: "category_id", Rule: "archived"}
		}
		item.CategoryID = *patch.CategoryID
		item.CategoryExcluded = cat.ExcludeFromTotal
	}
	if patch.SpentOn != nil {
		spentOn, err := entry.ValidateSpentOn(*patch.SpentOn)
		if err != nil {
			return entry.Entry{}, err
		}
		item.SpentOn = spentOn
	}
	if patch.Memo != nil {
		memo, err := entry.ValidateMemo(patch.Memo)
		if err != nil {
			return entry.Entry{}, err
		}
		item.Memo = memo
	}
	if patch.IsExcluded != nil {
		item.IsExcluded = *patch.IsExcluded
	}
	item.UpdatedAt = s.clock.Now()
	return s.store.UpdateEntry(ctx, item)
}

func (s *Service) GetEntry(ctx context.Context, userID string, entryID string) (entry.Entry, error) {
	if err := shared.ValidateUUID("id", entryID); err != nil {
		return entry.Entry{}, err
	}
	return s.store.GetEntry(ctx, userID, entryID)
}

func (s *Service) ListEntries(ctx context.Context, userID string, filter EntryFilter) (EntryPage, error) {
	if err := entry.ValidatePeriod(filter.From, filter.To); err != nil {
		return EntryPage{}, &shared.ValidationError{Field: "period", Rule: "invalid"}
	}
	if filter.CategoryID != "" {
		if err := shared.ValidateUUID("category_id", filter.CategoryID); err != nil {
			return EntryPage{}, err
		}
		if _, err := s.store.GetCategory(ctx, userID, filter.CategoryID); err != nil {
			return EntryPage{}, err
		}
	}
	if strings.TrimSpace(filter.Query) != "" {
		cleanQuery, err := textnorm.CleanSingleLine(filter.Query, 100)
		if err != nil {
			return EntryPage{}, &shared.ValidationError{Field: "q", Rule: "invalid"}
		}
		filter.Query = escapeLike(cleanQuery)
	}
	var cursor *EntryCursor
	if filter.Cursor != "" {
		decoded, err := decodeEntryCursor(filter.Cursor)
		if err != nil {
			return EntryPage{}, &shared.ValidationError{Field: "cursor", Rule: "invalid"}
		}
		cursor = decoded
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}
	filter.Limit = limit + 1
	items, err := s.store.ListEntries(ctx, userID, filter, cursor)
	if err != nil {
		return EntryPage{}, err
	}
	page := EntryPage{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		page.NextCursor = encodeEntryCursor(items[limit-1])
	}
	return page, nil
}

func encodeEntryCursor(item entry.Entry) string {
	raw := item.SpentOn + "|" + item.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + item.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeEntryCursor(value string) (*EntryCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 3 {
		return nil, errors.New("invalid cursor")
	}
	spentOn, err := entry.ValidateSpentOn(parts[0])
	if err != nil {
		return nil, err
	}
	createdAt, err := time.Parse(time.RFC3339Nano, parts[1])
	if err != nil {
		return nil, err
	}
	if !shared.ValidUUID(parts[2]) {
		return nil, errors.New("invalid cursor id")
	}
	return &EntryCursor{SpentOn: spentOn, CreatedAt: createdAt, ID: parts[2]}, nil
}

func (s *Service) DeleteEntry(ctx context.Context, userID string, entryID string) error {
	if err := shared.ValidateUUID("id", entryID); err != nil {
		return err
	}
	return s.store.DeleteEntry(ctx, userID, entryID)
}

func (s *Service) validateActiveCategory(ctx context.Context, userID string, categoryID string) error {
	if err := shared.ValidateUUID("default_category_id", categoryID); err != nil {
		return err
	}
	cat, err := s.store.GetCategory(ctx, userID, categoryID)
	if err != nil {
		return err
	}
	if cat.Archived() {
		return &shared.ValidationError{Field: "default_category_id", Rule: "archived"}
	}
	return nil
}

func validateOrderIDs(ids []string) error {
	if len(ids) == 0 {
		return &shared.ValidationError{Field: "ids", Rule: "required"}
	}
	seen := map[string]bool{}
	for _, value := range ids {
		if !shared.ValidUUID(value) || seen[value] {
			return &shared.ValidationError{Field: "ids", Rule: "invalid"}
		}
		seen[value] = true
	}
	return nil
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_")
	return replacer.Replace(value)
}
