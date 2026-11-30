// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/elboletaire/manga-downloader/http"
)

// kencomicsSeriesHTML mimics the React Flight payload the series page embeds:
// chapter 9 is locked, chapter 10 is not public, and 7/8 are downloadable. The
// order in the payload is deliberately not the reading order.
const kencomicsSeriesHTML = `<!doctype html><html><body><h1>Liberal Arts X Natural Sciences</h1>` +
	`$R[177]={id:1,slug:"chapter-8",number:8,title:"",chapterStatus:"PUBLIC",featuredImage:"",createdAt:"x",updatedAt:"x",isPermanentlyLocked:!1,price:0,isLockedByCoins:!1,isShortLinkLocked:!1,isLocked:!1,likesCount:3},` +
	`$R[176]={id:2,slug:"chapter-9",number:9,title:"",chapterStatus:"PUBLIC",featuredImage:"",createdAt:"x",updatedAt:"x",isPermanentlyLocked:!1,price:0,isLockedByCoins:!1,isShortLinkLocked:!1,isLocked:!0,likesCount:0},` +
	`$R[175]={id:3,slug:"chapter-10",number:10,title:"",chapterStatus:"PREMIUM",featuredImage:"",createdAt:"x",updatedAt:"x",isPermanentlyLocked:!1,price:0,isLockedByCoins:!1,isShortLinkLocked:!1,isLocked:!1,likesCount:0},` +
	`$R[174]={id:4,slug:"chapter-7",number:7,title:"",chapterStatus:"PUBLIC",featuredImage:"",createdAt:"x",updatedAt:"x",isPermanentlyLocked:!1,price:0,isLockedByCoins:!1,isShortLinkLocked:!1,isLocked:!1,likesCount:1}` +
	`</body></html>`

// kencomicsChapterHTML has the pages out of order, a duplicate, an image from
// another series and a site logo; only the two series pages must survive.
const kencomicsChapterHTML = `<div id="pages">` +
	`<img src="https://storage.kencomics.com/public//upload/series/liberal-arts-x-natural-sciences/gbyfZ9jebP/02.webp">` +
	`<img src="https://storage.kencomics.com/public/upload/series/liberal-arts-x-natural-sciences/gbyfZ9jebP/01.webp">` +
	`<img src="https://storage.kencomics.com/public/upload/series/liberal-arts-x-natural-sciences/gbyfZ9jebP/02.webp">` +
	`<img src="https://storage.kencomics.com/public/upload/series/other-series/xxx/09.webp">` +
	`<img src="https://kencomics.com/logo.png">` +
	`</div>`

func stubKencomicsFetch(t *testing.T, series, chapter string) {
	t.Helper()
	prev := kencomicsFetchHTML
	t.Cleanup(func() { kencomicsFetchHTML = prev })
	kencomicsFetchHTML = func(params http.RequestParams, waitSelector string, timeout time.Duration) (string, error) {
		if strings.Contains(params.URL, "/chapter-") {
			return chapter, nil
		}
		return series, nil
	}
}

func TestKencomicsTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://kencomics.com/series/x", true},
		{"https://www.kencomics.com/series/x", true},
		{"https://kenscans.com/series/x", true},
		{"https://kencomics.com.evil.test/series/x", false},
		{"https://keyoapp.example/series/x", false},
	}
	for _, c := range cases {
		k := &Kencomics{Grabber: &Grabber{URL: c.url}}
		got, err := k.Test()
		if err != nil {
			t.Fatalf("Test(%q) error: %v", c.url, err)
		}
		if got != c.want {
			t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
		}
	}
}

func TestKencomicsCanonicalBase(t *testing.T) {
	k := &Kencomics{Grabber: &Grabber{URL: "https://kenscans.com/series/liberal-arts-x-natural-sciences?foo=1"}}
	if got, want := k.canonicalBase(), "https://kencomics.com/series/liberal-arts-x-natural-sciences"; got != want {
		t.Errorf("canonicalBase() = %q, want %q", got, want)
	}
	if got, want := k.seriesSlug(), "liberal-arts-x-natural-sciences"; got != want {
		t.Errorf("seriesSlug() = %q, want %q", got, want)
	}
}

func TestKencomicsFetchChaptersSkipsLockedAndOrders(t *testing.T) {
	stubKencomicsFetch(t, kencomicsSeriesHTML, kencomicsChapterHTML)
	k := &Kencomics{Grabber: &Grabber{URL: "https://kencomics.com/series/liberal-arts-x-natural-sciences"}}

	chapters, errs := k.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("FetchChapters() returned %d chapters, want 2 (7 and 8)", len(chapters))
	}
	for i, want := range []float64{7, 8} {
		ch, ok := chapters[i].(*KencomicsChapter)
		if !ok {
			t.Fatalf("chapter %d has type %T", i, chapters[i])
		}
		if ch.Number != want {
			t.Errorf("chapter %d number = %v, want %v", i, ch.Number, want)
		}
		if !strings.HasSuffix(ch.URL, "/series/liberal-arts-x-natural-sciences/chapter-"+strconv.FormatFloat(want, 'f', -1, 64)) {
			t.Errorf("chapter %d URL = %q", i, ch.URL)
		}
	}
}

func TestKencomicsFetchChapterFiltersAndOrdersPages(t *testing.T) {
	stubKencomicsFetch(t, kencomicsSeriesHTML, kencomicsChapterHTML)
	k := &Kencomics{Grabber: &Grabber{URL: "https://kencomics.com/series/liberal-arts-x-natural-sciences"}}

	chapter, err := k.FetchChapter(&KencomicsChapter{
		Chapter: Chapter{Number: 7},
		URL:     "https://kencomics.com/series/liberal-arts-x-natural-sciences/chapter-7",
	})
	if err != nil {
		t.Fatalf("FetchChapter() error: %v", err)
	}
	if chapter.PagesCount != 2 || len(chapter.Pages) != 2 {
		t.Fatalf("got %d pages (%d count), want 2", len(chapter.Pages), chapter.PagesCount)
	}
	want := []string{
		"https://storage.kencomics.com/public/upload/series/liberal-arts-x-natural-sciences/gbyfZ9jebP/01.webp",
		"https://storage.kencomics.com/public/upload/series/liberal-arts-x-natural-sciences/gbyfZ9jebP/02.webp",
	}
	for i, p := range chapter.Pages {
		if p.URL != want[i] {
			t.Errorf("page %d URL = %q, want %q", i, p.URL, want[i])
		}
		if p.Number != int64(i+1) {
			t.Errorf("page %d number = %d", i, p.Number)
		}
	}
}

// TestKencomicsLive is the real-site check. It is skipped unless
// KENCOMICS_LIVE=1 because it needs network access, a real Chrome for the
// Cloudflare fallback and a few minutes; it must not turn the unit suite into
// a site-availability test.
func TestKencomicsLive(t *testing.T) {
	if os.Getenv("KENCOMICS_LIVE") != "1" {
		t.Skip("set KENCOMICS_LIVE=1 to run the live kencomics check")
	}
	siteURL := os.Getenv("KENCOMICS_URL")
	if siteURL == "" {
		siteURL = "https://kencomics.com/series/liberal-arts-x-natural-sciences"
	}
	g := &Grabber{URL: siteURL}
	site, errs := g.IdentifySite()
	if site == nil {
		t.Fatalf("IdentifySite() failed: %v", errs)
	}
	if _, ok := site.(*Kencomics); !ok {
		t.Fatalf("IdentifySite() picked %T, want *Kencomics", site)
	}
	chapters, errs := site.FetchChapters()
	if len(errs) > 0 {
		k := site.(*Kencomics)
		head := k.html
		if len(head) > 400 {
			head = head[:400]
		}
		t.Fatalf("FetchChapters() errors: %v (html %d bytes: %q)", errs, len(k.html), head)
	}
	// 61 chapters in the payload, but 61..67 are coin-locked and must be
	// skipped: the free set is 7..60.
	if len(chapters) != 54 {
		t.Fatalf("FetchChapters() returned %d chapters, want 54 public ones", len(chapters))
	}
	chapter, err := site.FetchChapter(chapters[0])
	if err != nil {
		t.Fatalf("FetchChapter(%v) error: %v", chapters[0].GetNumber(), err)
	}
	if chapter.PagesCount != 14 {
		t.Fatalf("chapter pages = %d, want 14", chapter.PagesCount)
	}
	for i, p := range chapter.Pages {
		if p.URL == "" {
			t.Fatalf("page %d has an empty URL", i)
		}
	}
	t.Logf("live ok: title=%q chapters=%d first-chapter pages=%d", chapter.Title, len(chapters), chapter.PagesCount)
}

// TestKencomicsReplayCapturedHTML replays the real series and chapter pages
// captured by BAC during the PoC. It is opt-in (the fixtures live outside the
// repo) and it is the only check that exercises the parser against the real
// React Flight payload rather than a synthetic one.
func TestKencomicsReplayCapturedHTML(t *testing.T) {
	seriesPath := os.Getenv("KENCOMICS_SERIES_HTML")
	chapterPath := os.Getenv("KENCOMICS_CHAPTER_HTML")
	if seriesPath == "" || chapterPath == "" {
		t.Skip("set KENCOMICS_SERIES_HTML and KENCOMICS_CHAPTER_HTML to replay captured pages")
	}
	series, err := os.ReadFile(seriesPath)
	if err != nil {
		t.Fatalf("read series fixture: %v", err)
	}
	chapter, err := os.ReadFile(chapterPath)
	if err != nil {
		t.Fatalf("read chapter fixture: %v", err)
	}
	stubKencomicsFetch(t, string(series), string(chapter))

	g := &Grabber{URL: "https://kencomics.com/series/liberal-arts-x-natural-sciences"}
	site, errs := g.IdentifySite()
	if site == nil {
		t.Fatalf("IdentifySite() failed: %v", errs)
	}
	k, ok := site.(*Kencomics)
	if !ok {
		t.Fatalf("IdentifySite() picked %T, want *Kencomics", site)
	}
	chapters, errs := k.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors: %v", errs)
	}
	// The payload lists 61 chapters (7..67) but 61..67 are coin-locked, so a
	// correct parser returns the 54 public ones.
	if len(chapters) != 54 {
		t.Fatalf("FetchChapters() returned %d chapters, want 54 public ones", len(chapters))
	}
	if first, last := chapters[0].GetNumber(), chapters[len(chapters)-1].GetNumber(); first != 7 || last != 60 {
		t.Fatalf("chapter range = %v..%v, want 7..60", first, last)
	}
	ch, err := k.FetchChapter(chapters[0])
	if err != nil {
		t.Fatalf("FetchChapter(7): %v", err)
	}
	if ch.PagesCount != 14 {
		t.Fatalf("pages = %d, want 14", ch.PagesCount)
	}
	for i, p := range ch.Pages {
		if !strings.Contains(p.URL, "/upload/series/liberal-arts-x-natural-sciences/") {
			t.Fatalf("page %d URL %q is not from this series", i+1, p.URL)
		}
	}
}
