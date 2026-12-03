// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// readReadFairyFixture loads a saved page from
// docs/mvp2/agents/readfairy/fixtures. The fixtures are the raw server
// responses (no browser, no JS): series-fairy-tail.html is
// https://ww9.readfairytail.com/manga/fairy-tail/ (488,216 B, 551 chapter
// links) and chapter-545.html is
// https://ww9.readfairytail.com/chapter/fairy-tail-chapter-545/ (293,696 B,
// 47 real pages hidden behind 93 img.js-page nodes).
func readReadFairyFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "docs", "mvp2", "agents", "readfairy", "fixtures", name))
	if err != nil {
		t.Fatalf("read fixture %s: %s", name, err)
	}
	return data
}

func TestReadFairyTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://readfairytail.com/manga/fairy-tail/", true},
		{"https://ww9.readfairytail.com/manga/fairy-tail", true},
		{"https://www.readfairytail.com/manga/fairy-tail/", true},
		{"https://ww9.readfairytail.com/chapter/fairy-tail-chapter-545/", true},
		{"https://ww6.readkingdom.com/manga/kingdom/", true},
		{"https://ww8.read7deadlysins.com/manga/nanatsu-no-taizai/", true},
		{"https://ww6.readjujutsukaisen.com/chapter/jujutsu-kaisen-chapter-1/", true},
		// listing/homepage carry no chapter list
		{"https://readfairytail.com/", false},
		{"https://ww9.readfairytail.com/manga/", false},
		{"https://ww9.readfairytail.com/manga/fairy-tail/chapters/", false},
		// lookalike hosts must not match
		{"https://readfairytail.com.evil.io/manga/fairy-tail/", false},
		{"https://example.com/manga/fairy-tail/", false},
		{"https://ww9.readfairytail.com/chapter/", false},
	}
	for _, c := range cases {
		got, err := NewReadFairy(&Grabber{URL: c.url}).Test()
		if err != nil {
			t.Errorf("Test(%q): %s", c.url, err)
			continue
		}
		if got != c.want {
			t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
		}
	}
}

// TestReadFairySeriesURLFor checks reader URLs are resolved back to their
// series without fetching anything. The decimal chapter "082-5" is the case
// that breaks naive chapter-number regexps.
func TestReadFairySeriesURLFor(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		{"https://ww9.readfairytail.com/manga/fairy-tail/", "https://ww9.readfairytail.com/manga/fairy-tail/"},
		{"https://ww9.readfairytail.com/chapter/fairy-tail-chapter-545/", "https://ww9.readfairytail.com/manga/fairy-tail/"},
		{"https://ww9.readfairytail.com/chapter/fairy-tail-chapter-082-5/", "https://ww9.readfairytail.com/manga/fairy-tail/"},
		{"https://ww6.readkingdom.com/chapter/kingdom-chapter-800/", "https://ww6.readkingdom.com/manga/kingdom/"},
	}
	for _, c := range cases {
		got, err := NewReadFairy(&Grabber{URL: c.url}).seriesURLFor()
		if err != nil {
			t.Errorf("seriesURLFor(%q): %s", c.url, err)
			continue
		}
		if got != c.want {
			t.Errorf("seriesURLFor(%q) = %q, want %q", c.url, got, c.want)
		}
	}

	// A reader URL with no "-chapter-<n>" tail cannot be mapped (the chapter
	// page has no reliable link back to its series).
	if _, err := NewReadFairy(&Grabber{URL: "https://ww9.readfairytail.com/chapter/whatever/"}).seriesURLFor(); err == nil {
		t.Error("seriesURLFor accepted a reader URL with no chapter suffix")
	}
}

// TestReadFairySeriesPage replays the real Fairy Tail series page: the title
// comes from its only <h1>, the 551 chapter rows (each linked twice, once by
// the title anchor and once by the "Read" button) collapse to 551 chapters,
// and the odd decimal slugs still parse to their printed numbers.
func TestReadFairySeriesPage(t *testing.T) {
	seriesHTML := string(readReadFairyFixture(t, "series-fairy-tail.html"))
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/fairy-tail/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, seriesHTML)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/fairy-tail/", Settings: &Settings{}}
	rf := NewReadFairy(g)

	title, err := rf.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %s", err)
	}
	if title != "Fairy Tail" {
		t.Errorf("title = %q, want %q", title, "Fairy Tail")
	}

	chapters, errs := rf.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 551 {
		t.Fatalf("chapters = %d, want 551", len(chapters))
	}

	// The site lists newest first; SortOrder must preserve that order.
	first, ok := chapters[0].(*ReadFairyChapter)
	if !ok {
		t.Fatalf("chapter type = %T, want *ReadFairyChapter", chapters[0])
	}
	if chapters[0].GetNumber() != 545.5 || first.GetSortOrder() != 1 {
		t.Errorf("first chapter = %v (sort %v), want 545.5 (sort 1)",
			chapters[0].GetNumber(), first.GetSortOrder())
	}
	last, ok := chapters[len(chapters)-1].(*ReadFairyChapter)
	if !ok {
		t.Fatalf("last chapter type = %T, want *ReadFairyChapter", chapters[len(chapters)-1])
	}
	if last.GetNumber() != 1 || last.GetSortOrder() != 551 {
		t.Errorf("last chapter = %v (sort %v), want 1 (sort 551)",
			last.GetNumber(), last.GetSortOrder())
	}
	if got := chapters[len(chapters)-1].GetTitle(); got != "Fairy Tail Chapter 1" {
		t.Errorf("last chapter title = %q", got)
	}

	// Reader URL must be absolute even though the page also uses root-relative
	// links on other hosts.
	if want := "https://ww9.readfairytail.com/chapter/fairy-tail-chapter-545.5/"; first.URL != want {
		t.Errorf("first chapter URL = %q, want %q", first.URL, want)
	}

	// Decimal chapters are printed with a dot but linked with a hyphen.
	decimal := map[float64]string{
		82.5:    "Fairy Tail Chapter 82.5",
		437.005: "Fairy Tail Chapter 437.005",
	}
	found := map[float64]bool{}
	for _, c := range chapters {
		if want, ok := decimal[c.GetNumber()]; ok {
			found[c.GetNumber()] = true
			if c.GetTitle() != want {
				t.Errorf("chapter %v title = %q, want %q", c.GetNumber(), c.GetTitle(), want)
			}
		}
	}
	for number := range decimal {
		if !found[number] {
			t.Errorf("chapter %v missing from the list", number)
		}
	}
}

// TestReadFairyChapterPage replays the real reader page: 93 img.js-page nodes
// contain 47 unique pages, because lazy images repeat the real URL in data-src
// (src is a data: URI) and every page is duplicated inside <noscript>. The
// parser must prefer data-src, skip data: URIs, dedupe and keep document
// order.
func TestReadFairyChapterPage(t *testing.T) {
	chapterHTML := string(readReadFairyFixture(t, "chapter-545.html"))
	mux := http.NewServeMux()
	mux.HandleFunc("/chapter/fairy-tail-chapter-545/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, chapterHTML)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	rf := NewReadFairy(&Grabber{URL: srv.URL + "/manga/fairy-tail/", Settings: &Settings{}})
	chapter, err := rf.FetchChapter(&ReadFairyChapter{
		Chapter: Chapter{Title: "Fairy Tail Chapter 545", Number: 545},
		URL:     srv.URL + "/chapter/fairy-tail-chapter-545/",
	})
	if err != nil {
		t.Fatalf("FetchChapter: %s", err)
	}
	if len(chapter.Pages) != 47 {
		t.Fatalf("pages = %d, want 47", len(chapter.Pages))
	}
	if chapter.PagesCount != 47 {
		t.Errorf("PagesCount = %d, want 47", chapter.PagesCount)
	}
	if chapter.Language != "en" {
		t.Errorf("language = %q, want en", chapter.Language)
	}
	for i, page := range chapter.Pages {
		if page.Number != int64(i+1) {
			t.Fatalf("page %d number = %d", i, page.Number)
		}
		if strings.HasPrefix(page.URL, "data:") {
			t.Fatalf("page %d kept a data: URI: %q", i, page.URL)
		}
	}
	if want := "https://cdn.readfairytail.com/file/mangap/1166/10545000/1.jpg"; chapter.Pages[0].URL != want {
		t.Errorf("page 1 URL = %q, want %q", chapter.Pages[0].URL, want)
	}
	if want := "https://cdn.readfairytail.com/file/mangap/1166/10545000/47.jpg"; chapter.Pages[46].URL != want {
		t.Errorf("page 47 URL = %q, want %q", chapter.Pages[46].URL, want)
	}
	if chapter.Pages[1].URL != "https://cdn.readfairytail.com/file/mangap/1166/10545000/2.jpg" {
		t.Errorf("page 2 URL = %q (data-src not preferred?)", chapter.Pages[1].URL)
	}
}

// TestReadFairyChapterListScope checks the list is read from the chapter rows
// only: the page navigation also carries chapter-shaped links that are not
// part of the series (readkingdom.com links a "History Spoilers" entry to
// /chapter/kingdom-history-spoilers-chapter-0). The theme class is the
// boundary; without it that entry would be downloaded as chapter 0.
func TestReadFairyChapterListScope(t *testing.T) {
	page := `<!doctype html><html><body>
<nav><ul><li><a href="/chapter/kingdom-history-spoilers-chapter-0">History Spoilers</a></li></ul></nav>
<div class="bg-bg-secondary p-3 rounded mb-3 shadow">
  <a href="/chapter/kingdom-chapter-800/">Kingdom Chapter 800</a>
  <a href="/chapter/kingdom-chapter-800/">Read</a>
</div>
<div class="bg-bg-secondary p-3 rounded mb-3 shadow">
  <a href="/chapter/kingdom-chapter-799/">Kingdom Chapter 799</a>
  <a href="/chapter/kingdom-chapter-799/">Read</a>
</div>
</body></html>`
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/kingdom/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, page)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	rf := NewReadFairy(&Grabber{URL: srv.URL + "/manga/kingdom/", Settings: &Settings{}})
	chapters, errs := rf.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("chapters = %d, want 2 (nav entry must be excluded)", len(chapters))
	}
	if chapters[0].GetNumber() != 800 || chapters[1].GetNumber() != 799 {
		t.Errorf("numbers = %v, %v", chapters[0].GetNumber(), chapters[1].GetNumber())
	}
}
