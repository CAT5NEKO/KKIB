package httpadapter

import (
	"context"
	"net/http"
	"strconv"
	"time"

	ledgerapp "kkib/backend/internal/application/ledger"
	"kkib/backend/internal/domain/category"
	"kkib/backend/internal/domain/entry"
	"kkib/backend/internal/domain/preset"
	"kkib/backend/internal/domain/stats"
)

type LedgerService interface {
	ListCategories(ctx context.Context, userID string, includeArchived bool) ([]category.Category, error)
	CreateCategory(ctx context.Context, userID string, name string, color string, exclude bool) (category.Category, error)
	UpdateCategory(ctx context.Context, userID string, categoryID string, patch ledgerapp.CategoryPatch) (category.Category, error)
	DeleteCategory(ctx context.Context, userID string, categoryID string) error
	ReorderCategories(ctx context.Context, userID string, ids []string) error

	ListPresets(ctx context.Context, userID string, includeArchived bool) ([]preset.Preset, error)
	CreatePreset(ctx context.Context, userID string, title string, defaultCategoryID *string, defaultAmount *int64, defaultExcluded bool) (preset.Preset, error)
	UpdatePreset(ctx context.Context, userID string, presetID string, patch ledgerapp.PresetPatch) (preset.Preset, error)
	ReorderPresets(ctx context.Context, userID string, ids []string) error

	CreateEntry(ctx context.Context, userID string, input ledgerapp.EntryInput) (entry.Entry, error)
	GetEntry(ctx context.Context, userID string, entryID string) (entry.Entry, error)
	ListEntries(ctx context.Context, userID string, filter ledgerapp.EntryFilter) (ledgerapp.EntryPage, error)
	UpdateEntry(ctx context.Context, userID string, entryID string, patch ledgerapp.EntryPatch) (entry.Entry, error)
	DeleteEntry(ctx context.Context, userID string, entryID string) error
	Dashboard(ctx context.Context, userID string, month string) (stats.Dashboard, error)
	Trend(ctx context.Context, userID string, granularity string) ([]stats.TrendPoint, error)
}

type categoryRequest struct {
	Name             *string `json:"name"`
	Color            *string `json:"color"`
	ExcludeFromTotal *bool   `json:"exclude_from_total"`
	Archived         *bool   `json:"archived"`
}

type orderRequest struct {
	IDs []string `json:"ids"`
}

type presetRequest struct {
	Title             *string `json:"title"`
	DefaultCategoryID *string `json:"default_category_id"`
	ClearCategory     bool    `json:"clear_category"`
	DefaultAmount     *int64  `json:"default_amount"`
	DefaultIsExcluded *bool   `json:"default_is_excluded"`
	Archived          *bool   `json:"archived"`
}

type entryRequest struct {
	Title      *string `json:"title"`
	Amount     *int64  `json:"amount"`
	CategoryID *string `json:"category_id"`
	SpentOn    *string `json:"spent_on"`
	Memo       *string `json:"memo"`
	IsExcluded *bool   `json:"is_excluded"`
}

func (s *Server) handleListCategories(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	includeArchived := r.URL.Query().Get("include_archived") == "true"
	items, err := s.ledger.ListCategories(r.Context(), authenticated.User.ID, includeArchived)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	payload := make([]map[string]any, 0, len(items))
	for _, item := range items {
		payload = append(payload, categoryJSON(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": payload, "next_cursor": nil})
}

func (s *Server) handleCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req categoryRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil || req.Name == nil || req.Color == nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	exclude := false
	if req.ExcludeFromTotal != nil {
		exclude = *req.ExcludeFromTotal
	}
	authenticated := authenticatedFromContext(r.Context())
	item, err := s.ledger.CreateCategory(r.Context(), authenticated.User.ID, *req.Name, *req.Color, exclude)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"category": categoryJSON(item)})
}

func (s *Server) handleUpdateCategory(w http.ResponseWriter, r *http.Request) {
	var req categoryRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	item, err := s.ledger.UpdateCategory(r.Context(), authenticated.User.ID, r.PathValue("id"), ledgerapp.CategoryPatch{
		Name:             req.Name,
		Color:            req.Color,
		ExcludeFromTotal: req.ExcludeFromTotal,
		Archived:         req.Archived,
	})
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"category": categoryJSON(item)})
}

func (s *Server) handleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	if err := s.ledger.DeleteCategory(r.Context(), authenticated.User.ID, r.PathValue("id")); err != nil {
		s.writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleReorderCategories(w http.ResponseWriter, r *http.Request) {
	var req orderRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	if err := s.ledger.ReorderCategories(r.Context(), authenticated.User.ID, req.IDs); err != nil {
		s.writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListPresets(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	includeArchived := r.URL.Query().Get("include_archived") == "true"
	items, err := s.ledger.ListPresets(r.Context(), authenticated.User.ID, includeArchived)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	payload := make([]map[string]any, 0, len(items))
	for _, item := range items {
		payload = append(payload, presetJSON(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": payload, "next_cursor": nil})
}

func (s *Server) handleCreatePreset(w http.ResponseWriter, r *http.Request) {
	var req presetRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil || req.Title == nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	excluded := false
	if req.DefaultIsExcluded != nil {
		excluded = *req.DefaultIsExcluded
	}
	authenticated := authenticatedFromContext(r.Context())
	item, err := s.ledger.CreatePreset(r.Context(), authenticated.User.ID, *req.Title, req.DefaultCategoryID, req.DefaultAmount, excluded)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"preset": presetJSON(item)})
}

func (s *Server) handleUpdatePreset(w http.ResponseWriter, r *http.Request) {
	var req presetRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	item, err := s.ledger.UpdatePreset(r.Context(), authenticated.User.ID, r.PathValue("id"), ledgerapp.PresetPatch{
		Title:             req.Title,
		DefaultCategoryID: req.DefaultCategoryID,
		ClearCategory:     req.ClearCategory,
		DefaultAmount:     req.DefaultAmount,
		DefaultIsExcluded: req.DefaultIsExcluded,
		Archived:          req.Archived,
	})
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preset": presetJSON(item)})
}

func (s *Server) handleReorderPresets(w http.ResponseWriter, r *http.Request) {
	var req orderRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	if err := s.ledger.ReorderPresets(r.Context(), authenticated.User.ID, req.IDs); err != nil {
		s.writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListEntries(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit := 0
	if rawLimit := query.Get("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", map[string]string{"limit": "invalid"})
			return
		}
		limit = parsed
	}
	authenticated := authenticatedFromContext(r.Context())
	page, err := s.ledger.ListEntries(r.Context(), authenticated.User.ID, ledgerapp.EntryFilter{
		From:       query.Get("from"),
		To:         query.Get("to"),
		CategoryID: query.Get("category_id"),
		Query:      query.Get("q"),
		Limit:      limit,
		Cursor:     query.Get("cursor"),
	})
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	payload := make([]map[string]any, 0, len(page.Items))
	for _, item := range page.Items {
		payload = append(payload, entryJSON(item))
	}
	var nextCursor any
	if page.NextCursor != "" {
		nextCursor = page.NextCursor
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": payload, "next_cursor": nextCursor})
}

func (s *Server) handleCreateEntry(w http.ResponseWriter, r *http.Request) {
	var req entryRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil || req.Title == nil || req.Amount == nil || req.CategoryID == nil || req.SpentOn == nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	excluded := false
	if req.IsExcluded != nil {
		excluded = *req.IsExcluded
	}
	authenticated := authenticatedFromContext(r.Context())
	item, err := s.ledger.CreateEntry(r.Context(), authenticated.User.ID, ledgerapp.EntryInput{
		Title:      *req.Title,
		Amount:     *req.Amount,
		CategoryID: *req.CategoryID,
		SpentOn:    *req.SpentOn,
		Memo:       req.Memo,
		IsExcluded: excluded,
	})
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"entry": entryJSON(item)})
}

func (s *Server) handleGetEntry(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	item, err := s.ledger.GetEntry(r.Context(), authenticated.User.ID, r.PathValue("id"))
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entry": entryJSON(item)})
}

func (s *Server) handleUpdateEntry(w http.ResponseWriter, r *http.Request) {
	var req entryRequest
	if err := DecodeStrictJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "入力内容を確認してください", nil)
		return
	}
	authenticated := authenticatedFromContext(r.Context())
	item, err := s.ledger.UpdateEntry(r.Context(), authenticated.User.ID, r.PathValue("id"), ledgerapp.EntryPatch{
		Title:      req.Title,
		Amount:     req.Amount,
		CategoryID: req.CategoryID,
		SpentOn:    req.SpentOn,
		Memo:       req.Memo,
		IsExcluded: req.IsExcluded,
	})
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entry": entryJSON(item)})
}

func (s *Server) handleDeleteEntry(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	if err := s.ledger.DeleteEntry(r.Context(), authenticated.User.ID, r.PathValue("id")); err != nil {
		s.writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func categoryJSON(item category.Category) map[string]any {
	var archivedAt any
	if item.ArchivedAt != nil {
		archivedAt = item.ArchivedAt.UTC().Format(time.RFC3339)
	}
	return map[string]any{
		"id":                 item.ID,
		"name":               item.Name,
		"color":              item.Color,
		"exclude_from_total": item.ExcludeFromTotal,
		"sort_order":         item.SortOrder,
		"archived_at":        archivedAt,
	}
}

func presetJSON(item preset.Preset) map[string]any {
	var archivedAt any
	if item.ArchivedAt != nil {
		archivedAt = item.ArchivedAt.UTC().Format(time.RFC3339)
	}
	return map[string]any{
		"id":                  item.ID,
		"title":               item.Title,
		"default_category_id": item.DefaultCategoryID,
		"default_amount":      item.DefaultAmount,
		"default_is_excluded": item.DefaultIsExcluded,
		"sort_order":          item.SortOrder,
		"archived_at":         archivedAt,
	}
}

func entryJSON(item entry.Entry) map[string]any {
	return map[string]any{
		"id":                 item.ID,
		"title":              item.Title,
		"amount":             item.Amount,
		"category_id":        item.CategoryID,
		"spent_on":           item.SpentOn,
		"memo":               item.Memo,
		"is_excluded":        item.IsExcluded,
		"effective_excluded": item.EffectiveExcluded(),
		"created_at":         item.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":         item.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	authenticated := authenticatedFromContext(r.Context())
	data, err := s.ledger.Dashboard(r.Context(), authenticated.User.ID, r.URL.Query().Get("month"))
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	previous := map[string]any{
		"month":          data.PreviousMonth,
		"total_included": data.PreviousIncluded,
	}
	if data.PreviousDiff != nil {
		previous["diff"] = *data.PreviousDiff
	} else {
		previous["diff"] = nil
	}
	previous["ratio"] = data.PreviousRatio
	categories := make([]map[string]any, 0, len(data.Categories))
	for _, item := range data.Categories {
		categories = append(categories, map[string]any{
			"category_id":    item.CategoryID,
			"name":           item.Name,
			"color":          item.Color,
			"total_included": item.TotalIncluded,
			"count":          item.Count,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"month":          data.Month,
		"total_included": data.Included,
		"total_excluded": data.Excluded,
		"previous_month": previous,
		"today":          map[string]any{"date": data.Today, "total_included": data.TodayIncluded},
		"week":           map[string]any{"from": data.WeekFrom, "to": data.WeekTo, "total_included": data.WeekIncluded},
		"categories":     categories,
	})
}

func (s *Server) handleTrend(w http.ResponseWriter, r *http.Request) {
	granularity := r.URL.Query().Get("granularity")
	if granularity == "" {
		granularity = "month"
	}
	authenticated := authenticatedFromContext(r.Context())
	points, err := s.ledger.Trend(r.Context(), authenticated.User.ID, granularity)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}
	payload := make([]map[string]any, 0, len(points))
	for _, point := range points {
		payload = append(payload, map[string]any{
			"label":          point.Label,
			"total_included": point.Included,
			"total_excluded": point.Excluded,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"granularity": granularity, "points": payload})
}
