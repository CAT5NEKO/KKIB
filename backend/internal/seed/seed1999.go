package seed

import (
	"context"

	ledgerapp "kkib/backend/internal/application/ledger"
)

type entrySeed struct {
	date     string
	title    string
	category string
	amount   int64
	excluded bool
	memo     string
}

var entries1999 = []entrySeed{
	{date: "1999-01-05", title: "初売り", category: "娯楽・趣味", amount: 12000},
	{date: "1999-01-07", title: "ランチ", category: "食費", amount: 700},
	{date: "1999-01-15", title: "居酒屋", category: "交際費", amount: 4500},
	{date: "1999-01-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-01-31", title: "定期券", category: "通勤費（経費）", amount: 12300, excluded: true},
	{date: "1999-02-05", title: "コンビニ", category: "食費", amount: 450},
	{date: "1999-02-10", title: "映画", category: "娯楽・趣味", amount: 1800},
	{date: "1999-02-14", title: "プレゼント", category: "交際費", amount: 3500},
	{date: "1999-02-20", title: "散髪", category: "散髪", amount: 3000},
	{date: "1999-02-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-03-02", title: "ランチ", category: "食費", amount: 750},
	{date: "1999-03-10", title: "書籍", category: "自己投資・教育", amount: 1800},
	{date: "1999-03-15", title: "ゲームソフト", category: "娯楽・趣味", amount: 5800},
	{date: "1999-03-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-04-01", title: "定期券", category: "通勤費（経費）", amount: 12300, excluded: true},
	{date: "1999-04-08", title: "病院", category: "医療費", amount: 1500},
	{date: "1999-04-16", title: "居酒屋", category: "交際費", amount: 4000},
	{date: "1999-04-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-05-04", title: "映画", category: "娯楽・趣味", amount: 1800},
	{date: "1999-05-12", title: "ランチ", category: "食費", amount: 800},
	{date: "1999-05-21", title: "電車", category: "交通費", amount: 540},
	{date: "1999-05-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-06-06", title: "書籍", category: "自己投資・教育", amount: 2200},
	{date: "1999-06-14", title: "コンビニ", category: "食費", amount: 520},
	{date: "1999-06-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-07-01", title: "定期券", category: "通勤費（経費）", amount: 12300, excluded: true},
	{date: "1999-07-10", title: "帰省", category: "交通費", amount: 8500},
	{date: "1999-07-17", title: "居酒屋", category: "交際費", amount: 3800},
	{date: "1999-07-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-08-08", title: "ゲームソフト", category: "娯楽・趣味", amount: 4800},
	{date: "1999-08-14", title: "花火大会", category: "娯楽・趣味", amount: 2000},
	{date: "1999-08-21", title: "漫画", category: "娯楽・趣味", amount: 1200},
	{date: "1999-08-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-09-03", title: "ランチ", category: "食費", amount: 700},
	{date: "1999-09-12", title: "病院", category: "医療費", amount: 2000},
	{date: "1999-09-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-10-01", title: "定期券", category: "通勤費（経費）", amount: 12300, excluded: true},
	{date: "1999-10-09", title: "映画", category: "娯楽・趣味", amount: 1800},
	{date: "1999-10-18", title: "居酒屋", category: "交際費", amount: 4200},
	{date: "1999-10-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-11-06", title: "書籍", category: "自己投資・教育", amount: 2500},
	{date: "1999-11-13", title: "ランチ", category: "食費", amount: 750},
	{date: "1999-11-23", title: "忘年会", category: "交際費", amount: 5000},
	{date: "1999-11-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-12-04", title: "映画", category: "娯楽・趣味", amount: 1800},
	{date: "1999-12-11", title: "プレゼント", category: "交際費", amount: 4500},
	{date: "1999-12-20", title: "コンビニ", category: "食費", amount: 480},
	{date: "1999-12-25", title: "携帯電話料金", category: "通信費", amount: 6800},
	{date: "1999-12-30", title: "大掃除用品", category: "その他", amount: 1500},
}

func Seed1999(ctx context.Context, userID string, ledger *ledgerapp.Service) (int, error) {
	existing, err := ledger.ListEntries(ctx, userID, ledgerapp.EntryFilter{From: "1999-01-01", To: "1999-12-31", Limit: 500})
	if err != nil {
		return 0, err
	}
	if len(existing.Items) > 0 {
		return 0, nil
	}
	categories, err := ledger.ListCategories(ctx, userID, true)
	if err != nil {
		return 0, err
	}
	categoryIDs := make(map[string]string, len(categories))
	for _, item := range categories {
		categoryIDs[item.Name] = item.ID
	}
	inserted := 0
	for _, seed := range entries1999 {
		categoryID, ok := categoryIDs[seed.category]
		if !ok {
			continue
		}
		var memo *string
		if seed.memo != "" {
			value := seed.memo
			memo = &value
		}
		if _, err := ledger.CreateEntry(ctx, userID, ledgerapp.EntryInput{
			Title:      seed.title,
			Amount:     seed.amount,
			CategoryID: categoryID,
			SpentOn:    seed.date,
			Memo:       memo,
			IsExcluded: seed.excluded,
		}); err != nil {
			return inserted, err
		}
		inserted++
	}
	return inserted, nil
}
