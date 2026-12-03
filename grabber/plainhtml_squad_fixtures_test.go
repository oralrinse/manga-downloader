// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

// fixturePath points at the trimmed real pages this squad saved under
// docs/mvp/squads/plainhtml/fixtures/<host>/. Tests run from the package
// directory, hence the "..".
func fixturePath(host, name string) string {
	return filepath.Join("..", "docs", "mvp", "squads", "plainhtml", "fixtures", host, name)
}

func fixtureDoc(t *testing.T, host, name string) *goquery.Document {
	t.Helper()
	raw, err := os.ReadFile(fixturePath(host, name))
	if err != nil {
		t.Fatalf("could not read fixture %s/%s: %v", host, name, err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("could not parse fixture %s/%s: %v", host, name, err)
	}
	return doc
}

func fixturePlainHTML(t *testing.T, host, name, pageURL string) *PlainHTML {
	t.Helper()
	return &PlainHTML{
		Grabber: &Grabber{URL: pageURL},
		doc:     fixtureDoc(t, host, name),
	}
}

// TestPlainHTMLMangadramaFixture covers the "init-manga" WordPress template:
// the series page lists chapters as UIKit buttons inside div.chapter-list, and
// the reader ships its page images as an AES-encrypted blob that has to be
// decrypted before anything can be downloaded.
func TestPlainHTMLMangadramaFixture(t *testing.T) {
	const seriesURL = "https://mangadrama.com/manga/shark/"
	m := fixturePlainHTML(t, "mangadrama.com", "series.html", seriesURL)

	if !m.matchSite(siteSelectors) {
		t.Fatal("matchSite rejected the mangadrama series fixture")
	}
	if m.site.Rows != `div.chapter-list > div.uk-position-relative:has(a[href*="/chapter-"])` {
		t.Fatalf("matched the wrong selector entry: %q", m.site.Rows)
	}

	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if title != "Shark" {
		t.Fatalf("title = %q, want %q", title, "Shark")
	}

	chapters, errs := m.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 3 {
		t.Fatalf("chapters = %d, want 3", len(chapters))
	}
	wantNumbers := []float64{429, 428, 427}
	wantURLs := []string{
		"https://mangadrama.com/manga/shark/chapter-429/",
		"https://mangadrama.com/manga/shark/chapter-428/",
		"https://mangadrama.com/manga/shark/chapter-427/",
	}
	for i, c := range chapters {
		if got := c.GetNumber(); got != wantNumbers[i] {
			t.Errorf("chapter %d number = %v, want %v", i, got, wantNumbers[i])
		}
		if got := c.(*PlainHTMLChapter).URL; got != wantURLs[i] {
			t.Errorf("chapter %d URL = %q, want %q", i, got, wantURLs[i])
		}
	}

	reader := m.chapterFromDoc(chapters[0], fixtureDoc(t, "mangadrama.com", "reader.html"))
	if reader.PagesCount != 17 {
		t.Fatalf("reader pages = %d, want 17 (decrypted from InitMangaEncryptedChapter)", reader.PagesCount)
	}
	const firstPage = "https://cdn.mangadrama.com/chapters/2670/1/2026/08/02/63020138df0a-01.jpg"
	if got := reader.Pages[0].URL; got != firstPage {
		t.Errorf("first page = %q, want %q", got, firstPage)
	}
	lastPage := reader.Pages[len(reader.Pages)-1].URL
	if !strings.HasPrefix(lastPage, "https://cdn.mangadrama.com/chapters/2670/1/2026/08/02/") ||
		!strings.Contains(lastPage, "-17.jpg") {
		t.Errorf("last page = %q, want the 17th slice of the chapter", lastPage)
	}
}

// TestPlainHTML108ReadFixture covers the Thai "themesia" template that 108read
// uses: the existing mangastream/themesia entry already matches the rows, but
// its labels are Thai ("ตอนที่ 12"), so chapter numbers only parse once
// parseChapterNumber learns that prefix. Reader pages carry the page list in a
// ts_reader.run(...) blob, handled generically.
func TestPlainHTML108ReadFixture(t *testing.T) {
	const seriesURL = "https://www.108read.com/manga/i-became-the-manager-of-a-sponsored-idol/"
	m := fixturePlainHTML(t, "108read.com", "series.html", seriesURL)

	if !m.matchSite(siteSelectors) {
		t.Fatal("matchSite rejected the 108read series fixture")
	}
	if m.site.Chapter != ".chapternum" {
		t.Fatalf("matched the wrong selector entry (chapter element %q)", m.site.Chapter)
	}

	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if title != "I Became the Manager of a Sponsored Idol" {
		t.Fatalf("title = %q", title)
	}

	chapters, errs := m.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 3 {
		t.Fatalf("chapters = %d, want 3", len(chapters))
	}
	wantNumbers := []float64{12, 11, 10}
	wantURLs := []string{
		"https://www.108read.com/12-i-became-the-manager-of-a-sponsored-idol/",
		"https://www.108read.com/11-i-became-the-manager-of-a-sponsored-idol/",
		"https://www.108read.com/10-i-became-the-manager-of-a-sponsored-idol/",
	}
	for i, c := range chapters {
		if got := c.GetNumber(); got != wantNumbers[i] {
			t.Errorf("chapter %d number = %v, want %v", i, got, wantNumbers[i])
		}
		if got := c.(*PlainHTMLChapter).URL; got != wantURLs[i] {
			t.Errorf("chapter %d URL = %q, want %q", i, got, wantURLs[i])
		}
	}

	readerDoc := fixtureDoc(t, "108read.com", "reader.html")
	imgs := getPlainHTMLReaderImages(m.site, readerDoc, wantURLs[0])
	if len(imgs) != 60 {
		t.Fatalf("reader images = %d, want 60", len(imgs))
	}
	const firstPage = "https://img.108read.com/2026/12/e3/FZ9MU8K82E_20261202T145040.jpg"
	if imgs[0] != firstPage {
		t.Errorf("first reader image = %q, want %q", imgs[0], firstPage)
	}
	if !strings.HasPrefix(imgs[len(imgs)-1], "https://img.108read.com/2026/12/") {
		t.Errorf("last reader image = %q", imgs[len(imgs)-1])
	}
}

// TestPlainHTMLHentai20Fixture covers the Madara variant whose series page
// ships a completely empty #manga-chapters-holder (only a spinner, no "not
// loaded" placeholder rows) and whose reader images live in data-src.
func TestPlainHTMLHentai20Fixture(t *testing.T) {
	const seriesURL = "https://www.hentai20.ink/manga/set-it-raw/"
	m := fixturePlainHTML(t, "hentai20.ink", "series.html", seriesURL)

	if !madaraHolderAwaitingChapters(m.doc) {
		t.Fatal("spinner-only Madara holder was not recognised as ajax-loaded")
	}
	if !m.matchSite(siteSelectors) {
		t.Fatal("matchSite rejected the hentai20 series fixture")
	}
	if m.site.Rows != madaraChapterRows {
		t.Fatalf("matched the wrong selector entry: %q", m.site.Rows)
	}
	if m.rows.Length() != 0 {
		t.Fatalf("rows = %d, want 0 (the list arrives from /ajax/chapters)", m.rows.Length())
	}

	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if title != "Set It! Raw" {
		t.Fatalf("title = %q", title)
	}

	readerDoc := fixtureDoc(t, "hentai20.ink", "reader.html")
	imgs := getPlainHTMLReaderImages(m.site, readerDoc, seriesURL)
	if len(imgs) != 3 {
		t.Fatalf("reader images = %d, want 3", len(imgs))
	}
	want := []string{
		"https://www.hentai20.ink/wp-content/uploads/WP-manga/data/manga_6ab1307c3811b/set-it-raw-chapter-123/1-438.jpg",
		"https://www.hentai20.ink/wp-content/uploads/WP-manga/data/manga_6ab1307c3811b/set-it-raw-chapter-123/2-14438.jpg",
		"https://www.hentai20.ink/wp-content/uploads/WP-manga/data/manga_6ab1307c3811b/set-it-raw-chapter-123/3-14438.jpg",
	}
	for i := range want {
		if imgs[i] != want[i] {
			t.Errorf("reader image %d = %q, want %q", i, imgs[i], want[i])
		}
	}
}

// TestParseChapterNumberThai pins the Thai numbering fallback ("ตอนที่ 12"),
// the defect that made 108read.com look like a series with no chapters.
func TestParseChapterNumberThai(t *testing.T) {
	cases := []struct {
		in     string
		want   float64
		wantOk bool
	}{
		{"ตอนที่ 12", 12, true},
		{"ตอนที่ 12.5", 12.5, true},
		{"  ตอนที่ 7  ", 7, true},
		{"ตอนที่ 100", 100, true},
		{"ตอนที่", 0, false},
		{"ประกาศ", 0, false},
	}
	for _, c := range cases {
		got, ok := parseChapterNumber(c.in)
		if ok != c.wantOk || (ok && got != c.want) {
			t.Errorf("parseChapterNumber(%q) = (%v, %v), want (%v, %v)", c.in, got, ok, c.want, c.wantOk)
		}
	}
}

// TestInitMangaChapterImagesRejectsGarbage guards the decryptor: a page that
// merely mentions the marker must not make the reader panic or return
// nonsense, it must fall through to the normal DOM extraction.
func TestInitMangaChapterImagesRejectsGarbage(t *testing.T) {
	cases := []string{
		"",
		"<html><body>InitMangaEncryptedChapter</body></html>",
		`<script>var InitMangaEncryptedChapter = {"ciphertext":"AAAA","iv":"zz","salt":"00"};</script>` +
			`<script>var InitMangaData = {"decryption_key":"MDBBQ0NDNUFGNkIzNDhBQg=="};</script>`,
	}
	for i, html := range cases {
		if imgs := initMangaChapterImages(html); len(imgs) != 0 {
			t.Errorf("case %d: got %v, want no images from a malformed blob", i, imgs)
		}
	}
	if imgs := initMangaChapterImages("<html><body><img src=\"https://a.test/1.jpg\"></body></html>"); len(imgs) != 0 {
		t.Errorf("a page without the marker returned %v", imgs)
	}
}

// TestPlainHTMLSleepyTranslationsTextChapter documents why the fourth site,
// sleepytranslations.com, gets NO SiteSelector entry: its chapter pages are
// web-novel text ("chapter-type-text", <div class="text-left"><p>...), so the
// .reading-content wrapper holds no page <img> at all. Any selector that
// filters out the theme chrome therefore yields zero images and still fails,
// which is why the site is out of scope rather than mis-selected. The series
// page itself is a plain Madara ajax page (spinner-only holder) and is already
// accepted by the generic Madara fallback.
func TestPlainHTMLSleepyTranslationsTextChapter(t *testing.T) {
	const seriesURL = "https://sleepytranslations.com/series/after-i-married-the-disabled-war-god-as-my-concubine/"
	m := fixturePlainHTML(t, "sleepytranslations.com", "series.html", seriesURL)

	if !m.matchSite(siteSelectors) {
		t.Fatal("the generic Madara fallback should accept the ajax-loaded series page")
	}
	if m.site.Rows != madaraChapterRows {
		t.Fatalf("matched %q, want the Madara ajax entry", m.site.Rows)
	}

	reader := fixtureDoc(t, "sleepytranslations.com", "reader-text.html")
	content := reader.Find("div.reading-content")
	if content.Length() == 0 {
		t.Fatal("fixture lost its reading-content wrapper")
	}
	if n := content.Find("img").Length(); n != 0 {
		t.Fatalf("text chapter has %d <img> in reading-content, want 0 (only theme chrome elsewhere)", n)
	}
	if n := content.Find(".text-left p").Length(); n < 3 {
		t.Fatalf("text chapter paragraphs = %d, want at least 3", n)
	}
	if !strings.Contains(content.Text(), "As night fell") {
		t.Fatal("fixture does not carry the chapter prose")
	}
}
