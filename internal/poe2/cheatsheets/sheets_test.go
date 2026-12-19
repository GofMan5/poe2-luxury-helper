package cheatsheets

import "testing"

func TestDefaultSheets(t *testing.T) {
	sheets := DefaultSheets()
	if len(sheets) == 0 {
		t.Fatal("expected built-in cheat sheets")
	}
	seen := map[string]bool{}
	for _, s := range sheets {
		if s.ID == "" || s.Title == "" || len(s.Rows) == 0 {
			t.Fatalf("incomplete sheet: %+v", s)
		}
		if seen[s.ID] {
			t.Fatalf("duplicate sheet id: %q", s.ID)
		}
		seen[s.ID] = true
	}
}
