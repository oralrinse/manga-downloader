// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

const (
	rizzFixtureDir = "testdata/plainhtml/rizz"
	rizzSeriesURL  = "https://rizzfables.com/series/r2311170-legends-of-the-swordsman-scholar"
	// rizzBanner is the Discord invite banner that ends every rizzfables reader
	// page: #readerarea > a[href="https://discord.com/invite/..."] > img.
	rizzBanner = "https://cdn.rizzfables.com/wp-content/uploads/2024/08/20/66c47bc2c15dd.webp"
)

func rizzFixtureDoc(t *testing.T, name string) *goquery.Document {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(rizzFixtureDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return docFromHTML(t, string(body))
}

// rizzBodyImages returns the reader's page images as the markup nests them:
// direct children of #readerarea, i.e. page 1..N with the linked banner left
// out. It doubles as the expected DOM order.
func rizzBodyImages(t *testing.T, doc *goquery.Document) []string {
	t.Helper()
	srcs := []string{}
	doc.Find("#readerarea > img").Each(func(_ int, s *goquery.Selection) {
		srcs = append(srcs, s.AttrOr("src", ""))
	})
	return srcs
}

// TestPlainHTMLRizzReaderBannerSkipped pins the real capture: the selector
// "#readerarea img" matches one image more than the chapter has pages, because
// the reader nests a Discord invite banner in a link after the last page.
// Both the raw collector and chapterFromDoc must return only the body images,
// unchanged and in DOM order.
func TestPlainHTMLRizzReaderBannerSkipped(t *testing.T) {
	cases := []struct {
		fixture       string
		chapterURL    string
		wantAllImages int // #readerarea img, banner included
		wantPages     int // #readerarea > img, the actual pages
	}{
		{
			fixture:       "reader-ch1.html",
			chapterURL:    "https://rizzfables.com/chapter/r2311170-legends-of-the-swordsman-scholar-chapter-1",
			wantAllImages: 30,
			wantPages:     29,
		},
		{
			fixture:       "reader-ch163.html",
			chapterURL:    "https://rizzfables.com/chapter/r2311170-legends-of-the-swordsman-scholar-chapter-163",
			wantAllImages: 17,
			wantPages:     16,
		},
	}

	for _, tc := range cases {
		t.Run(tc.fixture, func(t *testing.T) {
			doc := rizzFixtureDoc(t, tc.fixture)

			if got := doc.Find("#readerarea img").Length(); got != tc.wantAllImages {
				t.Fatalf("#readerarea img = %d, want %d (fixture no longer demonstrates the defect)", got, tc.wantAllImages)
			}
			body := rizzBodyImages(t, doc)
			if len(body) != tc.wantPages {
				t.Fatalf("#readerarea > img = %d, want %d", len(body), tc.wantPages)
			}

			// The fixture must really contain the linked banner this filter is
			// about, on another host, otherwise the test proves nothing.
			banner := doc.Find("#readerarea > a[href] > img")
			if banner.Length() != 1 {
				t.Fatalf("#readerarea > a[href] > img = %d, want 1", banner.Length())
			}
			if got := banner.First().AttrOr("src", ""); got != rizzBanner {
				t.Fatalf("banner src = %q, want %q", got, rizzBanner)
			}

			got := getPlainHTMLImageURLFromPage("#readerarea img", doc, tc.chapterURL)
			if !reflect.DeepEqual(got, body) {
				t.Fatalf("collected pages = %d %v, want the %d direct children %v", len(got), got, len(body), body)
			}
			for _, src := range got {
				if src == rizzBanner {
					t.Fatalf("banner %s was collected as a page", rizzBanner)
				}
			}

			// The same filter must apply on the path the downloader takes.
			m := PlainHTML{Grabber: &Grabber{URL: rizzSeriesURL}, site: SiteSelector{Image: "#readerarea img"}}
			ch := m.chapterFromDoc(&PlainHTMLChapter{URL: tc.chapterURL}, doc)
			if ch.PagesCount != int64(tc.wantPages) {
				t.Fatalf("chapterFromDoc PagesCount = %d, want %d", ch.PagesCount, tc.wantPages)
			}
			if len(ch.Pages) != tc.wantPages {
				t.Fatalf("chapterFromDoc built %d pages, want %d", len(ch.Pages), tc.wantPages)
			}
			for i, page := range ch.Pages {
				if page.URL != body[i] {
					t.Fatalf("page %d URL = %q, want %q", i, page.URL, body[i])
				}
			}
		})
	}
}

// TestPlainHTMLAnchoredImagesKept covers the negative side of the filter: only
// an anchored image whose link leaves the site and is not an image file is a
// banner. Anchored page images, unanchored pages and the existing data:
// placeholder handling must all behave exactly as before.
func TestPlainHTMLAnchoredImagesKept(t *testing.T) {
	const pageURL = "https://rizzfables.com/chapter/r2311170-legends-of-the-swordsman-scholar-chapter-1"

	cases := []struct {
		name     string
		html     string
		pageURL  string
		selector string
		want     []string
	}{
		{
			name: "anchor href is an image URL",
			html: `<div id="readerarea">` +
				`<a href="https://other.example/files/page-1.jpg"><img src="https://cdn.55779955.xyz/page-1.webp"/></a>` +
				`<a href="https://other.example/files/page-2.JPG?token=x"><img src="https://cdn.55779955.xyz/page-2.webp"/></a>` +
				`</div>`,
			pageURL: pageURL,
			want:    []string{"https://cdn.55779955.xyz/page-1.webp", "https://cdn.55779955.xyz/page-2.webp"},
		},
		{
			name: "anchor to the same host",
			html: `<div id="readerarea">` +
				`<a href="/reader/full"><img src="https://cdn.55779955.xyz/page-1.webp"/></a>` +
				`<a href="https://rizzfables.com/reader/full"><img src="https://cdn.55779955.xyz/page-2.webp"/></a>` +
				`<a href="https://www.rizzfables.com/reader/full"><img src="https://cdn.55779955.xyz/page-3.webp"/></a>` +
				`</div>`,
			pageURL: pageURL,
			want:    []string{"https://cdn.55779955.xyz/page-1.webp", "https://cdn.55779955.xyz/page-2.webp", "https://cdn.55779955.xyz/page-3.webp"},
		},
		{
			name:    "no anchors",
			html:    `<div id="readerarea"><img src="https://cdn.55779955.xyz/page-1.webp"/><img src="https://cdn.55779955.xyz/page-2.webp"/></div>`,
			pageURL: pageURL,
			want:    []string{"https://cdn.55779955.xyz/page-1.webp", "https://cdn.55779955.xyz/page-2.webp"},
		},
		{
			name:    "data uri only image keeps the placeholder rule",
			html:    `<div id="readerarea"><img src="data:image/gif;base64,abc"/></div>`,
			pageURL: pageURL,
			want:    []string{""},
		},
		{
			name: "cross host non image links are skipped in DOM order",
			html: `<div id="readerarea">` +
				`<a href="https://discord.gg/xyz"><img src="https://cdn.rizzfables.com/banner-1.webp"/></a>` +
				`<img src="https://cdn.55779955.xyz/page-1.webp"/>` +
				`<a href="//ads.example/click"><img src="https://cdn.example/banner-2.webp"/></a>` +
				`<img src="https://cdn.55779955.xyz/page-2.webp"/>` +
				`</div>`,
			pageURL: pageURL,
			want:    []string{"https://cdn.55779955.xyz/page-1.webp", "https://cdn.55779955.xyz/page-2.webp"},
		},
		{
			name:     "without the page URL nothing is filtered",
			html:     `<div id="readerarea"><a href="https://discord.gg/xyz"><img src="https://cdn.rizzfables.com/banner.webp"/></a><img src="https://cdn.55779955.xyz/page-1.webp"/></div>`,
			selector: "img", // the historical call shape, used by utoon
			want:     []string{"https://cdn.rizzfables.com/banner.webp", "https://cdn.55779955.xyz/page-1.webp"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := docFromHTML(t, tc.html)

			selector := tc.selector
			if selector == "" {
				selector = "#readerarea img"
			}
			var got []string
			if tc.pageURL == "" {
				got = getPlainHTMLImageURL(selector, doc)
			} else {
				got = getPlainHTMLImageURLFromPage(selector, doc, tc.pageURL)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
