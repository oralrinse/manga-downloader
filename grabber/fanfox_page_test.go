// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fanfoxFixture serves the given testdata/fanfox file and returns its server.
// The fixtures are real captures: series.html is Tomie's series page (32
// chapter rows, title in .detail-info-right-title-font) and parked.html is the
// 1,606-byte splash that fanfox.net answers with when the request is parked or
// geo-blocked.
func fanfoxFixtureServer(t *testing.T, name string) *httptest.Server {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "fanfox", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestFanfoxTestHostAnchoring(t *testing.T) {
	cases := []struct {
		name string
		url  string
		want bool
	}{
		{"fanfox", "https://fanfox.net/manga/tomie/", true},
		{"www-fanfox", "https://www.fanfox.net/manga/tomie/", true},
		{"http-fanfox", "http://fanfox.net/manga/tomie/", true},
		{"mangafox-me", "https://mangafox.me/manga/tomie/", true},
		{"www-mangafox-me", "https://www.mangafox.me/manga/tomie/", true},
		{"fanfox-root", "https://fanfox.net/", true},
		{"mobile-host", "https://m.fanfox.net/manga/tomie/", false},
		{"lookalike-suffix", "https://evilfanfox.net/manga/tomie/", false},
		{"lookalike-host", "https://fanfox.net.evil.example/manga/tomie/", false},
		{"wrong-scheme", "ftp://fanfox.net/manga/tomie/", false},
		{"no-scheme", "fanfox.net/manga/tomie/", false},
		{"empty", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := NewFanfox(&Grabber{URL: c.url}).Test()
			if err != nil {
				t.Fatalf("Test() error = %v", err)
			}
			if got != c.want {
				t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
			}
		})
	}
}

func TestFanfoxRealSeriesPageParses(t *testing.T) {
	srv := fanfoxFixtureServer(t, "series.html")
	m := NewFanfox(&Grabber{URL: srv.URL + "/manga/tomie/", Settings: &Settings{}})

	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle() error = %v", err)
	}
	if title != "Tomie" {
		t.Errorf("FetchTitle() = %q, want %q", title, "Tomie")
	}

	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors = %v", errs)
	}
	if len(chapters) < 30 {
		t.Fatalf("FetchChapters() returned %d chapters, want >= 30", len(chapters))
	}
	wantNumbers := map[float64]bool{1: false, 20: false}
	for _, f := range chapters {
		if f.GetNumber() <= 0 {
			t.Errorf("chapter %q has non-positive number %v", f.GetTitle(), f.GetNumber())
		}
		ch, ok := f.(*FanfoxChapter)
		if !ok {
			t.Fatalf("chapter %T is not *FanfoxChapter", f)
		}
		if !strings.HasPrefix(ch.URL, srv.URL) {
			t.Errorf("chapter %v URL %q is not absolute against %s", f.GetNumber(), ch.URL, srv.URL)
		}
		if _, ok := wantNumbers[f.GetNumber()]; ok {
			wantNumbers[f.GetNumber()] = true
		}
	}
	for num, seen := range wantNumbers {
		if !seen {
			t.Errorf("FetchChapters() did not include chapter %v", num)
		}
	}
}

func TestFanfoxParkedPageIsError(t *testing.T) {
	srv := fanfoxFixtureServer(t, "parked.html")
	m := NewFanfox(&Grabber{URL: srv.URL + "/manga/one_piece/", Settings: &Settings{}})

	title, err := m.FetchTitle()
	if err == nil {
		t.Fatalf("FetchTitle() = %q, want an error for a parked page", title)
	}
	if !strings.Contains(err.Error(), "parked") {
		t.Errorf("FetchTitle() error = %q, want it to mention the parked/blocked page", err)
	}

	chapters, errs := m.FetchChapters()
	if len(errs) == 0 {
		t.Fatalf("FetchChapters() returned %d chapters and no error, want an error", len(chapters))
	}
	if len(chapters) != 0 {
		t.Errorf("FetchChapters() returned %d chapters alongside the error, want 0", len(chapters))
	}
	if !strings.Contains(errs[0].Error(), "parked") {
		t.Errorf("FetchChapters() error = %q, want it to mention the parked/blocked page", errs[0])
	}
}
