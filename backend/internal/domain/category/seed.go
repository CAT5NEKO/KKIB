package category

type Seed struct {
	Name             string
	Color            string
	ExcludeFromTotal bool
}

func SeedCategories() []Seed {
	return []Seed{
		{Name: "NISA", Color: "violet", ExcludeFromTotal: true},
		{Name: "交通費", Color: "cyan", ExcludeFromTotal: false},
		{Name: "通勤費（経費）", Color: "brown", ExcludeFromTotal: false},
		{Name: "娯楽・趣味", Color: "blue", ExcludeFromTotal: false},
		{Name: "交際費", Color: "pink", ExcludeFromTotal: false},
		{Name: "医療費", Color: "purple", ExcludeFromTotal: false},
		{Name: "食費", Color: "red", ExcludeFromTotal: false},
		{Name: "その他", Color: "gray", ExcludeFromTotal: false},
		{Name: "自己投資・教育", Color: "green", ExcludeFromTotal: false},
		{Name: "ふるさと納税", Color: "amber", ExcludeFromTotal: true},
		{Name: "通信費", Color: "teal", ExcludeFromTotal: false},
		{Name: "散髪", Color: "orange", ExcludeFromTotal: false},
		{Name: "税金", Color: "indigo", ExcludeFromTotal: true},
	}
}
