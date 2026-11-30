// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestMangaparkSeriesDataRe(t *testing.T) {
	cases := []struct {
		name      string
		html      string
		wantTitle string
		wantSlug  string
		wantOk    bool
	}{
		{
			name: "typical series page blob",
			html: `
        window.seriesData = {
        title: "Rowdy Reunion",
        slug: "rowdy-reunion",
        slug_hash: "rowdy-reunion.NTFztg",
        status: "Ongoing",
        kind: "manga",
        chapters: [{"comic_id":18307,"chapter_id":43,"chapter_name":"Chapter 41"}]
        };`,
			wantTitle: "Rowdy Reunion",
			wantSlug:  "rowdy-reunion",
			wantOk:    true,
		},
		{
			name:   "no seriesData in page",
			html:   `<html><body>not found</body></html>`,
			wantOk: false,
		},
	}

	for _, c := range cases {
		matches := mangaparkSeriesDataRe.FindStringSubmatch(c.html)
		ok := len(matches) == 3
		if ok != c.wantOk {
			t.Errorf("%s: match = %v, want %v", c.name, ok, c.wantOk)
			continue
		}
		if !ok {
			continue
		}
		if matches[1] != c.wantTitle {
			t.Errorf("%s: title = %q, want %q", c.name, matches[1], c.wantTitle)
		}
		if matches[2] != c.wantSlug {
			t.Errorf("%s: slug = %q, want %q", c.name, matches[2], c.wantSlug)
		}
	}
}

// TestMangaparkTestHosts pins down the identification: mangapark.page started
// redirecting to mangapark1.com in Nov 2026 and mangapark.to now answers 523,
// so the live host has to be recognised.
func TestMangaparkTestHosts(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://mangapark1.com/manga/blue-lock", true},
		{"https://mangapark.page/series/blue-lock", true},
		{"https://mangapark.to/series/blue-lock", true},
		{"https://coolmanga.example/manga/blue-lock", false},
	}

	for _, c := range cases {
		m := NewMangapark(&Grabber{URL: c.url, Settings: &Settings{}})
		got, err := m.Test()
		if err != nil {
			t.Fatalf("%s: %v", c.url, err)
		}
		if got != c.want {
			t.Errorf("%s: Test() = %v, want %v", c.url, got, c.want)
		}
	}
}

// mangaparkFixture reads a sanitised real-page fixture from
// grabber/testdata/mangapark.
func mangaparkFixture(t *testing.T, file string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "mangapark", file))
	if err != nil {
		t.Fatalf("read fixture %s: %v", file, err)
	}
	return string(body)
}

// TestMangaparkParseSeriesDataNewLayout uses the series page as mangapark1.com
// served it on 2026-11-30: no window.seriesData anymore, the title lives in
// <h1 itemprop="name"> and the slug in window.comicSlug, and chapters are read
// from /read/{slug}/{chapter-slug} instead of /series/{slug}/...
func TestMangaparkParseSeriesDataNewLayout(t *testing.T) {
	m := NewMangapark(&Grabber{
		URL:      "https://mangapark1.com/manga/blue-lock",
		Settings: &Settings{},
	})

	if err := m.parseSeriesData(mangaparkFixture(t, "series.html")); err != nil {
		t.Fatalf("parseSeriesData: %v", err)
	}
	if m.title != "Blue Lock" {
		t.Errorf("title = %q, want %q", m.title, "Blue Lock")
	}
	if m.slug != "blue-lock" {
		t.Errorf("slug = %q, want %q", m.slug, "blue-lock")
	}
	if m.seriesPath != "read" {
		t.Errorf("seriesPath = %q, want %q", m.seriesPath, "read")
	}
}

// TestMangaparkParseSeriesDataSlugFromURL covers the fallback for pages where
// the comicSlug global is missing: the slug is taken from /manga/{slug}.
func TestMangaparkParseSeriesDataSlugFromURL(t *testing.T) {
	m := NewMangapark(&Grabber{
		URL:      "https://mangapark1.com/manga/one-piece",
		Settings: &Settings{},
	})

	body := `<html><body><h1 itemprop="name">One Piece</h1></body></html>`
	if err := m.parseSeriesData(body); err != nil {
		t.Fatalf("parseSeriesData: %v", err)
	}
	if m.slug != "one-piece" {
		t.Errorf("slug = %q, want %q", m.slug, "one-piece")
	}
	if m.seriesPath != "read" {
		t.Errorf("seriesPath = %q, want %q", m.seriesPath, "read")
	}
}

// TestMangaparkParseSeriesDataLegacy keeps the pre-Nov-2026 layout working:
// a window.seriesData blob pins the chapter path back to /series/...
func TestMangaparkParseSeriesDataLegacy(t *testing.T) {
	m := NewMangapark(&Grabber{
		URL:      "https://mangapark.page/series/rowdy-reunion",
		Settings: &Settings{},
	})

	// the legacy blob used unquoted keys (see TestMangaparkSeriesDataRe)
	body := `<html><body><script>
	window.seriesData = {
	title: "Rowdy Reunion",
	slug: "rowdy-reunion",
	slug_hash: "rowdy-reunion.NTFztg"
	};
	</script></body></html>`
	if err := m.parseSeriesData(body); err != nil {
		t.Fatalf("parseSeriesData: %v", err)
	}
	if m.slug != "rowdy-reunion" {
		t.Errorf("slug = %q, want %q", m.slug, "rowdy-reunion")
	}
	if m.seriesPath != "series" {
		t.Errorf("seriesPath = %q, want %q", m.seriesPath, "series")
	}
}

// TestMangaparkChapterPagesFixture parses the reader page as mangapark1.com
// served it on 2026-11-30: pages are numbered from 0, some are eagerly loaded
// (real URL in src, no data-src), the rest keep a data: SVG placeholder in src
// with the real URL in data-src, and the Discord banner carries the non-numeric
// data-number="notice" and must not become a page.
func TestMangaparkChapterPagesFixture(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(mangaparkFixture(t, "chapter.html")))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}

	pages := mangaparkChapterPages(doc)
	want := []string{
		"https://cdnx.snapvip2.xyz/blue-lock/1/0.webp",
		"https://cdnx.snapvip2.xyz/blue-lock/1/1.webp",
		"https://cdnx.snapvip2.xyz/blue-lock/1/2.webp",
		"https://cdnx.snapvip2.xyz/blue-lock/1/3.webp",
	}
	if len(pages) != len(want) {
		t.Fatalf("got %d pages, want %d: %+v", len(pages), len(want), pages)
	}
	for i, w := range want {
		if pages[i].URL != w {
			t.Errorf("page %d URL = %q, want %q", i+1, pages[i].URL, w)
		}
		if pages[i].Number != int64(i+1) {
			t.Errorf("page %d Number = %d, want %d", i+1, pages[i].Number, i+1)
		}
	}
}

// TestMangaparkParseChaptersFixture parses the /get-chapter-list body as the
// site returned it on 2026-11-30 (trimmed to three entries).
func TestMangaparkParseChaptersFixture(t *testing.T) {
	chapters, err := mangaparkParseChapters(mangaparkFixture(t, "chapters.json"))
	if err != nil {
		t.Fatalf("mangaparkParseChapters: %v", err)
	}
	if len(chapters) != 3 {
		t.Fatalf("got %d chapters, want 3", len(chapters))
	}
	want := []struct {
		number float64
		slug   string
	}{{370, "chapter-370"}, {369, "chapter-369"}, {368, "chapter-368"}}
	for i, w := range want {
		c := chapters[i].(*MangaparkChapter)
		if c.GetNumber() != w.number {
			t.Errorf("chapter %d number = %v, want %v", i, c.GetNumber(), w.number)
		}
		if c.GetTitle() != fmt.Sprintf("Chapter %d", int(w.number)) {
			t.Errorf("chapter %d title = %q", i, c.GetTitle())
		}
		if c.Slug != w.slug {
			t.Errorf("chapter %d slug = %q, want %q", i, c.Slug, w.slug)
		}
	}
}

// TestMangaparkParseChaptersError covers the feed's own failure shape, which is
// what a wrong/unknown slug returns.
func TestMangaparkParseChaptersError(t *testing.T) {
	_, err := mangaparkParseChapters(`{"success":false,"error":"Comic not found"}`)
	if err == nil || !strings.Contains(err.Error(), "Comic not found") {
		t.Fatalf("err = %v, want one mentioning Comic not found", err)
	}
}
