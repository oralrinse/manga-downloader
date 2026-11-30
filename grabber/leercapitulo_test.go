// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func leerCapituloFixture(t *testing.T, name string) []byte {
	t.Helper()

	body, err := os.ReadFile(filepath.Join("testdata", "leercapitulo", name))
	if err != nil {
		t.Fatalf("cannot read fixture %s: %v", name, err)
	}

	return body
}

// leerCapituloServer serves the given path -> fixture body map. Any other path
// answers 404, which the http package turns into an error (so a test that
// accidentally hits an unexpected path fails instead of silently succeeding).
func leerCapituloServer(t *testing.T, routes map[string][]byte) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	return srv
}

func leerCapituloNew(t *testing.T, pageURL string) *LeerCapitulo {
	t.Helper()

	return NewLeerCapitulo(&Grabber{URL: pageURL})
}

func leerCapituloAssertTyped(t *testing.T, err error, want error, substrings ...string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected error wrapping %q, got nil", want)
	}
	if !errors.Is(err, want) {
		t.Fatalf("error %q does not wrap %q", err, want)
	}
	for _, sub := range substrings {
		if !strings.Contains(err.Error(), sub) {
			t.Fatalf("error %q does not mention %q", err, sub)
		}
	}
}

func TestLeercapituloTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://leercapitulo.co/manga/0cj9hhn6di/kingdom/", true},
		{"https://www.leercapitulo.co/manga/0cj9hhn6di/kingdom", true},
		{"http://leercapitulo.co/manga/6ielisg7jn/0-zero/", true},
		{"https://leercapitulo.co/leer/0cj9hhn6di/kingdom/895/", true},
		{"https://www.leercapitulo.co/leer/0cj9hhn6di/kingdom/733.5/", true},
		{"https://leercapitulo.co/leer/6ielisg7jn/0-zero/4", true},

		// Catalog / home: no manga id, must stay with the plain grabber.
		{"https://leercapitulo.co/", false},
		{"https://leercapitulo.co/manga/", false},
		{"https://leercapitulo.co/manga/?genre=sci-fi", false},
		{"https://www.leercapitulo.co/lista", false},
		// Reader without a chapter number is not a chapter URL.
		{"https://leercapitulo.co/leer/0cj9hhn6di/kingdom/", false},
		// Foreign host.
		{"https://example.com/manga/0cj9hhn6di/kingdom/", false},
		{"https://leercapitulo.co.evil.example/manga/0cj9hhn6di/kingdom/", false},
		// Unsupported scheme.
		{"ftp://leercapitulo.co/manga/0cj9hhn6di/kingdom/", false},
		{"", false},
		{"not a url", false},
	}

	for _, tc := range cases {
		t.Run(tc.url, func(t *testing.T) {
			got, err := leerCapituloNew(t, tc.url).Test()
			if err != nil {
				t.Fatalf("Test(%q) returned error: %v", tc.url, err)
			}
			if got != tc.want {
				t.Errorf("Test(%q) = %v, want %v", tc.url, got, tc.want)
			}
		})
	}
}

func TestLeercapituloSeriesURL(t *testing.T) {
	cases := []struct{ in, want string }{
		{
			"https://leercapitulo.co/leer/0cj9hhn6di/kingdom/733.5/?foo=bar#pages",
			"https://leercapitulo.co/manga/0cj9hhn6di/kingdom/",
		},
		{
			"https://leercapitulo.co/leer/6ielisg7jn/0-zero/4",
			"https://leercapitulo.co/manga/6ielisg7jn/0-zero/",
		},
		{
			"https://leercapitulo.co/manga/0cj9hhn6di/kingdom/",
			"https://leercapitulo.co/manga/0cj9hhn6di/kingdom/",
		},
	}

	for _, tc := range cases {
		got, err := leerCapituloNew(t, tc.in).seriesURL()
		if err != nil {
			t.Fatalf("seriesURL(%q) returned error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("seriesURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLeercapituloFetchTitle(t *testing.T) {
	t.Run("real series page", func(t *testing.T) {
		srv := leerCapituloServer(t, map[string][]byte{
			"/manga/6ielisg7jn/0-zero/": leerCapituloFixture(t, "series-0-zero-real.html"),
		})

		title, err := leerCapituloNew(t, srv.URL+"/manga/6ielisg7jn/0-zero/").FetchTitle()
		if err != nil {
			t.Fatalf("FetchTitle returned error: %v", err)
		}
		if title != "0 -zero-" {
			t.Errorf("FetchTitle = %q, want %q", title, "0 -zero-")
		}
	})

	t.Run("h1.h3 fallback", func(t *testing.T) {
		body := []byte(`<!DOCTYPE html><html><body><h1 class="h3">Fallback title</h1></body></html>`)
		srv := leerCapituloServer(t, map[string][]byte{"/manga/abcdefgh12/fallback/": body})

		title, err := leerCapituloNew(t, srv.URL+"/manga/abcdefgh12/fallback/").FetchTitle()
		if err != nil {
			t.Fatalf("FetchTitle returned error: %v", err)
		}
		if title != "Fallback title" {
			t.Errorf("FetchTitle = %q, want %q", title, "Fallback title")
		}
	})

	t.Run("no title is a typed error", func(t *testing.T) {
		body := []byte(`<!DOCTYPE html><html><body><div id="chapterList"></div></body></html>`)
		srv := leerCapituloServer(t, map[string][]byte{"/manga/abcdefgh12/notitle/": body})

		_, err := leerCapituloNew(t, srv.URL+"/manga/abcdefgh12/notitle/").FetchTitle()
		leerCapituloAssertTyped(t, err, errLeerCapituloMarkupChanged, "/manga/abcdefgh12/notitle/")
	})
}

func TestLeercapituloFetchChaptersRealSeries(t *testing.T) {
	srv := leerCapituloServer(t, map[string][]byte{
		"/manga/6ielisg7jn/0-zero/": leerCapituloFixture(t, "series-0-zero-real.html"),
	})

	chapters, errs := leerCapituloNew(t, srv.URL+"/manga/6ielisg7jn/0-zero/").FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters returned errors: %v", errs)
	}
	if len(chapters) != 4 {
		t.Fatalf("FetchChapters returned %d chapters, want 4", len(chapters))
	}

	wantNumbers := []float64{4, 3, 2, 1}
	wantTitles := []string{"Capitulo 4", "Capitulo 3", "Capitulo 2", "Capitulo 1"}
	for i, want := range wantNumbers {
		if got := chapters[i].GetNumber(); got != want {
			t.Errorf("chapters[%d].Number = %v, want %v", i, got, want)
		}
		if got := chapters[i].GetTitle(); got != wantTitles[i] {
			t.Errorf("chapters[%d].Title = %q, want %q", i, got, wantTitles[i])
		}
	}

	first, ok := chapters[0].(*LeerCapituloChapter)
	if !ok {
		t.Fatalf("chapter type = %T, want *LeerCapituloChapter", chapters[0])
	}
	if want := srv.URL + "/leer/6ielisg7jn/0-zero/4/"; first.URL != want {
		t.Errorf("first chapter URL = %q, want %q", first.URL, want)
	}
	if first.Date != "2026-10-13" {
		t.Errorf("first chapter date = %q, want %q", first.Date, "2026-10-13")
	}
}

// Proves decimal chapters, href dedupe (8 anchors, 7 unique), and DOM order.
func TestLeercapituloFetchChaptersDecimalAndDedupe(t *testing.T) {
	srv := leerCapituloServer(t, map[string][]byte{
		"/manga/0cj9hhn6di/kingdom/": leerCapituloFixture(t, "series.html"),
	})

	chapters, errs := leerCapituloNew(t, srv.URL+"/manga/0cj9hhn6di/kingdom/").FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters returned errors: %v", errs)
	}
	if len(chapters) != 7 {
		t.Fatalf("FetchChapters returned %d chapters, want 7 (8 anchors, 1 duplicate href)", len(chapters))
	}

	wantNumbers := []float64{895, 733.5, 700, 52.05, 3, 1, 0}
	for i, want := range wantNumbers {
		chapter, ok := chapters[i].(*LeerCapituloChapter)
		if !ok {
			t.Fatalf("chapter %d type = %T, want *LeerCapituloChapter", i, chapters[i])
		}
		if got := chapter.GetNumber(); got != want {
			t.Errorf("chapters[%d].Number = %v, want %v", i, got, want)
		}
		if got := chapter.GetSortOrder(); got != float64(i) {
			t.Errorf("chapters[%d].SortOrder = %v, want %v", i, got, i)
		}
	}

	if got := chapters[1].GetTitle(); got != "Capitulo 733.5" {
		t.Errorf("chapters[1].Title = %q, want %q", got, "Capitulo 733.5")
	}

	// The duplicate row must not appear twice.
	seen := map[float64]int{}
	for _, c := range chapters {
		seen[c.GetNumber()]++
	}
	if seen[895] != 1 {
		t.Errorf("chapter 895 appears %d times, want 1", seen[895])
	}

	last, ok := chapters[6].(*LeerCapituloChapter)
	if !ok {
		t.Fatalf("chapter type = %T", chapters[6])
	}
	if want := srv.URL + "/leer/0cj9hhn6di/kingdom/0/"; last.URL != want {
		t.Errorf("last chapter URL = %q, want %q", last.URL, want)
	}
}

func TestLeercapituloFetchChaptersEmptyContainer(t *testing.T) {
	srv := leerCapituloServer(t, map[string][]byte{
		"/manga/abcdefgh12/empty/": leerCapituloFixture(t, "series-empty.html"),
	})

	_, errs := leerCapituloNew(t, srv.URL+"/manga/abcdefgh12/empty/").FetchChapters()
	if len(errs) != 1 {
		t.Fatalf("FetchChapters returned %d errors, want 1", len(errs))
	}
	leerCapituloAssertTyped(t, errs[0], errLeerCapituloMarkupChanged, "div#chapterList", "/manga/abcdefgh12/empty/")

	if errors.Is(errs[0], errLeerCapituloChapterUnavailable) {
		t.Errorf("empty series list must not be reported as a missing chapter: %v", errs[0])
	}
}

// Old-generation markup must fail with a typed "site changed" error instead of
// being read as an empty (successful) chapter list.
func TestLeercapituloFetchChaptersOldMarkup(t *testing.T) {
	srv := leerCapituloServer(t, map[string][]byte{
		"/manga/6ielisg7jn/old-generation/": leerCapituloFixture(t, "series-no-container.html"),
	})

	chapters, errs := leerCapituloNew(t, srv.URL+"/manga/6ielisg7jn/old-generation/").FetchChapters()
	if len(chapters) != 0 {
		t.Fatalf("FetchChapters returned %d chapters on old markup, want 0", len(chapters))
	}
	if len(errs) != 1 {
		t.Fatalf("FetchChapters returned %d errors, want 1", len(errs))
	}
	leerCapituloAssertTyped(t, errs[0], errLeerCapituloMarkupChanged, "div#chapterList")
	if errors.Is(errs[0], errLeerCapituloChapterUnavailable) {
		t.Errorf("old series markup must not be reported as a missing chapter: %v", errs[0])
	}
}

func TestLeercapituloFetchChaptersSkipsAnnouncementRows(t *testing.T) {
	srv := leerCapituloServer(t, map[string][]byte{
		"/manga/6ielisg7jn/announcements/": leerCapituloFixture(t, "series-announcement.html"),
	})

	chapters, errs := leerCapituloNew(t, srv.URL+"/manga/6ielisg7jn/announcements/").FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters returned errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("FetchChapters returned %d chapters, want 2", len(chapters))
	}

	wantNumbers := []float64{12, 11}
	for i, want := range wantNumbers {
		if got := chapters[i].GetNumber(); got != want {
			t.Errorf("chapters[%d].Number = %v, want %v", i, got, want)
		}
	}
}

func TestLeercapituloFetchChaptersUnparsableRow(t *testing.T) {
	srv := leerCapituloServer(t, map[string][]byte{
		"/manga/6ielisg7jn/unparsable/": leerCapituloFixture(t, "series-unparsable.html"),
	})

	_, errs := leerCapituloNew(t, srv.URL+"/manga/6ielisg7jn/unparsable/").FetchChapters()
	if len(errs) != 1 {
		t.Fatalf("FetchChapters returned %d errors, want 1", len(errs))
	}
	leerCapituloAssertTyped(t, errs[0], errLeerCapituloMarkupChanged, "Extra", "/leer/6ielisg7jn/unparsable/extra/")
}

// "Cargar más" inside the chapter container means the list is paginated: the
// adapter must refuse a partial list instead of returning the first screen.
func TestLeercapituloFetchChaptersLoadMore(t *testing.T) {
	srv := leerCapituloServer(t, map[string][]byte{
		"/manga/6ielisg7jn/paginated/": leerCapituloFixture(t, "series-paginated.html"),
	})

	chapters, errs := leerCapituloNew(t, srv.URL+"/manga/6ielisg7jn/paginated/").FetchChapters()
	if len(chapters) != 0 {
		t.Fatalf("FetchChapters returned %d chapters on a paginated list, want 0", len(chapters))
	}
	if len(errs) != 1 {
		t.Fatalf("FetchChapters returned %d errors, want 1", len(errs))
	}
	leerCapituloAssertTyped(t, errs[0], errLeerCapituloMarkupChanged, "paginates", "Cargar")
}

// The trimmed real capture (950 rows on disk, "1276 disponibles") is exactly
// the silent-truncation case the declared-count guard exists for.
func TestLeercapituloFetchChaptersTruncatedList(t *testing.T) {
	srv := leerCapituloServer(t, map[string][]byte{
		"/manga/xizvzider5/one-piece/": leerCapituloFixture(t, "series-one-piece-real.html"),
	})

	_, errs := leerCapituloNew(t, srv.URL+"/manga/xizvzider5/one-piece/").FetchChapters()
	if len(errs) != 1 {
		t.Fatalf("FetchChapters returned %d errors, want 1", len(errs))
	}
	leerCapituloAssertTyped(t, errs[0], errLeerCapituloMarkupChanged, "advertises 1276", "truncated")
}

// A 1200-row list must be returned whole: no cap, no MaxChapters-style break,
// and the declared-count guard must not trip when the count matches.
func TestLeercapituloFetchChaptersNoCap(t *testing.T) {
	const rows = 1200

	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><body><article class="lc-panel"><h1>Capitulo largo</h1></article>`)
	b.WriteString(`<section><div class="lc-section-title"><h2>Capitulos</h2><span class="lc-more lc-muted">`)
	fmt.Fprintf(&b, "%d disponibles", rows)
	b.WriteString(`</span></div><div id="chapterList">`)
	for i := rows; i >= 1; i-- {
		fmt.Fprintf(&b,
			`<a class="lc-chapter-row" href="/leer/abcdefgh12/largo/%d/"><span class="n">Capitulo %d</span><span class="d">2026-01-01</span></a>`,
			i, i,
		)
	}
	b.WriteString(`</div></section></body></html>`)

	srv := leerCapituloServer(t, map[string][]byte{"/manga/abcdefgh12/largo/": []byte(b.String())})

	chapters, errs := leerCapituloNew(t, srv.URL+"/manga/abcdefgh12/largo/").FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters returned errors: %v", errs)
	}
	if len(chapters) != rows {
		t.Fatalf("FetchChapters returned %d chapters, want %d", len(chapters), rows)
	}
	if got := chapters[0].GetNumber(); got != rows {
		t.Errorf("chapters[0].Number = %v, want %v", got, rows)
	}
	if got := chapters[rows-1].GetNumber(); got != 1 {
		t.Errorf("chapters[%d].Number = %v, want 1", rows-1, got)
	}
	last, ok := chapters[rows-1].(*LeerCapituloChapter)
	if !ok {
		t.Fatalf("last chapter type = %T, want *LeerCapituloChapter", chapters[rows-1])
	}
	if want := srv.URL + "/leer/abcdefgh12/largo/1/"; last.URL != want {
		t.Errorf("last chapter URL = %q, want %q", last.URL, want)
	}
}

// A reader URL as the user input must be normalized to the series page: the
// reader page has neither the title nor the chapter list.
func TestLeercapituloFetchChaptersReaderURLNormalized(t *testing.T) {
	srv := leerCapituloServer(t, map[string][]byte{
		"/manga/6ielisg7jn/0-zero/": leerCapituloFixture(t, "series-0-zero-real.html"),
	})

	m := leerCapituloNew(t, srv.URL+"/leer/6ielisg7jn/0-zero/1/")

	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle returned error: %v", err)
	}
	if title != "0 -zero-" {
		t.Errorf("FetchTitle = %q, want %q", title, "0 -zero-")
	}

	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters returned errors: %v", errs)
	}
	if len(chapters) != 4 {
		t.Fatalf("FetchChapters returned %d chapters, want 4", len(chapters))
	}
}

func TestLeercapituloFetchChapterPages(t *testing.T) {
	const pagePath = "/leer/0cj9hhn6di/kingdom/1/"
	srv := leerCapituloServer(t, map[string][]byte{
		pagePath: leerCapituloFixture(t, "reader.html"),
	})

	chapter, err := leerCapituloNew(t, srv.URL+pagePath).FetchChapter(&LeerCapituloChapter{
		Chapter: Chapter{Title: "Capitulo 1", Number: 1},
		URL:     srv.URL + pagePath,
	})
	if err != nil {
		t.Fatalf("FetchChapter returned error: %v", err)
	}

	if got := chapter.PagesCount; got != 4 {
		t.Fatalf("PagesCount = %d, want 4", got)
	}
	if len(chapter.Pages) != 4 {
		t.Fatalf("len(Pages) = %d, want 4", len(chapter.Pages))
	}
	if chapter.Language != "es" {
		t.Errorf("Language = %q, want %q", chapter.Language, "es")
	}
	if chapter.GetNumber() != 1 {
		t.Errorf("Number = %v, want 1", chapter.GetNumber())
	}

	wantURLs := []string{
		"https://es1s11-95168.t34798ndc.com/pages/kingdom-1-1.jpg",
		"https://es2s12-2127.t34798ndc.com/pages/kingdom-1-2.png",
		srv.URL + "/pages/kingdom-1-3.webp",
		"https://es1s11-95168.t34798ndc.com/pages/kingdom-1-4.jpeg",
	}
	for i, want := range wantURLs {
		if got := chapter.Pages[i].URL; got != want {
			t.Errorf("pages[%d].URL = %q, want %q", i, got, want)
		}
		// Page numbering is 1-based, in DOM order.
		if got := chapter.Pages[i].Number; got != int64(i+1) {
			t.Errorf("pages[%d].Number = %d, want %d", i, got, i+1)
		}
	}
}

func TestLeercapituloFetchChapterDupesAndPlaceholders(t *testing.T) {
	const pagePath = "/leer/6ielisg7jn/0-zero/3/"
	srv := leerCapituloServer(t, map[string][]byte{
		pagePath: leerCapituloFixture(t, "reader-dup.html"),
	})

	chapter, err := leerCapituloNew(t, srv.URL+pagePath).FetchChapter(&LeerCapituloChapter{
		Chapter: Chapter{Title: "Capitulo 3", Number: 3},
		URL:     srv.URL + pagePath,
	})
	if err != nil {
		t.Fatalf("FetchChapter returned error: %v", err)
	}

	if len(chapter.Pages) != 1 {
		t.Fatalf("len(Pages) = %d, want 1 (duplicate href, data: placeholder and empty src dropped)", len(chapter.Pages))
	}
	if want := "https://es1s11-95168.t34798ndc.com/pages/dup-1.jpg"; chapter.Pages[0].URL != want {
		t.Errorf("pages[0].URL = %q, want %q", chapter.Pages[0].URL, want)
	}
	if chapter.Pages[0].Number != 1 {
		t.Errorf("pages[0].Number = %d, want 1", chapter.Pages[0].Number)
	}
}

func TestLeercapituloFetchChapterRealReader(t *testing.T) {
	const pagePath = "/leer/6ielisg7jn/0-zero/1/"
	srv := leerCapituloServer(t, map[string][]byte{
		pagePath: leerCapituloFixture(t, "reader-0-zero-real.html"),
	})

	chapter, err := leerCapituloNew(t, srv.URL+pagePath).FetchChapter(&LeerCapituloChapter{
		Chapter: Chapter{Title: "Capitulo 1", Number: 1},
		URL:     srv.URL + pagePath,
	})
	if err != nil {
		t.Fatalf("FetchChapter returned error: %v", err)
	}

	if len(chapter.Pages) != 11 {
		t.Fatalf("len(Pages) = %d, want 11", len(chapter.Pages))
	}
	for i, page := range chapter.Pages {
		if page.Number != int64(i+1) {
			t.Errorf("pages[%d].Number = %d, want %d", i, page.Number, i+1)
		}
		if !strings.HasPrefix(page.URL, "https://") {
			t.Errorf("pages[%d].URL = %q, want an absolute https URL", i, page.URL)
		}
	}
	if want := "https://es1s11-95168.t34798ndc.com/XOLlfxn4ty/woa5w/R1/VS/dY/NV/kh/Nc/lW/NW/hd/Rk/Uk/zz/Rk/S1/cU/cR/Sk-kVdk1zV1zUUlk.8Jhs.webp"; chapter.Pages[0].URL != want {
		t.Errorf("pages[0].URL = %q, want %q", chapter.Pages[0].URL, want)
	}
}

func TestLeercapituloFetchChapterEmptyReader(t *testing.T) {
	const pagePath = "/leer/6ielisg7jn/0-zero/9/"
	srv := leerCapituloServer(t, map[string][]byte{
		pagePath: leerCapituloFixture(t, "reader-empty.html"),
	})

	_, err := leerCapituloNew(t, srv.URL+pagePath).FetchChapter(&LeerCapituloChapter{
		Chapter: Chapter{Title: "Capitulo 9", Number: 9},
		URL:     srv.URL + pagePath,
	})
	leerCapituloAssertTyped(t, err, errLeerCapituloMarkupChanged,
		"main#lcPages img", "matched 0 img", srv.URL+pagePath)
}

// A missing chapter is 301-redirected to the series page: the response has a
// chapter list but no reader container, and must be reported as "chapter not
// available", never as a markup change.
func TestLeercapituloFetchChapterMissingRedirectsToSeries(t *testing.T) {
	const pagePath = "/leer/6ielisg7jn/0-zero/999/"
	srv := leerCapituloServer(t, map[string][]byte{
		pagePath: leerCapituloFixture(t, "series-0-zero-real.html"),
	})

	_, err := leerCapituloNew(t, srv.URL+pagePath).FetchChapter(&LeerCapituloChapter{
		Chapter: Chapter{Title: "Capitulo 999", Number: 999},
		URL:     srv.URL + pagePath,
	})
	leerCapituloAssertTyped(t, err, errLeerCapituloChapterUnavailable, "chapter not available", srv.URL+pagePath)

	if errors.Is(err, errLeerCapituloMarkupChanged) {
		t.Errorf("missing chapter must not be reported as a markup change: %v", err)
	}
}

// Old reader markup (no #lcPages at all) is a markup change, not a missing
// chapter: the site did not redirect, the page simply is not a reader page.
func TestLeercapituloFetchChapterOldMarkup(t *testing.T) {
	const pagePath = "/leer/6ielisg7jn/old-generation/1/"
	srv := leerCapituloServer(t, map[string][]byte{
		pagePath: leerCapituloFixture(t, "reader-old.html"),
	})

	_, err := leerCapituloNew(t, srv.URL+pagePath).FetchChapter(&LeerCapituloChapter{
		Chapter: Chapter{Title: "Capitulo 1", Number: 1},
		URL:     srv.URL + pagePath,
	})
	leerCapituloAssertTyped(t, err, errLeerCapituloMarkupChanged, "main#lcPages")

	if errors.Is(err, errLeerCapituloChapterUnavailable) {
		t.Errorf("old reader markup must not be reported as a missing chapter: %v", err)
	}
}

func TestLeercapituloFetchChapterReferer(t *testing.T) {
	const pagePath = "/leer/0cj9hhn6di/kingdom/1/"
	referers := make(chan string, 1)
	body := leerCapituloFixture(t, "reader.html")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		referers <- r.Header.Get("Referer")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	_, err := leerCapituloNew(t, srv.URL+"/manga/abcdefgh12/foreign/").FetchChapter(&LeerCapituloChapter{
		Chapter: Chapter{Title: "Capitulo 1", Number: 1},
		URL:     srv.URL + pagePath,
	})
	if err != nil {
		t.Fatalf("FetchChapter returned error: %v", err)
	}

	// BaseUrl() is scheme://host (no path), and the http package appends the
	// root "/" to a path-less Referer because browsers always send one.
	if got, want := <-referers, srv.URL+"/"; got != want {
		t.Errorf("Referer = %q, want %q", got, want)
	}
}

func TestLeercapituloFetchChapterWrongType(t *testing.T) {
	type foreignChapter struct{ Chapter }

	_, err := leerCapituloNew(t, "https://leercapitulo.co/manga/abcdefgh12/foreign/").FetchChapter(&foreignChapter{})
	if err == nil {
		t.Fatal("FetchChapter accepted a foreign chapter type")
	}
	if !strings.Contains(err.Error(), "unexpected chapter type") {
		t.Errorf("error = %q, want it to mention %q", err, "unexpected chapter type")
	}
}

// A page image whose URL cannot be parsed must fail the chapter instead of
// silently shrinking it: a chapter with 1 real image + 1 broken URL is a
// markup problem, not a 1-page chapter (review F1).
func TestLeercapituloFetchChapterRejectsUnparsableImageURL(t *testing.T) {
	const pagePath = "/leer/0cj9hhn6di/kingdom/1/"
	const body = `<!DOCTYPE html><html><body><main id="lcPages" data-mode="single">` +
		`<img data-src="/pages/kingdom-1-1.jpg" alt="Capitulo 1 pagina 1">` +
		`<img data-src="%zz" alt="Capitulo 1 pagina 2">` +
		`</main></body></html>`

	srv := leerCapituloServer(t, map[string][]byte{pagePath: []byte(body)})

	_, err := leerCapituloNew(t, srv.URL+pagePath).FetchChapter(&LeerCapituloChapter{
		Chapter: Chapter{Title: "Capitulo 1", Number: 1},
		URL:     srv.URL + pagePath,
	})
	if err == nil {
		t.Fatal("FetchChapter returned no error for an unparsable image URL")
	}
	if !errors.Is(err, errLeerCapituloMarkupChanged) {
		t.Fatalf("error = %v, want it to wrap errLeerCapituloMarkupChanged", err)
	}
}
