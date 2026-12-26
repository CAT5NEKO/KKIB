package stats

type PeriodTotals struct {
	Included int64
	Excluded int64
}

type CategoryTotal struct {
	CategoryID    string
	Name          string
	Color         string
	TotalIncluded int64
	Count         int
}

type TrendPoint struct {
	Label    string
	Included int64
	Excluded int64
}

type Dashboard struct {
	Month            string
	Included         int64
	Excluded         int64
	PreviousMonth    string
	PreviousIncluded int64
	PreviousDiff     *int64
	PreviousRatio    *float64
	Today            string
	TodayIncluded    int64
	WeekFrom         string
	WeekTo           string
	WeekIncluded     int64
	Categories       []CategoryTotal
}
