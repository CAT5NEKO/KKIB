package seed

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	ledgerapp "kkib/backend/internal/application/ledger"
)

const monthsPerYear = 12

type bulkTemplate struct {
	title    string
	category string
	amount   int64
	excluded bool
	minYear  int
	maxYear  int
}

var bulkTemplates = []bulkTemplate{
	{title: "ランチ", category: "食費", amount: 800, minYear: 1999, maxYear: 2026},
	{title: "コンビニ", category: "食費", amount: 520, minYear: 1999, maxYear: 2026},
	{title: "スーパー", category: "食費", amount: 2400, minYear: 1999, maxYear: 2026},
	{title: "居酒屋", category: "交際費", amount: 4200, minYear: 1999, maxYear: 2026},
	{title: "会食", category: "交際費", amount: 3200, minYear: 1999, maxYear: 2026},
	{title: "映画", category: "娯楽・趣味", amount: 1800, minYear: 1999, maxYear: 2026},
	{title: "ゲームソフト", category: "娯楽・趣味", amount: 5800, minYear: 1999, maxYear: 2026},
	{title: "書籍", category: "自己投資・教育", amount: 2200, minYear: 1999, maxYear: 2026},
	{title: "散髪", category: "散髪", amount: 3400, minYear: 1999, maxYear: 2026},
	{title: "病院", category: "医療費", amount: 1800, minYear: 1999, maxYear: 2026},
	{title: "電車", category: "交通費", amount: 540, minYear: 1999, maxYear: 2026},
	{title: "日用品", category: "その他", amount: 1200, minYear: 1999, maxYear: 2026},
	{title: "プレゼント", category: "交際費", amount: 3800, minYear: 1999, maxYear: 2026},
	{title: "帰省", category: "交通費", amount: 9500, minYear: 1999, maxYear: 2026},
	{title: "ふるさと納税", category: "ふるさと納税", amount: 30000, excluded: false, minYear: 2008, maxYear: 2026},
	{title: "NISA積立", category: "NISA", amount: 70000, excluded: false, minYear: 2018, maxYear: 2026},
	{title: "自動車税", category: "税金", amount: 34500, excluded: false, minYear: 1999, maxYear: 2026},
}

func GenerateBulkEntries(fromYear int, toYear int, perMonth int, seedValue int64) []ledgerapp.EntryInput {
	rng := rand.New(rand.NewSource(seedValue))
	items := make([]ledgerapp.EntryInput, 0)
	for year := fromYear; year <= toYear; year++ {
		for month := 1; month <= monthsPerYear; month++ {
			items = append(items, ledgerapp.EntryInput{
				Title:      "携帯電話料金",
				Amount:     int64(6500 + rng.Intn(1500)),
				CategoryID: "通信費",
				SpentOn:    fmt.Sprintf("%04d-%02d-%02d", year, month, 25),
			})
			items = append(items, ledgerapp.EntryInput{
				Title:      "定期券",
				Amount:     int64(11000 + rng.Intn(2500)),
				CategoryID: "通勤費（経費）",
				SpentOn:    fmt.Sprintf("%04d-%02d-%02d", year, month, 1),
				IsExcluded: true,
			})
			for range perMonth {
				candidate := bulkTemplates[rng.Intn(len(bulkTemplates))]
				if year < candidate.minYear || year > candidate.maxYear {
					continue
				}
				day := 1 + rng.Intn(28)
				amount := candidate.amount
				if candidate.amount > 1000 {
					amount = candidate.amount + int64(rng.Intn(maxInt(1, int(candidate.amount/4)))) - int64(candidate.amount/8)
				}
				if amount < 0 {
					amount = -amount
				}
				memo := ""
				if rng.Intn(6) == 0 {
					memo = "メモ付きの支出"
				}
				var memoPtr *string
				if memo != "" {
					memoPtr = &memo
				}
				items = append(items, ledgerapp.EntryInput{
					Title:      candidate.title,
					Amount:     amount,
					CategoryID: candidate.category,
					SpentOn:    fmt.Sprintf("%04d-%02d-%02d", year, month, day),
					Memo:       memoPtr,
					IsExcluded: candidate.excluded,
				})
			}
			if rng.Intn(12) == 0 {
				items = append(items, ledgerapp.EntryInput{
					Title:      "交通費キャッシュバック",
					Amount:     -int64(100 + rng.Intn(500)),
					CategoryID: "交通費",
					SpentOn:    fmt.Sprintf("%04d-%02d-%02d", year, month, 15),
				})
			}
		}
	}
	return items
}

func maxInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func SeedBulk(ctx context.Context, userID string, ledger *ledgerapp.Service, fromYear int, toYear int, perMonth int, seedValue int64) (int, error) {
	categories, err := ledger.ListCategories(ctx, userID, true)
	if err != nil {
		return 0, err
	}
	categoryIDs := make(map[string]string, len(categories))
	for _, item := range categories {
		categoryIDs[item.Name] = item.ID
	}
	generated := GenerateBulkEntries(fromYear, toYear, perMonth, seedValue)
	inserted := 0
	started := time.Now()
	for _, candidate := range generated {
		categoryID, ok := categoryIDs[candidate.CategoryID]
		if !ok {
			continue
		}
		candidate.CategoryID = categoryID
		if _, err := ledger.CreateEntry(ctx, userID, candidate); err != nil {
			return inserted, err
		}
		inserted++
		if inserted%1000 == 0 {
			fmt.Printf("inserted %d entries (%s)\n", inserted, time.Since(started).Round(time.Second))
		}
	}
	return inserted, nil
}
