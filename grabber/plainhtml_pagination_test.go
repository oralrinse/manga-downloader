// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// readerPage renders one hxy4-style reader page: a fixed set of lazy images plus
// an optional "next page" link.
func readerPage(prefix string, first, count int, next string) string {
	imgs := ""
	for i := 0; i < count; i++ {
		imgs += fmt.Sprintf(`<img class="lazy" data-original="https://cdn.example/%s/%d.jpg"/>`, prefix, first+i)
	}
	link := ""
	if next != "" {
		link = fmt.Sprintf(`<a id="nextPage" href="%s">next</a>`, next)
	}
	return fmt.Sprintf(`<html><body><div id="reader"><p>%s</p>%s</div>%s</body></html>`, prefix, imgs, link)
}

// TestPlainHTMLFollowsReaderPagination covers readers that split a chapter over
// several pages (hxy4.com serves five images per page behind
// `<a id="nextPage" href="?page=N">`). Archiving only the first page would store
// a fifth of the chapter as if it were the whole thing.
func TestPlainHTMLFollowsReaderPagination(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RawQuery {
		case "":
			fmt.Fprint(w, readerPage("p1", 1, 5, "?page=2"))
		case "page=2":
			fmt.Fprint(w, readerPage("p2", 6, 5, srv.URL+"/chapter/9?page=3"))
		case "page=3":
			fmt.Fprint(w, readerPage("p3", 11, 2, ""))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	m := PlainHTML{
		Grabber: &Grabber{URL: srv.URL + "/manhua/1"},
		site:    SiteSelector{Image: "#reader img"},
	}
	chapter, err := m.FetchChapter(&PlainHTMLChapter{URL: srv.URL + "/chapter/9"})
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}

	want := []string{}
	for i := 1; i <= 12; i++ {
		want = append(want, fmt.Sprintf("https://cdn.example/p%d/%d.jpg", pageOf(i), i))
	}
	got := []string{}
	for _, p := range chapter.Pages {
		got = append(got, p.URL)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pages = %v, want %v", got, want)
	}
	if chapter.PagesCount != 12 {
		t.Fatalf("PagesCount = %d, want 12", chapter.PagesCount)
	}
	for i, p := range chapter.Pages {
		if p.Number != int64(i) {
			t.Fatalf("page %d numbered %d", i, p.Number)
		}
	}
}

// pageOf maps an image index back to the reader page it came from, following the
// layout above (5 + 5 + 2).
func pageOf(i int) int {
	switch {
	case i <= 5:
		return 1
	case i <= 10:
		return 2
	default:
		return 3
	}
}

// TestPlainHTMLPaginationStopsOnForeignHost keeps the walk on the reader's own
// host: a "next page" pointing elsewhere is a redirect to an ad or an external
// viewer, never another page of the same chapter.
func TestPlainHTMLPaginationStopsOnForeignHost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, readerPage("p1", 1, 3, "https://elsewhere.example/chapter/9?page=2"))
	}))
	defer srv.Close()

	m := PlainHTML{
		Grabber: &Grabber{URL: srv.URL + "/manhua/1"},
		site:    SiteSelector{Image: "#reader img"},
	}
	chapter, err := m.FetchChapter(&PlainHTMLChapter{URL: srv.URL + "/chapter/9"})
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if len(chapter.Pages) != 3 {
		t.Fatalf("pages = %d, want 3 (foreign next page must be ignored)", len(chapter.Pages))
	}
}

// TestPlainHTMLPaginationStopsOnLoop covers a reader that links back to itself:
// the walk must not fetch the same page twice or spin until the cap.
func TestPlainHTMLPaginationStopsOnLoop(t *testing.T) {
	var hits int
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		fmt.Fprint(w, readerPage("p1", 1, 3, srv.URL+"/chapter/9"))
	}))
	defer srv.Close()

	m := PlainHTML{
		Grabber: &Grabber{URL: srv.URL + "/manhua/1"},
		site:    SiteSelector{Image: "#reader img"},
	}
	chapter, err := m.FetchChapter(&PlainHTMLChapter{URL: srv.URL + "/chapter/9"})
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if len(chapter.Pages) != 3 {
		t.Fatalf("pages = %d, want 3", len(chapter.Pages))
	}
	if hits != 1 {
		t.Fatalf("server hits = %d, want 1 (self-referencing next page must stop the walk)", hits)
	}
}

// TestPlainHTMLCollectsDataOriginal covers readers that keep the real address in
// data-original and a 1x1 placeholder in src (hxy4.com, and many Chinese
// readers that share the theme).
func TestPlainHTMLCollectsDataOriginal(t *testing.T) {
	doc := docFromHTML(t, `<html><body><div id="reader">`+
		`<img class="lazy" src="data:image/gif;base64,R0lGOD" data-original="https://cdn.example/1.jpg"/>`+
		`<img class="lazy" src="data:image/gif;base64,R0lGOD" data-original="https://cdn.example/2.jpg"/>`+
		`</div></body></html>`)

	got := getPlainHTMLImageURLFromPage("#reader img", doc, "https://hxy4.com/chapter/1")
	want := []string{"https://cdn.example/1.jpg", "https://cdn.example/2.jpg"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("images = %v, want %v", got, want)
	}
}

// TestPlainHTMLFallsBackToTSReader covers readers that never render page tags at
// all and keep the ordered list in a ts_reader.run({...}) payload (up-manga.com).
func TestPlainHTMLFallsBackToTSReader(t *testing.T) {
	doc := docFromHTML(t, `<html><body><div id="readerarea"></div><script>`+
		`ts_reader.run({"sources":[{"images":["https://cdn.example/a.webp","https://cdn.example/b.webp"]}]});`+
		`</script></body></html>`)

	got := getPlainHTMLImageURLFromPage("#readerarea img", doc, "https://up-manga.example/chapter/1")
	want := []string{"https://cdn.example/a.webp", "https://cdn.example/b.webp"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("images = %v, want %v", got, want)
	}
}
