package ledgerapp

import (
	"context"

	"kkib/backend/internal/domain/category"
	"kkib/backend/internal/domain/entry"
	"kkib/backend/internal/domain/preset"
)

type EntryFilter struct {
	From       string
	To         string
	CategoryID string
	Query      string
	Limit      int
}

type Store interface {
	ListCategories(ctx context.Context, userID string, includeArchived bool) ([]category.Category, error)
	GetCategory(ctx context.Context, userID string, categoryID string) (category.Category, error)
	CreateCategory(ctx context.Context, item category.Category) (category.Category, error)
	UpdateCategory(ctx context.Context, item category.Category) (category.Category, error)
	DeleteCategory(ctx context.Context, userID string, categoryID string) error
	ReorderCategories(ctx context.Context, userID string, ids []string) error

	ListPresets(ctx context.Context, userID string, includeArchived bool) ([]preset.Preset, error)
	GetPreset(ctx context.Context, userID string, presetID string) (preset.Preset, error)
	CreatePreset(ctx context.Context, item preset.Preset) (preset.Preset, error)
	UpdatePreset(ctx context.Context, item preset.Preset) (preset.Preset, error)
	ReorderPresets(ctx context.Context, userID string, ids []string) error

	ListEntries(ctx context.Context, userID string, filter EntryFilter) ([]entry.Entry, error)
	GetEntry(ctx context.Context, userID string, entryID string) (entry.Entry, error)
	CreateEntry(ctx context.Context, item entry.Entry) (entry.Entry, error)
	UpdateEntry(ctx context.Context, item entry.Entry) (entry.Entry, error)
	DeleteEntry(ctx context.Context, userID string, entryID string) error
}
