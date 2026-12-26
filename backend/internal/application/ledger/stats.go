package ledgerapp

import (
	"context"
	"time"

	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/domain/stats"
)

const (
	monthsPerYear    = 12
	jstOffsetSeconds = 9 * 60 * 60
)

var jst = time.FixedZone("Asia/Tokyo", jstOffsetSeconds)

func (s *Service) Dashboard(ctx context.Context, userID string, month string) (stats.Dashboard, error) {
	monthStart, err := time.ParseInLocation("2006-01", month, jst)
	if err != nil || monthStart.Format("2006-01") != month {
		return stats.Dashboard{}, &shared.ValidationError{Field: "month", Rule: "invalid"}
	}
	monthEnd := monthStart.AddDate(0, 1, -1)
	prevMonthStart := monthStart.AddDate(0, -1, 0)
	prevMonthEnd := monthStart.AddDate(0, 0, -1)
	currentTotals, err := s.store.PeriodTotals(ctx, userID, monthStart.Format("2006-01-02"), monthEnd.Format("2006-01-02"))
	if err != nil {
		return stats.Dashboard{}, err
	}
	previousTotals, err := s.store.PeriodTotals(ctx, userID, prevMonthStart.Format("2006-01-02"), prevMonthEnd.Format("2006-01-02"))
	if err != nil {
		return stats.Dashboard{}, err
	}
	now := s.clock.Now().In(jst)
	todayString := now.Format("2006-01-02")
	todayTotals, err := s.store.PeriodTotals(ctx, userID, todayString, todayString)
	if err != nil {
		return stats.Dashboard{}, err
	}
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))
	weekEnd := weekStart.AddDate(0, 0, 6)
	weekTotals, err := s.store.PeriodTotals(ctx, userID, weekStart.Format("2006-01-02"), weekEnd.Format("2006-01-02"))
	if err != nil {
		return stats.Dashboard{}, err
	}
	categories, err := s.store.CategoryTotals(ctx, userID, monthStart.Format("2006-01-02"), monthEnd.Format("2006-01-02"))
	if err != nil {
		return stats.Dashboard{}, err
	}
	diff := currentTotals.Included - previousTotals.Included
	var ratio *float64
	if previousTotals.Included != 0 {
		value := float64(diff) / float64(previousTotals.Included)
		ratio = &value
	}
	return stats.Dashboard{
		Month:            month,
		Included:         currentTotals.Included,
		Excluded:         currentTotals.Excluded,
		PreviousMonth:    prevMonthStart.Format("2006-01"),
		PreviousIncluded: previousTotals.Included,
		PreviousDiff:     &diff,
		PreviousRatio:    ratio,
		Today:            todayString,
		TodayIncluded:    todayTotals.Included,
		WeekFrom:         weekStart.Format("2006-01-02"),
		WeekTo:           weekEnd.Format("2006-01-02"),
		WeekIncluded:     weekTotals.Included,
		Categories:       categories,
	}, nil
}

func (s *Service) Trend(ctx context.Context, userID string, granularity string) ([]stats.TrendPoint, error) {
	if granularity == "year" {
		return s.store.YearlyTrend(ctx, userID)
	}
	if granularity != "month" {
		return nil, &shared.ValidationError{Field: "granularity", Rule: "invalid"}
	}
	now := s.clock.Now().In(jst)
	currentMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, jst)
	start := currentMonth.AddDate(0, -11, 0)
	end := currentMonth.AddDate(0, 1, -1)
	raw, err := s.store.MonthlyTrend(ctx, userID, start.Format("2006-01-02"), end.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	byLabel := make(map[string]stats.TrendPoint, len(raw))
	for _, point := range raw {
		byLabel[point.Label] = point
	}
	points := make([]stats.TrendPoint, 0, monthsPerYear)
	for i := range monthsPerYear {
		label := start.AddDate(0, i, 0).Format("2006-01")
		if point, ok := byLabel[label]; ok {
			points = append(points, point)
		} else {
			points = append(points, stats.TrendPoint{Label: label})
		}
	}
	return points, nil
}
