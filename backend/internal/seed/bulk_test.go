package seed

import "testing"

func TestGenerateBulkEntriesIsDeterministicAndInRange(t *testing.T) {
	first := GenerateBulkEntries(1999, 2000, 3, 42)
	second := GenerateBulkEntries(1999, 2000, 3, 42)
	if len(first) != len(second) {
		t.Fatalf("length differs: %d vs %d", len(first), len(second))
	}
	if len(first) < 100 {
		t.Fatalf("generated too few entries: %d", len(first))
	}
	for index := range first {
		if first[index].SpentOn != second[index].SpentOn || first[index].Amount != second[index].Amount {
			t.Fatalf("entry %d is not deterministic", index)
		}
		if first[index].SpentOn < "1999-01-01" || first[index].SpentOn > "2000-12-31" {
			t.Fatalf("date out of range: %s", first[index].SpentOn)
		}
	}
}

func TestGenerateBulkEntriesSkipsFutureCategories(t *testing.T) {
	entries := GenerateBulkEntries(1999, 1999, 20, 7)
	for _, item := range entries {
		if item.CategoryID == "NISA" || item.CategoryID == "ふるさと納税" {
			t.Fatalf("future category used in 1999: %s", item.CategoryID)
		}
	}
}
