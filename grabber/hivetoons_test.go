// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/elboletaire/manga-downloader/http"
)

// hivetoonsSeriesHTML mimics the vcomics React Flight payload the series page
// embeds: chapter 35 is coin-locked while 33 and 34 are downloadable, and the
// payload order is deliberately not the reading order.
const hivetoonsSeriesHTML = `<!doctype html><html><body><h1>A Painter Who Draws Dungeons</h1>` +
	`$R[66]={id:1,slug:"chapter-34",number:34,title:"",chapterStatus:"PUBLIC",featuredImage:null,createdAt:"x",updatedAt:"x",isPermanentlyLocked:!1,price:0,isLockedByCoins:!1,isShortLinkLocked:!1,isLocked:!1,likesCount:3},` +
	`$R[65]={id:2,slug:"chapter-35",number:35,title:"The black Cloak",chapterStatus:"PUBLIC",featuredImage:"",createdAt:"x",updatedAt:"x",isPermanentlyLocked:!1,price:100,isLockedByCoins:!0,isShortLinkLocked:!1,isLocked:!0,likesCount:0},` +
	`$R[64]={id:3,slug:"chapter-33",number:33,title:"",chapterStatus:"PUBLIC",featuredImage:null,createdAt:"x",updatedAt:"x",isPermanentlyLocked:!1,price:0,isLockedByCoins:!1,isShortLinkLocked:!1,isLocked:!1,likesCount:1}` +
	`</body></html>`

// hivetoonsChapterHTML has the pages out of order, a duplicate, the featured
// cover and an image from another series; only the two series pages survive.
const hivetoonsChapterHTML = `<div>` +
	`<img src="https://storage.hivetoon.com/public/upload/series/a-painter-who-draws-dungeons/62a9/page-0003_01_1795878986708-825201.webp">` +
	`<img src="https://storage.hivetoon.com/public/upload/series/a-painter-who-draws-dungeons/62a9/page-0001_01_1795878986708-97749.webp">` +
	`<img src="https://storage.hivetoon.com/public/upload/series/a-painter-who-draws-dungeons/62a9/page-0001_01_1795878986708-97749.webp">` +
	`<img src="https://storage.hivetoon.com/public/upload/series/featured/cmera/cover.jpg">` +
	`<img src="https://storage.hivetoon.com/public/upload/series/other-series/xxx/page-0009_01_1-2.webp">` +
	`</div>`

func stubHivetoonsFetch(t *testing.T, series, chapter string) {
	t.Helper()
	prev := hivetoonsFetchHTML
	t.Cleanup(func() { hivetoonsFetchHTML = prev })
	hivetoonsFetchHTML = func(params http.RequestParams, waitSelector string, timeout time.Duration) (string, error) {
		if strings.Contains(params.URL, "/chapter-") {
			return chapter, nil
		}
		return series, nil
	}
}

func TestHivetoonsTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://hivetoons.org/series/eleceed", true},
		{"https://hivetoons.org/series/eleceed/chapter-3", true},
		{"https://www.hivetoons.org/series/eleceed", true},
		{"https://hivetoons.org.evil.test/series/eleceed", false},
		{"https://example.com/series/eleceed", false},
	}

	for _, c := range cases {
		h := NewHivetoons(&Grabber{URL: c.url})
		got, err := h.Test()
		if err != nil {
			t.Errorf("Test(%q) error = %v", c.url, err)
			continue
		}
		if got != c.want {
			t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
		}
	}
}

func TestHivetoonsFetchChaptersSkipsLockedAndOrders(t *testing.T) {
	stubHivetoonsFetch(t, hivetoonsSeriesHTML, hivetoonsChapterHTML)
	h := &Hivetoons{Grabber: &Grabber{URL: "https://hivetoons.org/series/a-painter-who-draws-dungeons"}}

	chapters, errs := h.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("FetchChapters() returned %d chapters, want 2 (33 and 34)", len(chapters))
	}
	for i, want := range []float64{33, 34} {
		ch, ok := chapters[i].(*HivetoonsChapter)
		if !ok {
			t.Fatalf("chapter %d has type %T", i, chapters[i])
		}
		if ch.Number != want {
			t.Errorf("chapter %d number = %v, want %v", i, ch.Number, want)
		}
		wantURL := "https://hivetoons.org/series/a-painter-who-draws-dungeons/chapter-" + strconv.FormatFloat(want, 'f', -1, 64)
		if ch.URL != wantURL {
			t.Errorf("chapter %d URL = %q, want %q", i, ch.URL, wantURL)
		}
	}
}

func TestHivetoonsFetchChapterFiltersAndOrdersPages(t *testing.T) {
	stubHivetoonsFetch(t, hivetoonsSeriesHTML, hivetoonsChapterHTML)
	h := &Hivetoons{Grabber: &Grabber{URL: "https://hivetoons.org/series/a-painter-who-draws-dungeons"}}

	chapter, err := h.FetchChapter(&HivetoonsChapter{
		Chapter: Chapter{Number: 34},
		URL:     "https://hivetoons.org/series/a-painter-who-draws-dungeons/chapter-34",
	})
	if err != nil {
		t.Fatalf("FetchChapter() error: %v", err)
	}
	if chapter.PagesCount != 2 || len(chapter.Pages) != 2 {
		t.Fatalf("got %d pages (%d count), want 2", len(chapter.Pages), chapter.PagesCount)
	}
	want := []string{
		"https://storage.hivetoon.com/public/upload/series/a-painter-who-draws-dungeons/62a9/page-0001_01_1795878986708-97749.webp",
		"https://storage.hivetoon.com/public/upload/series/a-painter-who-draws-dungeons/62a9/page-0003_01_1795878986708-825201.webp",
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

// hivetoons used to be a PlainHTML selector entry, which silently truncated
// every series to the ~20 server-rendered anchors. IdentifySite must hand a
// hivetoons URL to the dedicated grabber, which means both that it's
// registered in the domain-matching block (before PlainHTML) and that the old
// selector entry is really gone — a re-added one would shadow it. All the
// grabbers tested before it match by domain, so this needs no network.
func TestHivetoonsIsIdentified(t *testing.T) {
	g := &Grabber{URL: "https://hivetoons.org/series/eleceed", Settings: &Settings{}}

	site, errs := g.IdentifySite()
	if len(errs) > 0 {
		t.Fatalf("IdentifySite() errs = %v", errs)
	}
	if _, ok := site.(*Hivetoons); !ok {
		t.Fatalf("IdentifySite() = %T, want *Hivetoons", site)
	}
}
