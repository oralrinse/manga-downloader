// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func jjmhwFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "jjmhw", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestJjmhwTest(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"https://jjmhw.cc/book/1246", true},
		{"https://jjmhw.cc/chapter/58437", true},
		{"http://www.jjmhw.cc/book/1246", true},
		{"https://jjmhw2.top/book/1246", true},
		{"https://mxshm.top/chapter/58437", true},
		// the homepage and listings carry no book
		{"https://jjmhw.cc/", false},
		{"https://jjmhw.cc/booklist/", false},
		// lookalike hosts must not match
		{"https://jjmhw.cc.evil.io/book/1246", false},
		{"https://notjjmhw.cc/book/1246", false},
		{"https://jjmhw.cc.example/book/1246", false},
	}

	for _, tt := range tests {
		m := &Jjmhw{Grabber: &Grabber{URL: tt.url}}
		got, err := m.Test()
		if err != nil {
			t.Fatalf("Test(%q) returned error: %v", tt.url, err)
		}
		if got != tt.want {
			t.Errorf("Test(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}

func jjmhwFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	series := jjmhwFixture(t, "series.html")
	seriesH1 := jjmhwFixture(t, "series_h1.html")
	chapter := jjmhwFixture(t, "chapter.html")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/book/1246":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(series)
		case "/book/1029":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(seriesH1)
		case "/chapter/58437":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(chapter)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestJjmhwFixtureChapters(t *testing.T) {
	srv := jjmhwFixtureServer(t)

	m := &Jjmhw{Grabber: &Grabber{URL: srv.URL + "/book/1246"}}

	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if want := "朋友媽媽我天菜"; title != want {
		t.Errorf("title = %q, want %q", title, want)
	}

	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	// 5 rows: the unnumbered 預告篇 and the duplicated 第1話 row are dropped,
	// and the recommended-series link outside the list is not a chapter
	if len(chapters) != 3 {
		t.Fatalf("got %d chapters, want 3", len(chapters))
	}
	for i, want := range []float64{1, 2, 3} {
		if got := chapters[i].GetNumber(); got != want {
			t.Errorf("chapter %d number = %v, want %v", i, got, want)
		}
	}
	if got := chapters[0].GetTitle(); got != "第1話-在朋友家裡遇見理想對象" {
		t.Errorf("first chapter title = %q", got)
	}
	if got := chapters[0].(*JjmhwChapter).GetSortOrder(); got != 1 {
		t.Errorf("first chapter SortOrder = %v, want 1", got)
	}
}

func TestJjmhwFixtureTitleH1Template(t *testing.T) {
	srv := jjmhwFixtureServer(t)

	m := &Jjmhw{Grabber: &Grabber{URL: srv.URL + "/book/1029"}}
	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	// the newer template has no .detail-main-info-title; the banner h1 carries
	// the name
	if want := "太妹攻略指南"; title != want {
		t.Errorf("title = %q, want %q", title, want)
	}
}

func TestJjmhwFixturePages(t *testing.T) {
	srv := jjmhwFixtureServer(t)

	m := &Jjmhw{Grabber: &Grabber{URL: srv.URL + "/book/1246"}}
	chapters, _ := m.FetchChapters()
	if len(chapters) == 0 {
		t.Fatal("no chapters parsed")
	}

	ch, err := m.FetchChapter(chapters[0])
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	// three data-original images in div.comiclist; the empty one and the
	// recommendation cover outside the container are not pages
	if len(ch.Pages) != 3 {
		t.Fatalf("got %d pages, want 3", len(ch.Pages))
	}
	if got := ch.Pages[0].URL; got != "https://cdn.jjmhw.example/static/upload/book/1246/58437/5257498.jpg" {
		t.Errorf("first page URL = %q", got)
	}
	// the third image is root-relative and is resolved against the chapter URL
	if got, want := ch.Pages[2].URL, srv.URL+"/static/upload/book/1246/58437/5257500.jpg"; got != want {
		t.Errorf("third page URL = %q, want %q", got, want)
	}
	if ch.Language != "zh" {
		t.Errorf("Language = %q, want zh", ch.Language)
	}
	if ch.PagesCount != 3 {
		t.Errorf("PagesCount = %d, want 3", ch.PagesCount)
	}
}

func TestJjmhwChapterURLResolvesSeries(t *testing.T) {
	srv := jjmhwFixtureServer(t)

	// a reader URL pasted into the CLI is normalised through the chapter page's
	// breadcrumb back to its book
	m := &Jjmhw{Grabber: &Grabber{URL: srv.URL + "/chapter/58437"}}
	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 3 {
		t.Fatalf("got %d chapters, want 3", len(chapters))
	}
	if got := chapters[1].GetNumber(); got != 2 {
		t.Errorf("second chapter number = %v, want 2", got)
	}
}

func TestJjmhwResolveURL(t *testing.T) {
	base, err := url.Parse("https://jjmhw.cc/chapter/58437")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		raw  string
		want string
	}{
		{"https://cdn.example/a.jpg", "https://cdn.example/a.jpg"},
		{"http://cdn.example/a.jpg", "http://cdn.example/a.jpg"},
		{"//cdn.example/a.jpg", "https://cdn.example/a.jpg"},
		{"/static/upload/a.jpg", "https://jjmhw.cc/static/upload/a.jpg"},
		{"img/a.jpg", "https://jjmhw.cc/chapter/img/a.jpg"},
	}
	for _, tt := range tests {
		if got := jjmhwResolveURL(base, tt.raw); got != tt.want {
			t.Errorf("jjmhwResolveURL(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}
