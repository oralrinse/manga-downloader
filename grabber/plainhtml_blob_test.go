// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"reflect"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func docFromFile(t *testing.T, path string) *goquery.Document {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("could not open fixture %s: %v", path, err)
	}
	defer f.Close()
	doc, err := goquery.NewDocumentFromReader(f)
	if err != nil {
		t.Fatalf("could not parse fixture %s: %v", path, err)
	}
	return doc
}

// TestGetPlainHTMLImageURLScriptBlob covers the bounded script-blob fallback
// and the per-site relative-array hint. Both only replace the DOM list when
// they yield at least two pages and more pages than the DOM did.
func TestGetPlainHTMLImageURLScriptBlob(t *testing.T) {
	cases := []struct {
		name    string
		site    SiteSelector
		pageURL string
		html    string
		want    []string
	}{
		{
			name:    "absolute qwik/state blob when the DOM has no image",
			site:    SiteSelector{Image: "img"},
			pageURL: "https://xcomic.me/chapter/q2yl7e",
			html: `<html><body><div id="reader"></div><script type="qwik/state">` +
				`[10,"0AA",0,"imageUrls",4,[0,"https://i01.img02.org/a.webp",0,"https://i02.img00.org/b.jpeg",0,"https://i03.img01.org/c.png"]]` +
				`</script></body></html>`,
			want: []string{"https://i01.img02.org/a.webp", "https://i02.img00.org/b.jpeg", "https://i03.img01.org/c.png"},
		},
		{
			name:    "DOM page list wins when the blob is no larger",
			site:    SiteSelector{Image: "#reader img"},
			pageURL: "https://example.com/ch/1",
			html: `<html><body><div id="reader">` +
				`<img src="https://a.co/1.jpg"/><img src="https://a.co/2.jpg"/><img src="https://a.co/3.jpg"/>` +
				`</div><script>var pages = ["https://b.co/1.jpg","https://b.co/2.jpg"];</script></body></html>`,
			want: []string{"https://a.co/1.jpg", "https://a.co/2.jpg", "https://a.co/3.jpg"},
		},
		{
			name:    "single script image is not a chapter",
			site:    SiteSelector{Image: "img"},
			pageURL: "https://example.com/ch/1",
			html:    `<html><body><script>cover:"https://a.co/cover.jpg"</script></body></html>`,
			want:    []string{},
		},
		{
			name:    "recommendation <img> thumbnails are outside the reader selector",
			site:    SiteSelector{Image: "#reader img"},
			pageURL: "https://example.com/ch/1",
			html: `<html><body><div class="rec">` +
				`<img src="https://a.co/rec1.jpg"/><img src="https://a.co/rec2.jpg"/><img src="https://a.co/rec3.jpg"/>` +
				`</div><div id="reader"></div><script>pages:["https://cdn.co/1.webp","https://cdn.co/2.webp"]</script></body></html>`,
			want: []string{"https://cdn.co/1.webp", "https://cdn.co/2.webp"},
		},
		{
			name:    "script blob de-duplicated in document order",
			site:    SiteSelector{Image: "img"},
			pageURL: "https://example.com/ch/1",
			html:    `<html><body><script>["https://a.co/1.jpg","https://a.co/2.jpg","https://a.co/1.jpg","https://a.co/3.avif"]</script></body></html>`,
			want:    []string{"https://a.co/1.jpg", "https://a.co/2.jpg", "https://a.co/3.avif"},
		},
		{
			name: "fffdm relative cont array joined with the CDN hint",
			site: SiteSelector{
				Image:           "#mhpic",
				ImageBlobArray:  "cont",
				ImageBlobPrefix: "https://img.fzacg.com/",
			},
			pageURL: "https://www.fffdm.com/manhua/2/1199/",
			html: `<html><body>` +
				`<img id="mhpic" src="https://img.fzacg.com/2026/11/001-x.webp"/>` +
				`<script>cont:["2026/11/001-x.webp","2026/11/002-y.webp","2026/11/003-z.webp"]</script>` +
				`</body></html>`,
			want: []string{
				"https://img.fzacg.com/2026/11/001-x.webp",
				"https://img.fzacg.com/2026/11/002-y.webp",
				"https://img.fzacg.com/2026/11/003-z.webp",
			},
		},
		{
			name:    "relative blob paths resolve against the reader URL without a prefix",
			site:    SiteSelector{Image: "img", ImageBlobArray: "imgs"},
			pageURL: "https://example.com/ch/1/",
			html:    `<html><body><script>imgs:["/p/1.jpg","/p/2.jpg"]</script></body></html>`,
			want:    []string{"https://example.com/p/1.jpg", "https://example.com/p/2.jpg"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc := docFromHTML(t, c.html)
			if got := getPlainHTMLReaderImages(c.site, doc, c.pageURL); !reflect.DeepEqual(got, c.want) {
				t.Errorf("getPlainHTMLReaderImages() = %v, want %v", got, c.want)
			}
		})
	}
}

// TestXcomicChapterFixture runs the reader parser over a real saved xcomic
// reader page: zero <img> elements, every page URL inside the qwik/state blob.
func TestXcomicChapterFixture(t *testing.T) {
	doc := docFromFile(t, "testdata/xcomic/chapter-1.html")
	got := getPlainHTMLReaderImages(SiteSelector{Image: "img"}, doc, "https://xcomic.me/chapter/q2yl7e")
	if len(got) != 33 {
		t.Fatalf("got %d pages, want 33", len(got))
	}
	if want := "https://i01.img02.org/_f/3c/yz/pnnzy/2BaVKj.zXp.O2Ld.J5wXN.webp"; got[0] != want {
		t.Errorf("first page = %q, want %q", got[0], want)
	}
	if want := "https://i02.img01.org/_f/3c/yz/pnnzy/k82A4g.NJk.z18.n17wN.webp"; got[len(got)-1] != want {
		t.Errorf("last page = %q, want %q", got[len(got)-1], want)
	}
}

// TestFffdmChapterFixture runs the reader parser over a real saved fffdm
// reader page: page 1 in the DOM plus 12 paths in the `cont` array.
func TestFffdmChapterFixture(t *testing.T) {
	doc := docFromFile(t, "testdata/fffdm/chapter-1199.html")
	site := SiteSelector{
		Image:           "#mhpic",
		ImageBlobArray:  "cont",
		ImageBlobPrefix: "https://img.fzacg.com/",
	}
	got := getPlainHTMLReaderImages(site, doc, "https://www.fffdm.com/manhua/2/1199/")
	if len(got) != 12 {
		t.Fatalf("got %d pages, want 12", len(got))
	}
	if want := "https://img.fzacg.com/2026/11/001-31ec30d0906b.webp"; got[0] != want {
		t.Errorf("first page = %q, want %q", got[0], want)
	}
	if want := "https://img.fzacg.com/2026/11/012-04451d378cf1.webp"; got[len(got)-1] != want {
		t.Errorf("last page = %q, want %q", got[len(got)-1], want)
	}
}

// TestXcomicSeriesFixture checks the table entry's row/title selectors against
// a saved /source/<id> page (the page that carries the full chapter list).
func TestXcomicSeriesFixture(t *testing.T) {
	doc := docFromFile(t, "testdata/xcomic/source.html")
	m := PlainHTML{
		Grabber: &Grabber{URL: "https://xcomic.me/source/zaj3el"},
		doc:     doc,
		site: SiteSelector{
			Title:     `meta[property="og:title"]`,
			TitleAttr: "content",
			TitleCut:  " ::",
			Rows:      `div.columns-1 a[href^="/chapter/"]`,
			Image:     "img",
		},
	}
	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if title != "Martial Wild West" {
		t.Errorf("title = %q, want %q", title, "Martial Wild West")
	}

	m.rows = doc.Find(m.site.Rows)
	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(chapters) != 132 {
		t.Fatalf("got %d chapters, want 132", len(chapters))
	}
	var ch1 *PlainHTMLChapter
	for _, f := range chapters {
		if c := f.(*PlainHTMLChapter); c.GetNumber() == 1 {
			ch1 = c
			break
		}
	}
	if ch1 == nil {
		t.Fatal("chapter 1 not found")
	}
	if want := "https://xcomic.me/chapter/q2yl7e"; ch1.URL != want {
		t.Errorf("chapter 1 URL = %q, want %q", ch1.URL, want)
	}
}

// TestFffdmSeriesFixture checks the fffdm table entry: rows are the anchors
// themselves, the number comes from the URL, and the title is the first
// series <h2> (not the "热门漫画推荐" recommendation heading).
func TestFffdmSeriesFixture(t *testing.T) {
	doc := docFromFile(t, "testdata/fffdm/series.html")
	m := PlainHTML{
		Grabber: &Grabber{URL: "https://www.fffdm.com/manhua/2/"},
		doc:     doc,
		site: SiteSelector{
			Title:    "h2.font-semibold",
			TitleCut: "漫画",
			Rows:     `ul.grid a[href^="../"]`,
			Image:    "#mhpic",
		},
	}
	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	// The <h2> reads "海贼王漫画 航海王 ONE PIECE ..."; TitleCut keeps the
	// name before the "漫画" catalogue suffix.
	wantTitle := "海贼王"
	if title != wantTitle {
		t.Errorf("title = %q, want %q", title, wantTitle)
	}

	m.rows = doc.Find(m.site.Rows)
	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	// 907 anchors: 839 numeric rows plus 37 slug rows whose label carries a
	// number ("1034(cxb)"), which the shared row parser accepts; the remaining
	// 31 have no usable number and are skipped.
	if len(chapters) != 876 {
		t.Fatalf("got %d chapters, want 876", len(chapters))
	}
	found := 0
	for _, f := range chapters {
		c := f.(*PlainHTMLChapter)
		if c.GetNumber() == 1199 {
			found++
			if want := "https://www.fffdm.com/manhua/2/1199/"; c.URL != want {
				t.Errorf("chapter 1199 URL = %q, want %q", c.URL, want)
			}
			if c.GetTitle() != "海贼王 1199话" {
				t.Errorf("chapter 1199 title = %q", c.GetTitle())
			}
		}
	}
	if found != 1 {
		t.Fatalf("chapter 1199 appears %d times, want 1", found)
	}
}

// TestFetchTitleCut covers the og:title + " :: SITE" suffix combination used
// by the xcomic family.
func TestFetchTitleCut(t *testing.T) {
	html := `<html><head><meta property="og:title" content="Martial Wild West :: COMIK.TO"></head><body></body></html>`
	m := PlainHTML{
		doc: docFromHTML(t, html),
		site: SiteSelector{
			Title:     `meta[property="og:title"]`,
			TitleAttr: "content",
			TitleCut:  " ::",
		},
	}
	got, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Martial Wild West" {
		t.Errorf("FetchTitle() = %q, want %q", got, "Martial Wild West")
	}
}

// TestScriptBlobDoesNotTouchCompleteReader is the in-code counterpart of the
// toongod negative check: a reader whose DOM already lists every page keeps
// exactly that list even when its scripts also contain image URLs.
func TestScriptBlobDoesNotTouchCompleteReader(t *testing.T) {
	html := `<html><body><div class="reading-content">` +
		`<img src="https://cdn.toongod.cc/1.jpg"/><img src="https://cdn.toongod.cc/2.jpg"/>` +
		`</div><script>var cover = "https://cdn.toongod.cc/cover.jpg";</script></body></html>`
	got := getPlainHTMLReaderImages(SiteSelector{Image: "div.reading-content img"}, docFromHTML(t, html), "https://toongod.cc/webtoon/x/1")
	want := []string{"https://cdn.toongod.cc/1.jpg", "https://cdn.toongod.cc/2.jpg"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
