// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

const (
	inmangaTestMid     = "d50934d1-0b30-4499-99f4-d0be440244e9"
	inmangaTestChapter = "a438c267-b282-4b27-a337-d6f21bbee1f9"
)

func inmangaFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "inmanga", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestInmangaTest(t *testing.T) {
	const uuid = "d50934d1-0b30-4499-99f4-d0be440244e9"
	cases := []struct {
		name string
		url  string
		want bool
	}{
		{"https", "https://inmanga.com/ver/manga/Solo-nosotras-dos/" + uuid, true},
		{"www", "https://www.inmanga.com/ver/manga/Solo-nosotras-dos/" + uuid, true},
		{"http", "http://inmanga.com/ver/manga/Solo-nosotras-dos/" + uuid, true},
		{"trailing-slash", "https://inmanga.com/ver/manga/Solo-nosotras-dos/" + uuid + "/", true},
		{"uppercase-uuid", "https://inmanga.com/ver/manga/Solo-nosotras-dos/" + strings.ToUpper(uuid), true},
		{"reader-url", "https://inmanga.com/ver/manga/Solo-nosotras-dos/1/" + uuid, false},
		{"missing-uuid", "https://inmanga.com/ver/manga/Solo-nosotras-dos", false},
		{"bare-root", "https://inmanga.com/", false},
		{"lookalike-host", "https://inmanga.com.evil.example/ver/manga/x/" + uuid, false},
		{"other-host", "https://notinmanga.com/ver/manga/x/" + uuid, false},
		{"non-uuid-id", "https://inmanga.com/ver/manga/x/not-a-uuid", false},
		{"third-segment-not-uuid", "https://inmanga.com/ver/manga/" + uuid + "/x", false},
		{"wrong-prefix", "https://inmanga.com/es/manga/x/" + uuid, false},
		{"no-scheme", "inmanga.com/ver/manga/x/" + uuid, false},
		{"other-scheme", "ftp://inmanga.com/ver/manga/x/" + uuid, false},
		{"garbage", "://", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			i := NewInmanga(&Grabber{URL: c.url})
			got, err := i.Test()
			if err != nil {
				t.Fatalf("Test() error = %v", err)
			}
			if got != c.want {
				t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
			}
		})
	}
}

func TestInmangaDecodeChapterFeed(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		feed, err := decodeInmangaChapterFeed(inmangaFixture(t, "chapters.json"))
		if err != nil {
			t.Fatalf("decodeInmangaChapterFeed() error = %v", err)
		}
		if !feed.Success || feed.Message != "OK" {
			t.Errorf("feed success/message = %v/%q, want true/OK", feed.Success, feed.Message)
		}
		if len(feed.Result) != 3 {
			t.Fatalf("got %d chapters, want 3", len(feed.Result))
		}
		// decode keeps the live (newest first) order; FetchChapters sorts.
		if feed.Result[0].Number != 3 || feed.Result[2].Number != 1 {
			t.Errorf("feed order = %v..%v, want 3..1", feed.Result[0].Number, feed.Result[2].Number)
		}
		if feed.Result[2].Id != "A438C267-B282-4B27-A337-D6F21BBEE1F9" {
			t.Errorf("chapter 1 identification = %q", feed.Result[2].Id)
		}
		if feed.Result[2].PagesCount != 32 || feed.Result[2].FriendlyChapterNumber != "01" {
			t.Errorf("chapter 1 pages/friendly = %v/%q", feed.Result[2].PagesCount, feed.Result[2].FriendlyChapterNumber)
		}
	})

	errorCases := []struct {
		name string
		body string
		want string
	}{
		{"success-false", `{"data":"{\"success\":false,\"message\":\"Manga not found\",\"result\":[]}"}`, "success=false"},
		{"empty-result", `{"data":"{\"success\":true,\"message\":\"OK\",\"result\":[]}"}`, "no chapters"},
		{"malformed-outer", `{not json`, "malformed outer"},
		{"malformed-inner", `{"data":"{not json"}`, "malformed inner"},
		{"missing-data", `{"data":""}`, "no data"},
	}
	for _, c := range errorCases {
		t.Run(c.name, func(t *testing.T) {
			_, err := decodeInmangaChapterFeed([]byte(c.body))
			if err == nil {
				t.Fatal("decodeInmangaChapterFeed() error = nil, want error")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %q, want it to contain %q", err, c.want)
			}
			if !strings.Contains(err.Error(), "/chapter/getall") {
				t.Errorf("error = %q, want it to name the endpoint", err)
			}
		})
	}
}

func TestInmangaNewChapter(t *testing.T) {
	cases := []struct {
		name string
		in   inmangaChapterFeedResult
		want string
	}{
		{"friendly", inmangaChapterFeedResult{Number: 3, FriendlyChapterNumber: "03"}, "Capítulo 03"},
		{"fallback", inmangaChapterFeedResult{Number: 12}, "Capítulo 0012"},
		{"blank-friendly", inmangaChapterFeedResult{Number: 7, FriendlyChapterNumber: "  "}, "Capítulo 0007"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := newInmangaChapter(c.in).Title
			if got != c.want {
				t.Errorf("title = %q, want %q", got, c.want)
			}
		})
	}
}

func TestInmangaParsePageList(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(inmangaFixture(t, "pages.html")))
	if err != nil {
		t.Fatalf("parse pages.html: %v", err)
	}

	// The live page renders 32 options twice (top and bottom navigation), plus
	// the chapter selector; only the first page selector may be read.
	if got := doc.Find("select.PageListClass option").Length(); got != 64 {
		t.Fatalf("fixture has %d PageListClass options, want 64", got)
	}
	if got := doc.Find("select.ChapterListClass option").Length(); got != 3 {
		t.Fatalf("fixture has %d ChapterListClass options, want 3", got)
	}

	options, err := parseInmangaPageList(doc)
	if err != nil {
		t.Fatalf("parseInmangaPageList() error = %v", err)
	}
	if len(options) != 32 {
		t.Fatalf("got %d pages, want 32", len(options))
	}

	seen := make(map[string]bool, len(options))
	for i, opt := range options {
		if seen[opt.id] {
			t.Errorf("page %d is a duplicate (%s)", i+1, opt.id)
		}
		seen[opt.id] = true
		if opt.number != int64(i+1) {
			t.Errorf("page %d number = %d, want %d", i+1, opt.number, i+1)
		}
	}
	if options[0].id != "66d7eb4c-aa6b-4e0e-bb7e-58ae66897323" {
		t.Errorf("first page = %s", options[0].id)
	}
	if options[31].id != "f83babe4-5504-40a1-976d-40590b02f988" {
		t.Errorf("last page = %s", options[31].id)
	}
}

func TestInmangaParsePageListDedupes(t *testing.T) {
	const page = `<html><body><select class="PageListClass">
<option value="66d7eb4c-aa6b-4e0e-bb7e-58ae66897323">1</option>
<option value="f760ba09-9ee5-4c13-a3bb-9ac30bb2595e">2</option>
<option value="66D7EB4C-AA6B-4E0E-BB7E-58AE66897323">99</option>
<option value="">3</option>
<option value="c422972a-3a9b-4b07-9ec7-1ae34a051f36">4</option>
</select></body></html>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		t.Fatalf("parse page: %v", err)
	}
	options, err := parseInmangaPageList(doc)
	if err != nil {
		t.Fatalf("parseInmangaPageList() error = %v", err)
	}
	if len(options) != 3 {
		t.Fatalf("got %d pages, want 3 (duplicates collapsed, empty skipped)", len(options))
	}
	wantIDs := []string{
		"66d7eb4c-aa6b-4e0e-bb7e-58ae66897323",
		"f760ba09-9ee5-4c13-a3bb-9ac30bb2595e",
		"c422972a-3a9b-4b07-9ec7-1ae34a051f36",
	}
	wantNumbers := []int64{1, 2, 4}
	for i := range wantIDs {
		if options[i].id != wantIDs[i] {
			t.Errorf("page %d id = %s, want %s", i+1, options[i].id, wantIDs[i])
		}
		if options[i].number != wantNumbers[i] {
			t.Errorf("page %d number = %d, want %d", i+1, options[i].number, wantNumbers[i])
		}
	}

	bad := `<html><body><select class="PageListClass"><option value="../not-a-uuid">1</option></select></body></html>`
	doc, err = goquery.NewDocumentFromReader(strings.NewReader(bad))
	if err != nil {
		t.Fatalf("parse bad page: %v", err)
	}
	if _, err := parseInmangaPageList(doc); err == nil || !strings.Contains(err.Error(), "non-UUID") {
		t.Fatalf("parseInmangaPageList() error = %v, want a non-UUID error", err)
	}
}

func TestInmangaPageURL(t *testing.T) {
	const page = "66d7eb4c-aa6b-4e0e-bb7e-58ae66897323"
	want := "https://cdn1.intomanga.com/i/m/" + inmangaTestMid + "/c/" + inmangaTestChapter + "/o/" + page + ".jpg"

	// Uppercase identifiers must still produce the lowercase CDN URL.
	got := buildInmangaPageURL(inmangaCDNBase,
		strings.ToUpper(inmangaTestMid),
		strings.ToUpper(inmangaTestChapter),
		strings.ToUpper(page))
	if got != want {
		t.Errorf("buildInmangaPageURL() = %q, want %q", got, want)
	}

	// The reader page carries the authoritative template in its inline pu var.
	reader := string(inmangaFixture(t, "reader.html"))
	m := regexp.MustCompile(`var pu = '([^']+)';`).FindStringSubmatch(reader)
	if m == nil {
		t.Fatal("reader.html has no var pu template")
	}
	if fromReader := strings.Replace(m[1], "identification", page, 1); fromReader != want {
		t.Errorf("reader.html template = %q, want %q", fromReader, want)
	}
}

func TestInmangaFetchTitle(t *testing.T) {
	body := inmangaFixture(t, "series.html")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ver/manga/Solo-nosotras-dos/"+inmangaTestMid {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	i := NewInmanga(&Grabber{URL: srv.URL + "/ver/manga/Solo-nosotras-dos/" + inmangaTestMid})
	title, err := i.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle() error = %v", err)
	}
	if title != "Solo nosotras dos" {
		t.Errorf("title = %q, want %q", title, "Solo nosotras dos")
	}
}

func TestInmangaFetchChapters(t *testing.T) {
	body := inmangaFixture(t, "chapters.json")
	var gotMid string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chapter/getall" {
			http.NotFound(w, r)
			return
		}
		gotMid = r.URL.Query().Get("mangaIdentification")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	i := NewInmanga(&Grabber{URL: srv.URL + "/ver/manga/Solo-nosotras-dos/" + strings.ToUpper(inmangaTestMid)})
	i.baseURL = srv.URL

	chapters, errs := i.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors = %v", errs)
	}
	if gotMid != inmangaTestMid {
		t.Errorf("requested mangaIdentification = %q, want %q", gotMid, inmangaTestMid)
	}
	if len(chapters) != 3 {
		t.Fatalf("got %d chapters, want 3", len(chapters))
	}

	want := []struct {
		number float64
		title  string
		pages  int64
		id     string
	}{
		{1, "Capítulo 01", 32, "A438C267-B282-4B27-A337-D6F21BBEE1F9"},
		{2, "Capítulo 02", 26, "B2F7E028-F211-44D6-9DA1-BC6F5A02954A"},
		{3, "Capítulo 03", 17, "EC51D47E-2A53-4611-A33F-5F34D6FDC4B1"},
	}
	for idx, w := range want {
		ic, ok := chapters[idx].(*InmangaChapter)
		if !ok {
			t.Fatalf("chapter %d is %T, want *InmangaChapter", idx, chapters[idx])
		}
		if ic.Number != w.number || ic.Title != w.title || ic.PagesCount != w.pages || ic.Id != w.id {
			t.Errorf("chapter %d = {number:%v title:%q pages:%d id:%q}, want {number:%v title:%q pages:%d id:%q}",
				idx, ic.Number, ic.Title, ic.PagesCount, ic.Id, w.number, w.title, w.pages, w.id)
		}
	}
}

func TestInmangaFetchChapter(t *testing.T) {
	body := inmangaFixture(t, "pages.html")
	var gotChapter string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chapter/chapterIndexControls" {
			http.NotFound(w, r)
			return
		}
		gotChapter = r.URL.Query().Get("identification")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	i := NewInmanga(&Grabber{URL: srv.URL + "/ver/manga/Solo-nosotras-dos/" + inmangaTestMid})
	i.baseURL = srv.URL

	chap := &InmangaChapter{
		Chapter: Chapter{Title: "Capítulo 01", Number: 1, PagesCount: 999},
		Id:      strings.ToUpper(inmangaTestChapter),
	}
	chapter, err := i.FetchChapter(chap)
	if err != nil {
		t.Fatalf("FetchChapter() error = %v", err)
	}
	if gotChapter != inmangaTestChapter {
		t.Errorf("requested identification = %q, want %q (lower-case)", gotChapter, inmangaTestChapter)
	}
	if chapter.Title != "Capítulo 01" || chapter.Number != 1 || chapter.Language != "es" {
		t.Errorf("chapter = {title:%q number:%v language:%q}", chapter.Title, chapter.Number, chapter.Language)
	}
	if chapter.PagesCount != 32 || len(chapter.Pages) != 32 {
		t.Fatalf("chapter pages = %d/%d, want 32/32", chapter.PagesCount, len(chapter.Pages))
	}

	wantFirst := "https://cdn1.intomanga.com/i/m/" + inmangaTestMid + "/c/" + inmangaTestChapter + "/o/66d7eb4c-aa6b-4e0e-bb7e-58ae66897323.jpg"
	if chapter.Pages[0].Number != 1 || chapter.Pages[0].URL != wantFirst {
		t.Errorf("page 1 = {%d %q}, want {1 %q}", chapter.Pages[0].Number, chapter.Pages[0].URL, wantFirst)
	}
	seen := map[string]bool{}
	for idx, page := range chapter.Pages {
		if page.Number != int64(idx+1) {
			t.Errorf("page %d number = %d, want %d", idx+1, page.Number, idx+1)
		}
		if !strings.HasPrefix(page.URL, inmangaCDNBase+"/i/m/"+inmangaTestMid+"/c/"+inmangaTestChapter+"/o/") {
			t.Errorf("page %d URL = %q", idx+1, page.URL)
		}
		if seen[page.URL] {
			t.Errorf("page %d duplicates URL %q", idx+1, page.URL)
		}
		seen[page.URL] = true
	}
	if !strings.HasSuffix(chapter.Pages[31].URL, "/f83babe4-5504-40a1-976d-40590b02f988.jpg") {
		t.Errorf("page 32 URL = %q", chapter.Pages[31].URL)
	}
}

func TestInmangaFetchChapterEmptyPageList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><body><select class="PageListClass"></select></body></html>`))
	}))
	defer srv.Close()

	i := NewInmanga(&Grabber{URL: srv.URL + "/ver/manga/Solo-nosotras-dos/" + inmangaTestMid})
	i.baseURL = srv.URL

	chap := &InmangaChapter{
		Chapter: Chapter{Title: "Capítulo 01", Number: 1},
		Id:      inmangaTestChapter,
	}
	_, err := i.FetchChapter(chap)
	if err == nil {
		t.Fatal("FetchChapter() error = nil, want an empty page list error")
	}
	if !strings.Contains(err.Error(), "no page list") || !strings.Contains(err.Error(), "/chapter/chapterIndexControls") {
		t.Errorf("error = %q, want endpoint and empty page list", err)
	}
}

func TestInmangaFetchChaptersHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	i := NewInmanga(&Grabber{URL: srv.URL + "/ver/manga/Solo-nosotras-dos/" + inmangaTestMid})
	i.baseURL = srv.URL

	chapters, errs := i.FetchChapters()
	if len(errs) == 0 {
		t.Fatal("FetchChapters() error = nil, want an HTTP error")
	}
	if chapters != nil {
		t.Errorf("FetchChapters() returned %d chapters alongside the error", len(chapters))
	}
	msg := fmt.Sprint(errs)
	if !strings.Contains(msg, "500") || !strings.Contains(msg, "/chapter/getall") {
		t.Errorf("error = %q, want status 500 and the endpoint", msg)
	}
}
