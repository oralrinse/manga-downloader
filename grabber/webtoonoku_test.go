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

func webtoonokuFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "webtoonoku", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestWebtoonokuTest(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"https://webtoonoku.org/manhwa/martial-peak/", true},
		{"https://webtoonoku.org/manhwa/tales-of-demons-and-gods/", true},
		{"http://www.webtoonoku.org/manhwa/martial-peak", true},
		{"https://webtoonoku.org/martial-peak-chapter-3867/", true},
		{"https://webtoonoku.org/tales-of-demons-and-gods-chapter-498-5/", true},
		// non-content routes carry no chapter list
		{"https://webtoonoku.org/", false},
		{"https://webtoonoku.org/manhwa/", false},
		{"https://webtoonoku.org/?s=martial", false},
		{"https://webtoonoku.org/blog/", false},
		// lookalike hosts must not match
		{"https://webtoonoku.org.evil.io/manhwa/martial-peak/", false},
		{"https://notwebtoonoku.org/manhwa/martial-peak/", false},
	}

	for _, tt := range tests {
		w := &Webtoonoku{Grabber: &Grabber{URL: tt.url}}
		got, err := w.Test()
		if err != nil {
			t.Fatalf("Test(%q) returned error: %v", tt.url, err)
		}
		if got != tt.want {
			t.Errorf("Test(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}

func webtoonokuFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	series := webtoonokuFixture(t, "series.html")
	chapter := webtoonokuFixture(t, "chapter.html")
	chapterRel := webtoonokuFixture(t, "chapter_rel.html")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/manhwa/martial-peak/":
			w.Write(series)
		case "/martial-peak-chapter-3/":
			w.Write(chapter)
		case "/martial-peak-chapter-2/":
			w.Write(chapterRel)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestWebtoonokuFixtureChapters(t *testing.T) {
	srv := webtoonokuFixtureServer(t)

	w := &Webtoonoku{Grabber: &Grabber{URL: srv.URL + "/manhwa/martial-peak/"}}

	title, err := w.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if want := "Martial Peak"; title != want {
		t.Errorf("title = %q, want %q", title, want)
	}

	chapters, errs := w.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	// 7 anchors: the duplicated Ch 3867 row is deduped by URL and the
	// href="#" row is not a chapter, leaving 5 rows in DOM order (newest first)
	if len(chapters) != 5 {
		t.Fatalf("got %d chapters, want 5", len(chapters))
	}
	for i, want := range []float64{3867, 3866, 3865, 3864, 498.5} {
		if got := chapters[i].GetNumber(); got != want {
			t.Errorf("chapter %d number = %v, want %v", i, got, want)
		}
	}
	if got := chapters[0].GetTitle(); got != "Ch 3867" {
		t.Errorf("first chapter title = %q, want %q", got, "Ch 3867")
	}
	// the grid is newest first, so SortOrder counts down as the list advances
	for i, want := range []float64{5, 4, 3, 2, 1} {
		if got := chapters[i].(*WebtoonokuChapter).GetSortOrder(); got != want {
			t.Errorf("chapter %d SortOrder = %v, want %v", i, got, want)
		}
	}
	// absolute anchors are kept as-is
	if got := chapters[0].(*WebtoonokuChapter).URL; got != "https://webtoonoku.org/martial-peak-chapter-3867/" {
		t.Errorf("first chapter URL = %q", got)
	}
	// root-relative anchors are resolved against the series page
	if got, want := chapters[3].(*WebtoonokuChapter).URL, srv.URL+"/martial-peak-chapter-3864/"; got != want {
		t.Errorf("relative chapter URL = %q, want %q", got, want)
	}
}

func TestWebtoonokuFixturePages(t *testing.T) {
	srv := webtoonokuFixtureServer(t)

	w := &Webtoonoku{Grabber: &Grabber{URL: srv.URL + "/manhwa/martial-peak/"}}
	chapters, _ := w.FetchChapters()
	if len(chapters) == 0 {
		t.Fatal("no chapters parsed")
	}

	ch, err := w.FetchChapter(&WebtoonokuChapter{
		Chapter: Chapter{Number: 3, Title: "Ch 3"},
		URL:     srv.URL + "/martial-peak-chapter-3/",
	})
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	// four lazy containers, but the fourth only carries the no-image.svg
	// placeholder, so it is not a page
	if len(ch.Pages) != 3 {
		t.Fatalf("got %d pages, want 3", len(ch.Pages))
	}
	if got := ch.Pages[0].URL; got != "https://cdn-2.webtoon-oku.net/webtoon/manga_5f0ec1891096f/05734ef1905ade14d982a4e8457900b1/003.jpg" {
		t.Errorf("first page URL = %q", got)
	}
	// the second page comes from the other CDN host (WebP) and is kept as-is
	if got := ch.Pages[1].URL; got != "https://media.okutoon.com/chapters/637/78171/tales-of-demons-and-gods_bolum-498-5_001_39e60e4110.webp" {
		t.Errorf("second page URL = %q", got)
	}
	// the third image is root-relative and resolves against the chapter URL
	if got, want := ch.Pages[2].URL, srv.URL+"/wp-content/uploads/pages/016.jpg"; got != want {
		t.Errorf("third page URL = %q, want %q", got, want)
	}
	if ch.Language != "tr" {
		t.Errorf("Language = %q, want tr", ch.Language)
	}
	if ch.PagesCount != 3 {
		t.Errorf("PagesCount = %d, want 3", ch.PagesCount)
	}
	if ch.GetNumber() != 3 {
		t.Errorf("Number = %v, want 3", ch.GetNumber())
	}
}

func TestWebtoonokuChapterURLResolvesSeries(t *testing.T) {
	srv := webtoonokuFixtureServer(t)

	// a reader URL pasted into the CLI is normalised through the reader title
	// link back to its series
	w := &Webtoonoku{Grabber: &Grabber{URL: srv.URL + "/martial-peak-chapter-2/"}}

	chapters, errs := w.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 5 {
		t.Fatalf("got %d chapters, want 5", len(chapters))
	}
	if got := chapters[1].GetNumber(); got != 3866 {
		t.Errorf("second chapter number = %v, want 3866", got)
	}
}

func TestWebtoonokuChapterNumber(t *testing.T) {
	tests := []struct {
		raw   string
		want  float64
		found bool
	}{
		{"3867", 3867, true},
		{"498.5", 498.5, true},
		{"498-5", 498.5, true},
		{"", 0, false},
		{"abc", 0, false},
	}
	for _, tt := range tests {
		got, ok := webtoonokuChapterNumber(tt.raw)
		if ok != tt.found || got != tt.want {
			t.Errorf("webtoonokuChapterNumber(%q) = %v, %v; want %v, %v", tt.raw, got, ok, tt.want, tt.found)
		}
	}
}

func TestWebtoonokuResolveURL(t *testing.T) {
	base, err := url.Parse("https://webtoonoku.org/martial-peak-chapter-1/")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		raw  string
		want string
	}{
		{"https://cdn-2.webtoon-oku.net/a.jpg", "https://cdn-2.webtoon-oku.net/a.jpg"},
		{"//media.okutoon.com/a.webp", "https://media.okutoon.com/a.webp"},
		{"/pages/a.jpg", "https://webtoonoku.org/pages/a.jpg"},
		{"pages/a.jpg", "https://webtoonoku.org/martial-peak-chapter-1/pages/a.jpg"},
	}
	for _, tt := range tests {
		if got := webtoonokuResolveURL(base, tt.raw); got != tt.want {
			t.Errorf("webtoonokuResolveURL(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}
