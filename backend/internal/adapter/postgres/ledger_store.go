package postgresadapter

import (
	"context"

	"github.com/jackc/pgx/v5"

	ledgerapp "kkib/backend/internal/application/ledger"
	"kkib/backend/internal/domain/category"
	"kkib/backend/internal/domain/entry"
	"kkib/backend/internal/domain/preset"
	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/domain/stats"
)

const categoryColumns = `id::text, user_id::text, name, color, exclude_from_total, sort_order, archived_at, created_at, updated_at`

func scanCategory(row pgx.Row) (category.Category, error) {
	var item category.Category
	err := row.Scan(&item.ID, &item.UserID, &item.Name, &item.Color, &item.ExcludeFromTotal, &item.SortOrder, &item.ArchivedAt, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return category.Category{}, mapStoreError(err)
	}
	return item, nil
}

func (s *Store) ListCategories(ctx context.Context, userID string, includeArchived bool) ([]category.Category, error) {
	rows, err := s.pool.Query(ctx, `
SELECT `+categoryColumns+`
FROM categories
WHERE user_id = CAST(@user_id AS uuid) AND (@include_archived OR archived_at IS NULL)
ORDER BY sort_order, created_at`, pgx.NamedArgs{"user_id": userID, "include_archived": includeArchived})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]category.Category, 0)
	for rows.Next() {
		item, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetCategory(ctx context.Context, userID string, categoryID string) (category.Category, error) {
	return scanCategory(s.pool.QueryRow(ctx, `
SELECT `+categoryColumns+`
FROM categories
WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid)`,
		pgx.NamedArgs{"id": categoryID, "user_id": userID}))
}

func (s *Store) CreateCategory(ctx context.Context, item category.Category) (category.Category, error) {
	return scanCategory(s.pool.QueryRow(ctx, `
INSERT INTO categories (id, user_id, name, color, exclude_from_total, sort_order)
VALUES (CAST(@id AS uuid), CAST(@user_id AS uuid), @name, @color, @exclude_from_total,
        COALESCE((SELECT MAX(sort_order) + 10 FROM categories WHERE user_id = CAST(@user_id AS uuid)), 10))
RETURNING `+categoryColumns,
		pgx.NamedArgs{
			"id":                 item.ID,
			"user_id":            item.UserID,
			"name":               item.Name,
			"color":              item.Color,
			"exclude_from_total": item.ExcludeFromTotal,
		}))
}

func (s *Store) UpdateCategory(ctx context.Context, item category.Category) (category.Category, error) {
	return scanCategory(s.pool.QueryRow(ctx, `
UPDATE categories
SET name = @name, color = @color, exclude_from_total = @exclude_from_total, archived_at = @archived_at, updated_at = @updated_at
WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid)
RETURNING `+categoryColumns,
		pgx.NamedArgs{
			"name":               item.Name,
			"color":              item.Color,
			"exclude_from_total": item.ExcludeFromTotal,
			"archived_at":        item.ArchivedAt,
			"updated_at":         item.UpdatedAt,
			"id":                 item.ID,
			"user_id":            item.UserID,
		}))
}

func (s *Store) DeleteCategory(ctx context.Context, userID string, categoryID string) error {
	tag, err := s.pool.Exec(ctx, `
DELETE FROM categories c
WHERE c.id = CAST(@id AS uuid)
  AND c.user_id = CAST(@user_id AS uuid)
  AND NOT EXISTS (
    SELECT 1 FROM entries e WHERE e.category_id = c.id AND e.user_id = c.user_id
  )`, pgx.NamedArgs{"id": categoryID, "user_id": userID})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	if _, err := s.GetCategory(ctx, userID, categoryID); err != nil {
		return err
	}
	return shared.ErrConflict
}

func (s *Store) ReorderCategories(ctx context.Context, userID string, ids []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for index, categoryID := range ids {
		tag, err := tx.Exec(ctx, `
UPDATE categories SET sort_order = @sort_order, updated_at = now()
WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid) AND archived_at IS NULL`,
			pgx.NamedArgs{"sort_order": (index + 1) * 10, "id": categoryID, "user_id": userID})
		if err != nil {
			return mapStoreError(err)
		}
		if tag.RowsAffected() != 1 {
			return shared.ErrNotFound
		}
	}
	return tx.Commit(ctx)
}

const presetColumns = `id::text, user_id::text, title, default_category_id::text, default_amount, default_is_excluded, sort_order, archived_at, created_at, updated_at`

func derefString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func derefInt64(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func scanPreset(row pgx.Row) (preset.Preset, error) {
	var item preset.Preset
	err := row.Scan(&item.ID, &item.UserID, &item.Title, &item.DefaultCategoryID, &item.DefaultAmount, &item.DefaultIsExcluded, &item.SortOrder, &item.ArchivedAt, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return preset.Preset{}, mapStoreError(err)
	}
	return item, nil
}

func (s *Store) ListPresets(ctx context.Context, userID string, includeArchived bool) ([]preset.Preset, error) {
	rows, err := s.pool.Query(ctx, `
SELECT `+presetColumns+`
FROM title_presets
WHERE user_id = CAST(@user_id AS uuid) AND (@include_archived OR archived_at IS NULL)
ORDER BY sort_order, created_at`, pgx.NamedArgs{"user_id": userID, "include_archived": includeArchived})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]preset.Preset, 0)
	for rows.Next() {
		item, err := scanPreset(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetPreset(ctx context.Context, userID string, presetID string) (preset.Preset, error) {
	return scanPreset(s.pool.QueryRow(ctx, `
SELECT `+presetColumns+`
FROM title_presets
WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid)`,
		pgx.NamedArgs{"id": presetID, "user_id": userID}))
}

func (s *Store) CreatePreset(ctx context.Context, item preset.Preset) (preset.Preset, error) {
	return scanPreset(s.pool.QueryRow(ctx, `
INSERT INTO title_presets (id, user_id, title, default_category_id, default_amount, default_is_excluded, sort_order)
VALUES (CAST(@id AS uuid), CAST(@user_id AS uuid), @title, CAST(@default_category_id AS uuid), @default_amount, @default_is_excluded,
        COALESCE((SELECT MAX(sort_order) + 10 FROM title_presets WHERE user_id = CAST(@user_id AS uuid)), 10))
RETURNING `+presetColumns,
		pgx.NamedArgs{
			"id":                  item.ID,
			"user_id":             item.UserID,
			"title":               item.Title,
			"default_category_id": derefString(item.DefaultCategoryID),
			"default_amount":      derefInt64(item.DefaultAmount),
			"default_is_excluded": item.DefaultIsExcluded,
		}))
}

func (s *Store) UpdatePreset(ctx context.Context, item preset.Preset) (preset.Preset, error) {
	return scanPreset(s.pool.QueryRow(ctx, `
UPDATE title_presets
SET title = @title, default_category_id = CAST(@default_category_id AS uuid), default_amount = @default_amount,
    default_is_excluded = @default_is_excluded, archived_at = @archived_at, updated_at = @updated_at
WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid)
RETURNING `+presetColumns,
		pgx.NamedArgs{
			"title":               item.Title,
			"default_category_id": derefString(item.DefaultCategoryID),
			"default_amount":      derefInt64(item.DefaultAmount),
			"default_is_excluded": item.DefaultIsExcluded,
			"archived_at":         item.ArchivedAt,
			"updated_at":          item.UpdatedAt,
			"id":                  item.ID,
			"user_id":             item.UserID,
		}))
}

func (s *Store) ReorderPresets(ctx context.Context, userID string, ids []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for index, presetID := range ids {
		tag, err := tx.Exec(ctx, `
UPDATE title_presets SET sort_order = @sort_order, updated_at = now()
WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid) AND archived_at IS NULL`,
			pgx.NamedArgs{"sort_order": (index + 1) * 10, "id": presetID, "user_id": userID})
		if err != nil {
			return mapStoreError(err)
		}
		if tag.RowsAffected() != 1 {
			return shared.ErrNotFound
		}
	}
	return tx.Commit(ctx)
}

const entryColumns = `e.id::text, e.user_id::text, e.title, e.amount, e.category_id::text,
to_char(e.spent_on, 'YYYY-MM-DD'), e.memo, e.is_excluded, c.exclude_from_total, e.created_at, e.updated_at`

func scanEntry(row pgx.Row) (entry.Entry, error) {
	var item entry.Entry
	err := row.Scan(&item.ID, &item.UserID, &item.Title, &item.Amount, &item.CategoryID, &item.SpentOn, &item.Memo, &item.IsExcluded, &item.CategoryExcluded, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return entry.Entry{}, mapStoreError(err)
	}
	return item, nil
}

func (s *Store) GetEntry(ctx context.Context, userID string, entryID string) (entry.Entry, error) {
	return scanEntry(s.pool.QueryRow(ctx, `
SELECT `+entryColumns+`
FROM entries e
JOIN categories c ON c.id = e.category_id AND c.user_id = e.user_id
WHERE e.id = CAST(@id AS uuid) AND e.user_id = CAST(@user_id AS uuid)`,
		pgx.NamedArgs{"id": entryID, "user_id": userID}))
}

func (s *Store) CreateEntry(ctx context.Context, item entry.Entry) (entry.Entry, error) {
	var memo any
	if item.Memo != nil {
		memo = *item.Memo
	}
	_, err := s.pool.Exec(ctx, `
INSERT INTO entries (id, user_id, title, amount, category_id, spent_on, memo, is_excluded)
VALUES (CAST(@id AS uuid), CAST(@user_id AS uuid), @title, @amount, CAST(@category_id AS uuid), CAST(@spent_on AS date), @memo, @is_excluded)`,
		pgx.NamedArgs{
			"id":          item.ID,
			"user_id":     item.UserID,
			"title":       item.Title,
			"amount":      item.Amount,
			"category_id": item.CategoryID,
			"spent_on":    item.SpentOn,
			"memo":        memo,
			"is_excluded": item.IsExcluded,
		})
	if err != nil {
		return entry.Entry{}, mapStoreError(err)
	}
	return s.GetEntry(ctx, item.UserID, item.ID)
}

func (s *Store) UpdateEntry(ctx context.Context, item entry.Entry) (entry.Entry, error) {
	var memo any
	if item.Memo != nil {
		memo = *item.Memo
	}
	tag, err := s.pool.Exec(ctx, `
UPDATE entries
SET title = @title, amount = @amount, category_id = CAST(@category_id AS uuid), spent_on = CAST(@spent_on AS date),
    memo = @memo, is_excluded = @is_excluded, updated_at = @updated_at
WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid)`,
		pgx.NamedArgs{
			"title":       item.Title,
			"amount":      item.Amount,
			"category_id": item.CategoryID,
			"spent_on":    item.SpentOn,
			"memo":        memo,
			"is_excluded": item.IsExcluded,
			"updated_at":  item.UpdatedAt,
			"id":          item.ID,
			"user_id":     item.UserID,
		})
	if err != nil {
		return entry.Entry{}, mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return entry.Entry{}, shared.ErrNotFound
	}
	return s.GetEntry(ctx, item.UserID, item.ID)
}

func (s *Store) ListEntries(ctx context.Context, userID string, filter ledgerapp.EntryFilter, cursor *ledgerapp.EntryCursor) ([]entry.Entry, error) {
	var categoryID any
	if filter.CategoryID != "" {
		categoryID = filter.CategoryID
	}
	var cursorSpentOn any
	var cursorCreatedAt any
	var cursorID any
	if cursor != nil {
		cursorSpentOn = cursor.SpentOn
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}
	rows, err := s.pool.Query(ctx, `
SELECT `+entryColumns+`
FROM entries e
JOIN categories c ON c.id = e.category_id AND c.user_id = e.user_id
WHERE e.user_id = CAST(@user_id AS uuid)
  AND e.spent_on >= CAST(@from_date AS date)
  AND e.spent_on <= CAST(@to_date AS date)
  AND (CAST(@category_id AS uuid) IS NULL OR e.category_id = CAST(@category_id AS uuid))
  AND (@query = '' OR e.title ILIKE '%' || @query || '%' ESCAPE '\')
  AND (CAST(@cursor_spent_on AS date) IS NULL OR (e.spent_on, e.created_at, e.id) < (CAST(@cursor_spent_on AS date), CAST(@cursor_created_at AS timestamptz), CAST(@cursor_id AS uuid)))
ORDER BY e.spent_on DESC, e.created_at DESC, e.id DESC
LIMIT @limit`,
		pgx.NamedArgs{
			"user_id":           userID,
			"from_date":         filter.From,
			"to_date":           filter.To,
			"category_id":       categoryID,
			"query":             filter.Query,
			"limit":             filter.Limit,
			"cursor_spent_on":   cursorSpentOn,
			"cursor_created_at": cursorCreatedAt,
			"cursor_id":         cursorID,
		})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entry.Entry, 0)
	for rows.Next() {
		item, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) DeleteEntry(ctx context.Context, userID string, entryID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM entries WHERE id = CAST(@id AS uuid) AND user_id = CAST(@user_id AS uuid)`,
		pgx.NamedArgs{"id": entryID, "user_id": userID})
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() != 1 {
		return shared.ErrNotFound
	}
	return nil
}

func (s *Store) PeriodTotals(ctx context.Context, userID string, fromDate string, toDate string) (stats.PeriodTotals, error) {
	var totals stats.PeriodTotals
	err := s.pool.QueryRow(ctx, `
SELECT
  COALESCE(SUM(e.amount) FILTER (WHERE NOT (c.exclude_from_total OR e.is_excluded)), 0)::bigint,
  COALESCE(SUM(e.amount) FILTER (WHERE c.exclude_from_total OR e.is_excluded), 0)::bigint
FROM entries e
JOIN categories c ON c.id = e.category_id AND c.user_id = e.user_id
WHERE e.user_id = CAST(@user_id AS uuid)
  AND e.spent_on >= CAST(@from_date AS date)
  AND e.spent_on <= CAST(@to_date AS date)`,
		pgx.NamedArgs{"user_id": userID, "from_date": fromDate, "to_date": toDate}).Scan(&totals.Included, &totals.Excluded)
	if err != nil {
		return stats.PeriodTotals{}, mapStoreError(err)
	}
	return totals, nil
}

func (s *Store) CategoryTotals(ctx context.Context, userID string, fromDate string, toDate string) ([]stats.CategoryTotal, error) {
	rows, err := s.pool.Query(ctx, `
SELECT c.id::text, c.name, c.color, COALESCE(SUM(e.amount), 0)::bigint, COUNT(*)::int
FROM entries e
JOIN categories c ON c.id = e.category_id AND c.user_id = e.user_id
WHERE e.user_id = CAST(@user_id AS uuid)
  AND e.spent_on >= CAST(@from_date AS date)
  AND e.spent_on <= CAST(@to_date AS date)
  AND NOT (c.exclude_from_total OR e.is_excluded)
GROUP BY c.id, c.name, c.color
ORDER BY SUM(e.amount) DESC, c.name`,
		pgx.NamedArgs{"user_id": userID, "from_date": fromDate, "to_date": toDate})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]stats.CategoryTotal, 0)
	for rows.Next() {
		var item stats.CategoryTotal
		if err := rows.Scan(&item.CategoryID, &item.Name, &item.Color, &item.TotalIncluded, &item.Count); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) MonthlyTrend(ctx context.Context, userID string, fromDate string, toDate string) ([]stats.TrendPoint, error) {
	rows, err := s.pool.Query(ctx, `
SELECT to_char(e.spent_on, 'YYYY-MM'),
       COALESCE(SUM(e.amount) FILTER (WHERE NOT (c.exclude_from_total OR e.is_excluded)), 0)::bigint,
       COALESCE(SUM(e.amount) FILTER (WHERE c.exclude_from_total OR e.is_excluded), 0)::bigint
FROM entries e
JOIN categories c ON c.id = e.category_id AND c.user_id = e.user_id
WHERE e.user_id = CAST(@user_id AS uuid)
  AND e.spent_on >= CAST(@from_date AS date)
  AND e.spent_on <= CAST(@to_date AS date)
GROUP BY 1
ORDER BY 1`, pgx.NamedArgs{"user_id": userID, "from_date": fromDate, "to_date": toDate})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	points := make([]stats.TrendPoint, 0)
	for rows.Next() {
		var point stats.TrendPoint
		if err := rows.Scan(&point.Label, &point.Included, &point.Excluded); err != nil {
			return nil, err
		}
		points = append(points, point)
	}
	return points, rows.Err()
}

func (s *Store) YearlyTrend(ctx context.Context, userID string) ([]stats.TrendPoint, error) {
	rows, err := s.pool.Query(ctx, `
SELECT to_char(e.spent_on, 'YYYY'),
       COALESCE(SUM(e.amount) FILTER (WHERE NOT (c.exclude_from_total OR e.is_excluded)), 0)::bigint,
       COALESCE(SUM(e.amount) FILTER (WHERE c.exclude_from_total OR e.is_excluded), 0)::bigint
FROM entries e
JOIN categories c ON c.id = e.category_id AND c.user_id = e.user_id
WHERE e.user_id = CAST(@user_id AS uuid)
GROUP BY 1
ORDER BY 1`, pgx.NamedArgs{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	points := make([]stats.TrendPoint, 0)
	for rows.Next() {
		var point stats.TrendPoint
		if err := rows.Scan(&point.Label, &point.Included, &point.Excluded); err != nil {
			return nil, err
		}
		points = append(points, point)
	}
	return points, rows.Err()
}
