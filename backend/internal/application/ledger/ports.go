package ledgerapp

import (
	"context"
	"time"

	"kkib/backend/internal/domain/category"
	"kkib/backend/internal/domain/entry"
	"kkib/backend/internal/domain/preset"
	"kkib/backend/internal/domain/stats"
)

type EntryFilter struct {
	From       string
	To         string
	CategoryID string
	Query      string
	Limit      int
	Cursor     string
}

type EntryCursor struct {
	SpentOn   string
	CreatedAt time.Time
	ID        string
}

type EntryPage struct {
	Items      []entry.Entry
	NextCursor string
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

	ListEntries(ctx context.Context, userID string, filter EntryFilter, cursor *EntryCursor) ([]entry.Entry, error)
	GetEntry(ctx context.Context, userID string, entryID string) (entry.Entry, error)
	CreateEntry(ctx context.Context, item entry.Entry) (entry.Entry, error)
	UpdateEntry(ctx context.Context, item entry.Entry) (entry.Entry, error)
	DeleteEntry(ctx context.Context, userID string, entryID string) error

	PeriodTotals(ctx context.Context, userID string, fromDate string, toDate string) (stats.PeriodTotals, error)
	CategoryTotals(ctx context.Context, userID string, fromDate string, toDate string) ([]stats.CategoryTotal, error)
	MonthlyTrend(ctx context.Context, userID string, fromDate string, toDate string) ([]stats.TrendPoint, error)
	YearlyTrend(ctx context.Context, userID string) ([]stats.TrendPoint, error)
}
