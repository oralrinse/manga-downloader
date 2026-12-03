// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

// mangarama fixtures: a trimmed copy of
// https://mangarama.com.ua/manga/tilky-ya-mozhu-voskresaty/chapter-1/ (the
// reading-content holder plus the inline MANHVA_READER_CONFIG script; the 77 KB
// reader.js is stripped) and the first three pages of the real
// /wp-json/manhva-reader/v1/chapter response. The real chapter has 87 pages;
// the fixture keeps three so the fixture stays small.
func readMangaramaFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "docs", "mvp", "squads", "madara-images", "fixtures", name))
	if err != nil {
		t.Fatalf("read fixture %s: %s", name, err)
	}
	return data
}

func TestTcbManhvaReaderConfigFromFixture(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(readMangaramaFixture(t, "mangarama-chapter-1.html"))))
	if err != nil {
		t.Fatalf("parse fixture: %s", err)
	}
	cfg, ok := manhvaReaderConfigFromDoc(doc)
	if !ok {
		t.Fatal("manhvaReaderConfigFromDoc = false, want the fixture's reader config")
	}
	if cfg.Endpoint != "https://mangarama.com.ua/wp-json/manhva-reader/v1/chapter" {
		t.Errorf("endpoint = %q", cfg.Endpoint)
	}
	if cfg.PostID != 1161 {
		t.Errorf("postId = %d, want 1161", cfg.PostID)
	}
	if cfg.ChapterSlug != "chapter-1" {
		t.Errorf("chapterSlug = %q, want chapter-1", cfg.ChapterSlug)
	}
	if !strings.HasPrefix(cfg.Token, "v1.") {
		t.Errorf("token = %q, want the page's v1 token", cfg.Token)
	}
	// The team block is a nested object inside the config; a non-greedy regexp
	// would stop at its first closing brace and fail to decode this.
	if cfg.RestNonce == "" {
		t.Error("restNonce is empty, the nested config was not decoded")
	}
}

// TestTcbManhvaReaderAPIPages replays the real mangarama page and API: the
// chapter DOM has no page images at all (only the hidden chapter input), so
// before the fix FetchChapter returned zero pages and the CLI failed with
// "chapter download produced no usable pages".
func TestTcbManhvaReaderAPIPages(t *testing.T) {
	fixture := string(readMangaramaFixture(t, "mangarama-chapter-1.html"))
	var apiPayload struct {
		Pages []string `json:"pages"`
	}
	if err := json.Unmarshal(readMangaramaFixture(t, "mangarama-chapter-1-api.json"), &apiPayload); err != nil {
		t.Fatalf("parse api fixture: %s", err)
	}
	if len(apiPayload.Pages) != 3 {
		t.Fatalf("api fixture pages = %d, want 3", len(apiPayload.Pages))
	}
	apiBody := readMangaramaFixture(t, "mangarama-chapter-1-api.json")

	var srv *httptest.Server
	var pageHTML string
	var apiHits int
	var gotQuery url.Values
	var gotReferer, gotAccept, gotNonce string

	mux := http.NewServeMux()
	mux.HandleFunc("/manga/x/chapter-1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, pageHTML)
	})
	mux.HandleFunc("/wp-json/manhva-reader/v1/chapter", func(w http.ResponseWriter, r *http.Request) {
		apiHits++
		gotQuery = r.URL.Query()
		gotReferer = r.Header.Get("Referer")
		gotAccept = r.Header.Get("Accept")
		gotNonce = r.Header.Get("X-WP-Nonce")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(apiBody)
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()

	// Repoint the fixture's absolute endpoint at the test server. The JSON in
	// the page escapes slashes, so only the host part is replaced.
	pageHTML = strings.Replace(fixture, `https:\/\/mangarama.com.ua`, srv.URL, 1)
	chapterURL := srv.URL + "/manga/x/chapter-1/"

	g := &Grabber{URL: srv.URL + "/manga/x/", Settings: &Settings{}}
	tcb := NewTcb(g)
	chapter, err := tcb.FetchChapter(&TcbChapter{
		Chapter: Chapter{Title: "Розділ 1", Number: 1},
		URL:     chapterURL,
	})
	if err != nil {
		t.Fatalf("FetchChapter: %s", err)
	}
	if apiHits != 1 {
		t.Fatalf("api hits = %d, want 1", apiHits)
	}
	if len(chapter.Pages) != 3 {
		t.Fatalf("pages = %d, want 3", len(chapter.Pages))
	}
	if chapter.PagesCount != 3 {
		t.Errorf("PagesCount = %d, want 3", chapter.PagesCount)
	}
	for i, page := range chapter.Pages {
		if page.URL != apiPayload.Pages[i] {
			t.Errorf("page %d URL = %q, want %q", i+1, page.URL, apiPayload.Pages[i])
		}
		if page.Number != int64(i+1) {
			t.Errorf("page %d number = %d", i+1, page.Number)
		}
	}
	if gotQuery.Get("post") != "1161" || gotQuery.Get("chapter") != "chapter-1" {
		t.Errorf("api query = %v, want post=1161 chapter=chapter-1", gotQuery)
	}
	if gotQuery.Get("token") == "" {
		t.Error("api query carried no token")
	}
	if gotReferer != chapterURL {
		t.Errorf("api referer = %q, want %q", gotReferer, chapterURL)
	}
	if !strings.Contains(gotAccept, "application/json") {
		t.Errorf("api Accept = %q, want application/json", gotAccept)
	}
	if gotNonce == "" {
		t.Error("api request carried no X-WP-Nonce")
	}
}

// TestTcbReaderDOMStillUsedWithoutManhvaConfig pins the old Madara path: a
// chapter with real reading-content images and no reader config must keep
// using the DOM and must not call any JSON endpoint.
func TestTcbReaderDOMStillUsedWithoutManhvaConfig(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/y/chapter-1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div class="reading-content">
<img data-src="https://cdn.example/page-1.jpg">
<img data-src="https://cdn.example/page-2.jpg">
</div></body></html>`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/y/", Settings: &Settings{}}
	chapter, err := NewTcb(g).FetchChapter(&TcbChapter{
		Chapter: Chapter{Title: "Chapter 1", Number: 1},
		URL:     srv.URL + "/manga/y/chapter-1/",
	})
	if err != nil {
		t.Fatalf("FetchChapter: %s", err)
	}
	if len(chapter.Pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(chapter.Pages))
	}
	if chapter.Pages[0].URL != "https://cdn.example/page-1.jpg" || chapter.Pages[1].URL != "https://cdn.example/page-2.jpg" {
		t.Fatalf("DOM pages = %v", chapter.Pages)
	}
}

// TestTcbManhvaReaderAPIErrorFallsBackToDOM pins the second half of the fallback
// contract: when the reader endpoint answers with an error the chapter must
// still be downloadable through the Madara DOM path instead of failing, and the
// endpoint error must not echo the chapter token.
func TestTcbManhvaReaderAPIErrorFallsBackToDOM(t *testing.T) {
	const token = "v1.secrettoken.value"
	var pageHTML string

	mux := http.NewServeMux()
	mux.HandleFunc("/manga/z/chapter-1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, pageHTML)
	})
	mux.HandleFunc("/wp-json/manhva-reader/v1/chapter", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	// The DOM fallback follows each data-redirect URL as its own page and reads
	// the image out of div.reading-content, so the test server has to serve
	// both single-pager pages as HTML.
	for _, p := range []struct{ path, img string }{
		{"/p1", "https://cdn.example/a-1.jpg"},
		{"/p2", "https://cdn.example/a-2.jpg"},
	} {
		p := p
		mux.HandleFunc(p.path, func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, `<html><body><div class="reading-content"><img data-src="`+p.img+`"></div></body></html>`)
		})
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()

	pageHTML = `<html><body>
<script>window.MANHVA_READER_CONFIG = {"endpoint":"` + srv.URL + `/wp-json/manhva-reader/v1/chapter","postId":7,"chapterSlug":"chapter-1","token":"` + token + `"};</script>
<select id="single-pager">
<option data-redirect="` + srv.URL + `/p1">1</option>
<option data-redirect="` + srv.URL + `/p2">2</option>
</select>
</body></html>`

	chapterURL := srv.URL + "/manga/z/chapter-1/"
	g := &Grabber{URL: srv.URL + "/manga/z/", Settings: &Settings{}}
	tcb := NewTcb(g)

	// The endpoint error itself must be redacted before it is logged.
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(pageHTML))
	if err != nil {
		t.Fatalf("parse page: %s", err)
	}
	cfg, ok := manhvaReaderConfigFromDoc(doc)
	if !ok {
		t.Fatal("reader config not found in the test page")
	}
	if _, apiErr := tcb.manhvaReaderPages(cfg, chapterURL); apiErr == nil {
		t.Fatal("manhvaReaderPages = nil error, want the endpoint's 500")
	} else if strings.Contains(apiErr.Error(), token) {
		t.Fatalf("api error leaks the token: %s", apiErr)
	} else if !strings.Contains(apiErr.Error(), "REDACTED") {
		t.Fatalf("api error = %q, want the token redacted", apiErr)
	}

	chapter, err := tcb.FetchChapter(&TcbChapter{
		Chapter: Chapter{Title: "Chapter 1", Number: 1},
		URL:     chapterURL,
	})
	if err != nil {
		t.Fatalf("FetchChapter: %s", err)
	}
	if len(chapter.Pages) != 2 {
		t.Fatalf("pages = %d, want the 2 DOM pages", len(chapter.Pages))
	}
	if chapter.Pages[0].URL != "https://cdn.example/a-1.jpg" || chapter.Pages[1].URL != "https://cdn.example/a-2.jpg" {
		t.Fatalf("fallback pages = %v", chapter.Pages)
	}
}

// TestTcbFetchChapterRefusesMissingPages pins the fix for the page-swallow hole
// the MVP2 integrity review found: the reader listed two pages, one of them
// answers 500, and the old code returned a one-page chapter with success, so the
// archive silently lost a page. A chapter with a known missing page must fail
// instead, because nothing downstream can tell it apart from a short chapter.
func TestTcbFetchChapterRefusesMissingPages(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/z/chapter-1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `<html><body>
<select id="single-pager">
  <option data-redirect="http://`+r.Host+`/p1">1</option>
  <option data-redirect="http://`+r.Host+`/p2">2</option>
</select>
</body></html>`)
	})
	mux.HandleFunc("/p1", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div class="reading-content">
<img data-src="https://cdn.example/page-1.jpg">
</div></body></html>`)
	})
	mux.HandleFunc("/p2", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/z/", Settings: &Settings{}}
	pages, err := NewTcb(g).FetchChapter(&TcbChapter{
		Chapter: Chapter{Title: "Chapter 1", Number: 1},
		URL:     srv.URL + "/manga/z/chapter-1/",
	})
	if err == nil {
		t.Fatalf("FetchChapter returned %d page(s) and no error, want a missing-page error", len(pages.Pages))
	}
	if !strings.Contains(err.Error(), "1 of 2 reader page(s) could not be read") {
		t.Fatalf("error = %q, want it to name the lost page count", err)
	}
}

// TestTcbFetchChapterReadsEveryPage keeps the success path honest: when every
// reader page yields an image the chapter is returned with PagesCount equal to
// the number of pages actually read.
func TestTcbFetchChapterReadsEveryPage(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/w/chapter-1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `<html><body>
<select id="single-pager">
  <option data-redirect="http://`+r.Host+`/q1">1</option>
  <option data-redirect="http://`+r.Host+`/q2">2</option>
</select>
</body></html>`)
	})
	for i, name := range []string{"q1", "q2"} {
		page := i + 1
		mux.HandleFunc("/"+name, func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, `<html><body><div class="reading-content">
<img data-src="https://cdn.example/page-`+strconv.Itoa(page)+`.jpg">
</div></body></html>`)
		})
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/w/", Settings: &Settings{}}
	chapter, err := NewTcb(g).FetchChapter(&TcbChapter{
		Chapter: Chapter{Title: "Chapter 1", Number: 1},
		URL:     srv.URL + "/manga/w/chapter-1/",
	})
	if err != nil {
		t.Fatalf("FetchChapter: %s", err)
	}
	if len(chapter.Pages) != 2 || chapter.PagesCount != 2 {
		t.Fatalf("pages = %d, count = %d, want 2/2", len(chapter.Pages), chapter.PagesCount)
	}
}

// TestTcbFetchChapterRefusesUnparsedPager covers the MVP-2 audit finding: a
// multi-page chapter whose page selector exists but whose <option> list carries
// no data-redirect used to fall back to a single URL, so a 20-page chapter
// became a one-page archive with lostPages == 0.
func TestTcbFetchChapterRefusesUnparsedPager(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manga/series/chapter-1/":
			fmt.Fprint(w, `<html><body>
				<select id="single-pager"><option value="1">1</option></select>
				<div class="reading-content"><img data-src="/p/1.jpg"></div>
			</body></html>`)
		default:
			w.Header().Set("Content-Type", "image/jpeg")
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/series/", Settings: &Settings{}}
	site := NewTcb(g)
	ch := &TcbChapter{
		Chapter: Chapter{Title: "Series Chapter 1", Number: 1},
		URL:     srv.URL + "/manga/series/chapter-1/",
	}
	_, err := site.FetchChapter(ch)
	if err == nil {
		t.Fatal("FetchChapter accepted a chapter whose pager could not be parsed")
	}
	if !strings.Contains(err.Error(), "page selector but no page URL") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestManhvaReaderRefusesTruncatedPageList covers the second audit finding: the
// REST endpoint states pagination.total_pages, and a response shorter than that
// must not be archived as a complete chapter.
func TestManhvaReaderRefusesTruncatedPageList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wp-json/manhva-reader/v1/chapter" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"pages":["%s/p/1.webp","%s/p/2.webp"],"pagination":{"total_pages":5}}`,
				srvURL(r), srvURL(r))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/series/", Settings: &Settings{}}
	site := NewTcb(g)
	cfg := manhvaReaderConfig{
		Endpoint:    srv.URL + "/wp-json/manhva-reader/v1/chapter",
		PostID:      7,
		ChapterSlug: "chapter-1",
		Token:       "secret-token",
	}
	_, err := site.manhvaReaderPages(cfg, srv.URL+"/manga/series/chapter-1/")
	if err == nil {
		t.Fatal("manhvaReaderPages accepted a page list shorter than pagination.total_pages")
	}
	if !strings.Contains(err.Error(), "declares 5 page(s) but returned 2") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func srvURL(r *http.Request) string {
	return "http://" + r.Host
}
