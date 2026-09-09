// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import "testing"

func TestRenrensmChapterNumber(t *testing.T) {
	tests := []struct {
		in     string
		want   float64
		wantOK bool
	}{
		// the common "第N话" format
		{"第4话", 4, true},
		{"第1话", 1, true},
		// zero-padded numbers
		{"第01话", 1, true},
		{"第02话", 2, true},
		// split chapters ("第N章") carry a part suffix after the number
		{"第01章-上", 1, true},
		{"第01章-中", 1, true},
		{"第01章-下", 1, true},
		// decimal numbers
		{"第1.5话", 1.5, true},
		// entries without a number are skipped (预告篇 preview)
		{"预告篇", 0, false},
		// a digit-led date ("launch announcement") is not a chapter number
		{"7月18號正式上線！", 0, false},
		// no chapter number anywhere
		{"", 0, false},
	}

	for _, tt := range tests {
		got, ok := renrensmChapterNumber(tt.in)
		if ok != tt.wantOK || got != tt.want {
			t.Errorf("renrensmChapterNumber(%q) = (%v, %v), want (%v, %v)", tt.in, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestRenrensmSeriesURL(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		// a chapter URL is normalised to its series page
		{"https://renrensm.org/man-hua-yu-edu/656910/BqHbMIHbehGWNnbZIUXV.html", "https://renrensm.org/man-hua-yu-edu/656910.html"},
		{"https://www.renrensm.com/man-hua-yu-edu/657762/xYZabc123.html", "https://www.renrensm.com/man-hua-yu-edu/657762.html"},
		// a series URL is left untouched
		{"https://renrensm.org/man-hua-yu-edu/656910.html", "https://renrensm.org/man-hua-yu-edu/656910.html"},
		// non-.html paths are left untouched
		{"https://renrensm.org/man-hua-fen-lei", "https://renrensm.org/man-hua-fen-lei"},
	}

	for _, tt := range tests {
		m := &Renrensm{Grabber: &Grabber{URL: tt.in}}
		if got := m.seriesURL(); got != tt.want {
			t.Errorf("seriesURL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestRenrensmTest(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"https://renrensm.org/man-hua-yu-edu/656910.html", true},
		{"https://www.renrensm.org/man-hua-yu-edu/656910/BqHbMIHbehGWNnbZIUXV.html", true},
		{"https://renrensm.com/man-hua-yu-edu/656910.html", true},
		// lookalike domains must not match
		{"https://renrensm.org.evil.io/man-hua-yu-edu/656910.html", false},
		{"https://renrensm.net/man-hua-yu-edu/656910.html", false},
	}

	for _, tt := range tests {
		m := &Renrensm{Grabber: &Grabber{URL: tt.url}}
		got, err := m.Test()
		if err != nil {
			t.Fatalf("Test(%q) returned error: %v", tt.url, err)
		}
		if got != tt.want {
			t.Errorf("Test(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}
