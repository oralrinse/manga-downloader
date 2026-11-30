// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// renrensmFixture serves the two pages saved from renrensm.com: the series
// page (/man-hua-yu-edu/655864.html, "郑本左的AV特攻队") and its first chapter.
// The listing is rendered twice in two ul.content_playlist containers, so the
// fixture pins the dedupe-by-URL behaviour and the "第N话" numbering.
func renrensmFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "renrensm", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestRenrensmFixtureChaptersAndPages(t *testing.T) {
	series := renrensmFixture(t, "series.html")
	chapter := renrensmFixture(t, "chapter.html")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/man-hua-yu-edu/655864.html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(series)
		case "/man-hua-yu-edu/655864/biliytAEJQJELVyTGUxY.html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(chapter)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	m := &Renrensm{Grabber: &Grabber{URL: srv.URL + "/man-hua-yu-edu/655864.html"}}
	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	// 15 numbered chapters once the duplicated preview/full containers are
	// deduped; the "最终话" row carries no number and is skipped, and the
	// first hidden row (anchor text "开始阅读") is only kept by its preview
	// twin, which is titled "第1话"
	if len(chapters) != 15 {
		t.Fatalf("got %d chapters, want 15", len(chapters))
	}

	sorted := chapters.SortByNumber()
	if got := sorted[0].GetNumber(); got != 1 {
		t.Errorf("first chapter number = %v, want 1", got)
	}
	if got := sorted[len(sorted)-1].GetNumber(); got != 15 {
		t.Errorf("last chapter number = %v, want 15", got)
	}

	var first *RenrensmChapter
	for _, c := range sorted {
		if c.GetNumber() == 1 {
			first = c.(*RenrensmChapter)
			break
		}
	}
	if first == nil {
		t.Fatal("chapter 1 not found")
	}

	ch, err := m.FetchChapter(first)
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	// every page is an img.lazyload[data-original]; the 16 rows in the fixture
	// are the site's pages (the tracking pixel has no data-original)
	if got := len(ch.Pages); got != 16 {
		t.Errorf("got %d pages, want 16", got)
	}
	if len(ch.Pages) > 0 && ch.Pages[0].URL == "" {
		t.Error("first page has an empty URL")
	}
}
