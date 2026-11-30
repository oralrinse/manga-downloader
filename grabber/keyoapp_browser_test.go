// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// keyoappBrowserSeriesHTML is the shape kewnscans.org serves for a series page: a
// #chapters container whose direct children are <a> rows, each with a .text-sm
// label. Trimmed down to what the adapter reads.
const keyoappBrowserSeriesHTML = `<html><body>
<div id="chapters">
  <a href="/chapter/comic-2/"><div class="text-sm">Chapter 2</div></a>
  <a href="/chapter/comic-1/"><div class="text-sm">Chapter 1</div></a>
</div>
</body></html>`

// keyoappBrowserChapterHTML is the reader shape: the CDN host is interpolated from the
// inline script and the pages are #pages > img with a bare uid.
const keyoappBrowserChapterHTML = `<html><body>
<script>realUrl = ` + "`" + `https://example.test//cdn.example.org` + "`" + `</script>
<div id="pages"><img uid="aaa"><img uid="bbb"></div>
</body></html>`

func TestKeyoappFallsBackToBrowserForSeriesPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	stubBrowser(t, func(url, selector string) (string, error) {
		if selector != "#chapters" {
			t.Fatalf("selector = %q, want #chapters", selector)
		}
		if !strings.HasPrefix(url, srv.URL) {
			t.Fatalf("browser url = %q, want the series URL", url)
		}
		return keyoappBrowserSeriesHTML, nil
	})

	k := &Keyoapp{Grabber: &Grabber{URL: srv.URL + "/series/bao-bao-tao/"}}
	chapters, errs := k.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("chapters = %d, want 2", len(chapters))
	}
	first := chapters[0].(*KeyoappChapter)
	if first.Number != 1 {
		t.Fatalf("first chapter number = %v, want 1", first.Number)
	}
	if !strings.HasSuffix(first.URL, "/chapter/comic-1/") {
		t.Fatalf("first chapter URL = %q", first.URL)
	}
}

func TestKeyoappFallsBackToBrowserForReaderPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	stubBrowser(t, func(_ string, selector string) (string, error) {
		if selector != "#pages" {
			t.Fatalf("selector = %q, want #pages", selector)
		}
		return keyoappBrowserChapterHTML, nil
	})

	k := &Keyoapp{Grabber: &Grabber{URL: srv.URL + "/series/bao-bao-tao/"}}
	chapter, err := k.FetchChapter(&KeyoappChapter{
		Chapter: Chapter{Number: 1, Title: "Chapter 1"},
		URL:     srv.URL + "/chapter/comic-1/",
	})
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if chapter.PagesCount != 2 {
		t.Fatalf("PagesCount = %d, want 2", chapter.PagesCount)
	}
	if got := chapter.Pages[0].URL; got != "https://cdn.example.org/uploads/aaa" {
		t.Fatalf("page 1 = %q, want https://cdn.example.org/uploads/aaa", got)
	}
}

func TestKeyoappStillReportsRealErrorsWithoutBrowser(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.NotFound(w, nil)
	}))
	defer srv.Close()

	stubBrowser(t, func(string, string) (string, error) {
		t.Fatal("404 must not launch the browser")
		return "", nil
	})

	k := &Keyoapp{Grabber: &Grabber{URL: srv.URL + "/series/gone/"}}
	_, errs := k.FetchChapters()
	if len(errs) == 0 {
		t.Fatal("expected an error for a 404 series page")
	}
	if !strings.Contains(fmt.Sprint(errs[0]), "404") {
		t.Fatalf("error = %v, want it to name the 404", errs[0])
	}
}

var _ = time.Second // keep the import list stable when the timeout helper changes
