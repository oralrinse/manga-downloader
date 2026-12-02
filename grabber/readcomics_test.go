// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadcomicsTest(t *testing.T) {
	cases := []struct {
		name      string
		url       string
		wantMatch bool
		wantURL   string
	}{
		{"series page is matched untouched", "https://readcomicsonline.lol/comic/Absolute-Superman/", true, "https://readcomicsonline.lol/comic/Absolute-Superman/"},
		{"www prefix is accepted", "https://www.readcomicsonline.lol/comic/Absolute-Superman/", true, "https://www.readcomicsonline.lol/comic/Absolute-Superman/"},
		{"reader page is rewritten to its series page", "https://readcomicsonline.lol/comic/Absolute-Superman/12/", true, "https://readcomicsonline.lol/comic/Absolute-Superman"},
		{"foreign host is rejected", "https://elftoon.net/series/comic/x", false, "https://elftoon.net/series/comic/x"},
		{"lookalike suffix is rejected", "https://readcomicsonline.lol.evil.example/comic/x/", false, "https://readcomicsonline.lol.evil.example/comic/x/"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &Readcomics{rscComic{Grabber: &Grabber{URL: tc.url}}}

			got, err := r.Test()
			if err != nil {
				t.Fatalf("Test() error = %v", err)
			}
			if got != tc.wantMatch {
				t.Fatalf("Test() = %v, want %v", got, tc.wantMatch)
			}
			if r.URL != tc.wantURL {
				t.Errorf("URL after Test() = %q, want %q", r.URL, tc.wantURL)
			}
		})
	}
}

// readcomicsSeriesHTML is a trimmed capture of a readcomicsonline.lol series
// page: the chapter list is server-rendered anchors (no flight array), and the
// page also carries unrelated links that must not be mistaken for chapters.
const readcomicsSeriesHTML = `<html><body>
<h1>Absolute Superman</h1>
<nav><a href="/comic/Absolute-Superman/2/">2</a>
<a href="/comic/Absolute-Superman/1/">1</a>
<a href="/comic/Absolute-Superman/2/">2</a>
<a href="/comic/Absolute-Superman/10/">10</a></nav>
<div class="read"><a href="/read/absolute-superman/en/0/1/">read online</a></div>
<a href="/comic/Other-Series/1/">other</a>
</body></html>`

func TestReadcomicsFetchChapters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, readcomicsSeriesHTML)
	}))
	defer srv.Close()

	r := &Readcomics{rscComic{Grabber: &Grabber{URL: srv.URL + "/comic/Absolute-Superman/"}}}
	chapters, errs := r.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors = %v", errs)
	}
	if len(chapters) != 3 {
		t.Fatalf("len(chapters) = %d, want 3 (deduped, other series excluded)", len(chapters))
	}

	wantNumbers := []float64{1, 2, 10}
	for i, want := range wantNumbers {
		if got := chapters[i].GetNumber(); got != want {
			t.Errorf("chapter %d number = %v, want %v", i, got, want)
		}
	}

	rc, ok := chapters[0].(*RSCComicChapter)
	if !ok {
		t.Fatalf("chapter type = %T, want *RSCComicChapter", chapters[0])
	}
	if want := srv.URL + "/comic/Absolute-Superman/1/"; rc.URL != want {
		t.Errorf("first chapter URL = %q, want %q", rc.URL, want)
	}
}

func TestReadcomicsFetchChaptersReportsMissingList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body><h1>Nothing here</h1><p>no links</p></body></html>`)
	}))
	defer srv.Close()

	r := &Readcomics{rscComic{Grabber: &Grabber{URL: srv.URL + "/comic/empty/"}}}
	chapters, errs := r.FetchChapters()
	if len(chapters) != 0 {
		t.Fatalf("len(chapters) = %d, want 0", len(chapters))
	}
	if len(errs) == 0 {
		t.Fatal("FetchChapters() reported no error for a page without chapter links")
	}
}

func TestReadcomicsFetchTitle(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body><h1> Absolute   Superman </h1></body></html>`)
	}))
	defer srv.Close()

	r := &Readcomics{rscComic{Grabber: &Grabber{URL: srv.URL + "/comic/absolute-superman/"}}}
	title, err := r.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle() error = %v", err)
	}
	if title != "Absolute Superman" {
		t.Errorf("title = %q, want %q", title, "Absolute Superman")
	}
}

// TestRscComicDownloadablePagesAcceptsUrlKey covers the readcomics payload
// shape: pages keyed "url" with absolute CDN links instead of "imageUrl" with
// site-relative paths. Both must survive, and imageUrl must keep winning when
// a payload carries the two keys.
func TestRscComicDownloadablePagesAcceptsUrlKey(t *testing.T) {
	pages := []rscComicPage{
		{URL: "https://cdn.readcomicsonline.lol/pages/Absolute-Superman/1/p001.webp"},
		{ImageURL: "/uploads/a/2.webp"},
		{ImageURL: "/uploads/wins.webp", URL: "https://cdn.example/ignored.webp"},
		{},
	}

	got := rscComicDownloadablePages("https://readcomicsonline.lol", pages)
	if len(got) != 3 {
		t.Fatalf("len(pages) = %d, want 3 (the empty entry is dropped)", len(got))
	}

	wantURLs := []string{
		"https://cdn.readcomicsonline.lol/pages/Absolute-Superman/1/p001.webp",
		"https://readcomicsonline.lol/uploads/a/2.webp",
		"https://readcomicsonline.lol/uploads/wins.webp",
	}
	for i, want := range wantURLs {
		if got[i].URL != want {
			t.Errorf("page %d URL = %q, want %q", i, got[i].URL, want)
		}
		if want := int64(i + 1); got[i].Number != want {
			t.Errorf("page %d Number = %d, want %d", i, got[i].Number, want)
		}
	}
}
