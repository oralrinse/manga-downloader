// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

// elftoonFixture loads one of the trimmed real captures in testdata/elftoon.
// Each file keeps only the `self.__next_f.push` chunk that carries the reader
// payload plus the page <img> tags the server rendered, so the flight data and
// the DOM subset are both exactly what elftoon.net served.
func elftoonFixture(t *testing.T, name string) string {
	t.Helper()

	body, err := os.ReadFile("testdata/elftoon/" + name)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}

	return string(body)
}

func TestElftoonTest(t *testing.T) {
	cases := []struct {
		name      string
		url       string
		wantMatch bool
		wantURL   string
	}{
		{
			"live domain is matched untouched",
			"https://elftoon.net/series/comic/urban-god-level-grandmaster",
			true,
			"https://elftoon.net/series/comic/urban-god-level-grandmaster",
		},
		{
			"legacy domain is rewritten to the live one, path preserved",
			"https://elftoon.com/series/comic/urban-god-level-grandmaster/chapter/1",
			true,
			"https://elftoon.net/series/comic/urban-god-level-grandmaster/chapter/1",
		},
		{
			"legacy domain is forced to https",
			"http://elftoon.com/series/comic/x",
			true,
			"https://elftoon.net/series/comic/x",
		},
		{
			"www prefix is accepted",
			"https://www.elftoon.net/series/comic/x",
			true,
			"https://www.elftoon.net/series/comic/x",
		},
		{"lookalike prefix is rejected", "https://notelftoon.net/series/comic/x", false, "https://notelftoon.net/series/comic/x"},
		{"lookalike suffix is rejected", "https://elftoon.net.evil.example/series/comic/x", false, "https://elftoon.net.evil.example/series/comic/x"},
		{"sibling RSC tenant is not claimed", "https://kaynscans.com/series/comic/x", false, "https://kaynscans.com/series/comic/x"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := &Elftoon{rscComic{Grabber: &Grabber{URL: tc.url}}}

			got, err := e.Test()
			if err != nil {
				t.Fatalf("Test() error = %v", err)
			}
			if got != tc.wantMatch {
				t.Fatalf("Test() = %v, want %v", got, tc.wantMatch)
			}
			if e.URL != tc.wantURL {
				t.Errorf("URL after Test() = %q, want %q", e.URL, tc.wantURL)
			}
		})
	}
}

// TestElftoonChapterPagesComeFromFlightNotDOM is the regression this adapter
// exists for: the rendered page only carries the first 3 page images, while the
// flight payload carries all 24. Extracting from the payload must keep the full
// list, in order, without duplicates, and the DOM set must be a subset of it.
func TestElftoonChapterPagesComeFromFlightNotDOM(t *testing.T) {
	const chapterDir = "/uploads/series/urban-god-level-grandmaster/c62627/"

	html := elftoonFixture(t, "chapter-ug-ch1.html")

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("parse fixture DOM: %v", err)
	}
	var dom []string
	doc.Find(`img[alt^="Page "]`).Each(func(_ int, s *goquery.Selection) {
		if src, ok := s.Attr("src"); ok {
			dom = append(dom, src)
		}
	})
	if len(dom) != 3 {
		t.Fatalf("fixture DOM lists %d page images, want the captured 3 (the payload has 24)", len(dom))
	}

	pages, err := rscComicChapterPages(html)
	if err != nil {
		t.Fatalf("rscComicChapterPages() error = %v", err)
	}

	downloadable := rscComicDownloadablePages("https://elftoon.net", pages)
	if len(downloadable) != 24 {
		t.Fatalf("got %d downloadable pages, want all 24 from the payload", len(downloadable))
	}

	seen := map[string]bool{}
	for i, page := range downloadable {
		wantPrefix := fmt.Sprintf("https://elftoon.net%sp%04d-", chapterDir, i+1)
		if !strings.HasPrefix(page.URL, wantPrefix) {
			t.Errorf("page %d = %q, want it under %q (payload order must be preserved)", i+1, page.URL, wantPrefix)
		}
		if page.Number != int64(i+1) {
			t.Errorf("page %d number = %d, want %d", i+1, page.Number, i+1)
		}
		if seen[page.URL] {
			t.Errorf("duplicate page URL %q", page.URL)
		}
		seen[page.URL] = true
		if !strings.Contains(page.URL, chapterDir) {
			t.Errorf("page %d = %q, want a URL from chapter directory %q", i+1, page.URL, chapterDir)
		}
	}

	for _, src := range dom {
		if !seen["https://elftoon.net"+src] {
			t.Errorf("DOM image %q is not in the extracted list", src)
		}
	}
}

// TestElftoonSecondSeriesShapeAndIsolation checks the contract on a different
// series (and chapter) to prove it is the platform's shape, not a one-off, and
// that no page leaks in from the other captured chapter.
func TestElftoonSecondSeriesShapeAndIsolation(t *testing.T) {
	const (
		seriesDir  = "/uploads/series/i-may-be-a-beginner-but-im-actually-a-level-99-overpowered-player/c63775/"
		wantPrefix = "https://elftoon.net" + seriesDir
	)

	pages, err := rscComicChapterPages(elftoonFixture(t, "chapter-level99-ch1.html"))
	if err != nil {
		t.Fatalf("rscComicChapterPages() error = %v", err)
	}

	downloadable := rscComicDownloadablePages("https://elftoon.net", pages)
	if len(downloadable) != 20 {
		t.Fatalf("got %d downloadable pages, want the captured 20", len(downloadable))
	}

	urban, err := rscComicChapterPages(elftoonFixture(t, "chapter-ug-ch1.html"))
	if err != nil {
		t.Fatalf("rscComicChapterPages(urban-god) error = %v", err)
	}
	otherChapter := map[string]bool{}
	for _, p := range rscComicDownloadablePages("https://elftoon.net", urban) {
		otherChapter[p.URL] = true
	}

	for i, page := range downloadable {
		want := fmt.Sprintf("%sp%04d-", wantPrefix, i+1)
		if !strings.HasPrefix(page.URL, want) {
			t.Errorf("page %d = %q, want it under %q", i+1, page.URL, want)
		}
		if otherChapter[page.URL] {
			t.Errorf("page %d %q belongs to the other captured chapter", i+1, page.URL)
		}
	}
}

// TestElftoonLockedChapterYieldsNoDownloadablePages proves a preview-only page
// is never mistaken for a complete chapter: a coin-locked chapter still lists
// its pages, but every imageUrl is redacted, so extraction yields zero
// downloadable pages and FetchChapter fails instead of packing a preview.
func TestElftoonLockedChapterYieldsNoDownloadablePages(t *testing.T) {
	html := elftoonFixture(t, "chapter-level99-ch39-locked.html")

	pages, err := rscComicChapterPages(html)
	if err != nil {
		t.Fatalf("rscComicChapterPages() error = %v", err)
	}
	if len(pages) != 18 {
		t.Fatalf("locked chapter lists %d pages, want the captured 18", len(pages))
	}
	for i, page := range pages {
		if strings.TrimSpace(page.ImageURL) != "" {
			t.Fatalf("page %d of a coin-locked chapter carries imageUrl %q", i+1, page.ImageURL)
		}
	}

	if got := rscComicDownloadablePages("https://elftoon.net", pages); len(got) != 0 {
		t.Fatalf("rscComicDownloadablePages() returned %d pages for a preview-only chapter, want 0", len(got))
	}

	if strings.Contains(html, `alt="Page `) {
		t.Error("the locked fixture unexpectedly renders page images")
	}
}
