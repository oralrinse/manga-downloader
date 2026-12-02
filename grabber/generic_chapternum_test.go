package grabber

import "testing"

func TestParseProfileChapterNumberYearGuard(t *testing.T) {
	tests := []struct {
		title string
		want  float64
		found bool
	}{
		// Explicit markers always win.
		{"Chapter 243", 243, true},
		{"Capítulo 66 outubro 1, 2026", 66, true},
		{"第 12 话", 12, true},
		// A trailing year must not become the chapter number.
		{"Black Clover 1 - 2024", 1, true},
		{"Solo Leveling 2 - 2026", 2, true},
		// Titles that legitimately end in a number keep working.
		{"07. Gotham Central #1 - Tie In", 1, true},
		{"Some Title 12", 12, true},
		// A year is still better than nothing when it is the only number.
		{"Chapter 2024", 2024, true},
		{"Vol. 3", 3, true},
		{"No digits here", 0, false},
	}
	for _, tc := range tests {
		got, found := parseProfileChapterNumber(tc.title)
		if found != tc.found || (found && got != tc.want) {
			t.Errorf("parseProfileChapterNumber(%q) = %v, %v; want %v, %v", tc.title, got, found, tc.want, tc.found)
		}
	}
}
