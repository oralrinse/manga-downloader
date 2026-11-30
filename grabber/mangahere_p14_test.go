// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestMangahereBaseUrlCanonical(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		// the apex host answers a 301 whose 162-byte body has no series
		// markup; the www host serves the real page (P14 E08)
		{"https://mangahere.cc/manga/one_piece_1/", "https://www.mangahere.cc"},
		{"https://www.mangahere.cc/manga/one_piece_1/", "https://www.mangahere.cc"},
		{"https://m.mangahere.cc/manga/one_piece_1/", "https://m.mangahere.cc"},
	}

	for _, c := range cases {
		m := Mangahere{Grabber: &Grabber{URL: c.url}}
		if got := m.BaseUrl(); got != c.want {
			t.Errorf("BaseUrl(%q) = %q, want %q", c.url, got, c.want)
		}
	}
}

func TestMangahereSeriesFixture(t *testing.T) {
	body, err := os.ReadFile("testdata/mangahere/series.html")
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/manga/one_piece_1/" {
			t.Errorf("unexpected path %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	m := NewMangahere(&Grabber{URL: srv.URL + "/manga/one_piece_1/"})

	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if title != "One Piece" {
		t.Errorf("title = %q", title)
	}

	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters: %v", errs)
	}
	if len(chapters) != 3 {
		t.Fatalf("chapters = %d, want 3", len(chapters))
	}
	want := []float64{1200, 1199, 1198}
	for i, c := range chapters {
		if c.GetNumber() != want[i] {
			t.Errorf("chapter[%d] number = %v, want %v", i, c.GetNumber(), want[i])
		}
	}
	first := chapters[0].(*MangahereChapter)
	if first.URL != srv.URL+"/manga/one_piece_1/v98/c1200/1.html" {
		t.Errorf("chapter URL = %q", first.URL)
	}
}

// TestMangahereGateDetected pins the fix for P14 E08: the parking
// interstitial is HTTP 200 with no series markup, so it used to surface as an
// empty title / "No chapters found" with no error at all.
func TestMangahereGateDetected(t *testing.T) {
	body, err := os.ReadFile("testdata/mangahere/parking.html")
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	m := NewMangahere(&Grabber{URL: srv.URL + "/manga/one_piece_1/"})

	if _, err := m.FetchTitle(); err == nil || !strings.Contains(err.Error(), "parking.mangahere.cc") {
		t.Errorf("FetchTitle error = %v, want one naming parking.mangahere.cc", err)
	}

	if _, errs := m.FetchChapters(); len(errs) == 0 {
		t.Error("FetchChapters returned no error for the parking interstitial")
	}
}
