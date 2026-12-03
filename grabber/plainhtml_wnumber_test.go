// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

// plainhtml2FixturePath points at the pages this squad saved from the live
// w-number WordPress network under docs/mvp2/agents/plainhtml2/fixtures/.
// Tests run from the package directory, hence the "..".
func plainhtml2FixturePath(name string) string {
	return filepath.Join("..", "docs", "mvp2", "agents", "plainhtml2", "fixtures", name)
}

func plainhtml2Fixture(t *testing.T, name, pageURL string) *PlainHTML {
	t.Helper()
	raw, err := os.ReadFile(plainhtml2FixturePath(name))
	if err != nil {
		t.Fatalf("could not read fixture %s: %v", name, err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("could not parse fixture %s: %v", name, err)
	}
	return &PlainHTML{Grabber: &Grabber{URL: pageURL}, doc: doc}
}

// TestPlainHTMLWNumberFixture covers the w-number WordPress network
// (w85.thetowerofgod.com and siblings): the homepage is the series page, the
// chapter list is the "All Chapters" widget inside #Chapters_List, and reader
// pages carry each page twice, as an a3-lazy-load placeholder <img data-src>
// plus a <noscript> twin. net/html parses <noscript> content as text, so the
// DOM has one node per page and the data-src URL must beat the shared
// lazy_placeholder.gif in src.
func TestPlainHTMLWNumberFixture(t *testing.T) {
	const seriesURL = "https://w85.thetowerofgod.com/"
	m := plainhtml2Fixture(t, "w85-series-trimmed.html", seriesURL)

	if !m.matchSite(siteSelectors) {
		t.Fatal("matchSite rejected the w85 series fixture")
	}
	if m.site.Rows != `#Chapters_List a[href*="chapter-"]` {
		t.Fatalf("matched the wrong selector entry: %q", m.site.Rows)
	}

	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if title != "Tower Of God" {
		t.Fatalf("title = %q, want %q", title, "Tower Of God")
	}

	chapters, errs := m.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 653 {
		t.Fatalf("chapters = %d, want 653", len(chapters))
	}
	if got := chapters[0].GetNumber(); got != 653 {
		t.Errorf("first chapter number = %v, want 653", got)
	}
	if got := chapters[len(chapters)-1].GetNumber(); got != 1 {
		t.Errorf("last chapter number = %v, want 1", got)
	}
	const lastURL = "https://w85.thetowerofgod.com/manga/tower-of-god-chapter-1/"
	if got := chapters[len(chapters)-1].(*PlainHTMLChapter).URL; got != lastURL {
		t.Errorf("last chapter URL = %q, want %q", got, lastURL)
	}

	reader := m.chapterFromDoc(chapters[0], plainhtml2Fixture(t, "w85-reader-trimmed.html", "https://w85.thetowerofgod.com/manga/tower-of-god-chapter-327/").doc)
	if reader.PagesCount != 113 {
		t.Fatalf("reader pages = %d, want 113", reader.PagesCount)
	}
	const firstPage = "https://1.bp.blogspot.com/-zupVtxCutHM/XtkcZ63S6BI/AAAAAAAAbVU/N5fXZVpmW_oG32ZxzDLY6_pHy36MmbskACLcBGAsYHQ/s15000/001.jpg"
	const lastPage = "https://1.bp.blogspot.com/-7x33CwqhyBw/Xtkc6jML5zI/AAAAAAAAbcU/W4D3q4Stbjc7-G98NyOJnEXSbqu6cbk1ACLcBGAsYHQ/s15000/113.jpg"
	if got := reader.Pages[0].URL; got != firstPage {
		t.Errorf("first page = %q, want %q", got, firstPage)
	}
	if got := reader.Pages[len(reader.Pages)-1].URL; got != lastPage {
		t.Errorf("last page = %q, want %q", got, lastPage)
	}
	for i, page := range reader.Pages {
		if strings.Contains(page.URL, "lazy_placeholder") {
			t.Fatalf("page %d is the a3-lazy-load placeholder: %q", i, page.URL)
		}
	}
}

// TestPlainHTMLWNumberPlainReaderFixture is the same entry on a sibling host
// whose reader skips the lazy-load plugin: w14.maid-sama.com ships plain
// <img src> Blogger URLs, so the Image selector must not depend on data-src.
func TestPlainHTMLWNumberPlainReaderFixture(t *testing.T) {
	m := plainhtml2Fixture(t, "w14-series-trimmed.html", "https://w14.maid-sama.com/")
	if !m.matchSite(siteSelectors) {
		t.Fatal("matchSite rejected the w14 series fixture")
	}
	if m.site.Rows != `#Chapters_List a[href*="chapter-"]` {
		t.Fatalf("matched the wrong entry: %q", m.site.Rows)
	}

	chapters, errs := m.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 102 {
		t.Fatalf("chapters = %d, want 102", len(chapters))
	}
	var chapter45 *PlainHTMLChapter
	for _, c := range chapters {
		if pc, ok := c.(*PlainHTMLChapter); ok && pc.URL == "https://w14.maid-sama.com/manga/maid-sama-chapter-45/" {
			chapter45 = pc
		}
	}
	if chapter45 == nil {
		t.Fatal("chapter 45 not found in the w14 list")
	}

	reader := m.chapterFromDoc(chapter45, plainhtml2Fixture(t, "w14-reader-trimmed.html", chapter45.URL).doc)
	if reader.PagesCount != 30 {
		t.Fatalf("reader pages = %d, want 30", reader.PagesCount)
	}
	if got := reader.Pages[0].URL; !strings.Contains(got, "blogger.googleusercontent.com") || !strings.HasSuffix(got, "/s1600/01.jpg") {
		t.Errorf("first page = %q, want the Blogger page 01.jpg", got)
	}
}

// TestIsLazyPlaceholderSrc pins the placeholder recognition to the assets the
// lazy-load plugins actually ship.
func TestIsLazyPlaceholderSrc(t *testing.T) {
	cases := map[string]bool{
		"//w85.thetowerofgod.com/wp-content/plugins/a3-lazy-load/assets/images/lazy_placeholder.gif": true,
		"/assets/images/lazy-placeholder.png":                                                        true,
		"/assets/lazyload-placeholder.svg":                                                           true,
		"https://1.bp.blogspot.com/-x/s15000/001.jpg":                                                false,
		"": false,
	}
	for src, want := range cases {
		if got := isLazyPlaceholderSrc(src); got != want {
			t.Errorf("isLazyPlaceholderSrc(%q) = %v, want %v", src, got, want)
		}
	}
}
