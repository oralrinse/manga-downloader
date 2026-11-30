// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// QA-owned acceptance tests for the inmanga.com adapter.
//
// These are independent of grabber/inmanga_test.go (implementer-owned): they
// assert the contract from docs/site-integration/squads/inmanga.com/site-spec.md
// §4/§5 and add adversarial cases the spec asks QA to own. Everything here runs
// against httptest servers through the adapter's baseURL/cdnBase overrides; no
// test performs live network I/O.

package grabber

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

const (
	qaInmangaSeriesURL = "https://inmanga.com/ver/manga/Solo-nosotras-dos/d50934d1-0b30-4499-99f4-d0be440244e9"
	qaInmangaMangaUUID = "d50934d1-0b30-4499-99f4-d0be440244e9"
	qaInmangaChapterID = "a438c267-b282-4b27-a337-d6f21bbee1f9"
	qaInmangaCDNBase   = "https://cdn1.intomanga.com"
)

// qaInmangaWithServer returns an Inmanga whose site base points at an httptest
// server and whose CDN base stays at the documented production host. It is
// deliberately built through the public constructor and the spec's overridable
// fields only.
func qaInmangaWithServer(t *testing.T, handler http.HandlerFunc) *Inmanga {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	i := NewInmanga(&Grabber{
		URL:      qaInmangaSeriesURL,
		Settings: &Settings{Language: "es"},
	})
	i.baseURL = srv.URL
	i.cdnBase = qaInmangaCDNBase

	return i
}

// qaInmangaChapter builds a chapter handle without going through FetchChapters
// (whose feed decoding is covered separately).
func qaInmangaChapter(number float64, title, id string) *InmangaChapter {
	return &InmangaChapter{
		Chapter: Chapter{Number: number, Title: title},
		Id:      id,
	}
}

// Test uses no network; it must accept only the canonical series URL shape.
func TestInmangaQATestURLPolicy(t *testing.T) {
	cases := []struct {
		name string
		url  string
		want bool
	}{
		{"series url", qaInmangaSeriesURL, true},
		{"www host + http + trailing slash", "http://www.inmanga.com/ver/manga/Solo-nosotras-dos/" + qaInmangaMangaUUID + "/", true},
		{"site root", "https://inmanga.com/", false},
		{"site root no slash", "https://inmanga.com", false},
		{"reader url", "https://inmanga.com/ver/manga/Solo-nosotras-dos/1/" + qaInmangaChapterID, false},
		{"lookalike host", "https://evil-inmanga.com/ver/manga/x/" + qaInmangaMangaUUID, false},
		{"prefix-but-not-subdomain", "https://notinmanga.com/ver/manga/x/" + qaInmangaMangaUUID, false},
		{"four path segments", "https://inmanga.com/ver/manga/x/y/" + qaInmangaMangaUUID, false},
		{"non-uuid identifier", "https://inmanga.com/ver/manga/x/1234", false},
		{"empty", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			i := NewInmanga(&Grabber{URL: tc.url})
			got, err := i.Test()
			if err != nil {
				t.Fatalf("Test(%q) returned error: %v", tc.url, err)
			}
			if got != tc.want {
				t.Fatalf("Test(%q) = %v, want %v", tc.url, got, tc.want)
			}
		})
	}
}

// A 200 response whose inner payload reports success=false, or an empty result
// list, must be an error rather than "0 chapters, nothing to do".
func TestInmangaQADecodeFeedRejectsFailureShapes(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"success false", `{"data":"{\"message\":\"\",\"success\":false,\"result\":[],\"statusCode\":200}"}`},
		{"empty result", `{"data":"{\"message\":\"OK\",\"success\":true,\"result\":[]}"}`},
		{"missing data", `{"data":""}`},
		{"malformed outer", `{"data":`},
		{"malformed inner", `{"data":"{\"result\":"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			feed, err := decodeInmangaChapterFeed([]byte(tc.body))
			if err == nil {
				t.Fatalf("decodeInmangaChapterFeed accepted %q: %+v", tc.body, feed)
			}
			if !strings.Contains(err.Error(), "inmanga:") {
				t.Fatalf("error %q does not name the adapter", err)
			}
		})
	}
}

// The live feed arrives in descending order (3,2,1); FetchChapters must return
// ascending numbers and carry the friendly chapter number into the title.
func TestInmangaQAFetchChaptersSortsAndTitles(t *testing.T) {
	inner := `{"message":"OK","success":true,"result":[` +
		`{"PagesCount":17,"Number":3.0,"Identification":"EC51D47E-2A53-4611-A33F-5F34D6FDC4B1","FriendlyChapterNumber":"03"},` +
		`{"PagesCount":26,"Number":2.0,"Identification":"B2F7E028-F211-44D6-9DA1-BC6F5A02954A","FriendlyChapterNumber":"02"},` +
		`{"PagesCount":32,"Number":1.0,"Identification":"A438C267-B282-4B27-A337-D6F21BBEE1F9","FriendlyChapterNumber":"01"}]}`
	// Wrap the payload exactly like the live double-encoded response: the inner
	// JSON is a string field of the outer object.
	feed := `{"data":` + strconv.Quote(inner) + `}`

	var gotPath, gotQuery string
	i := qaInmangaWithServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.Query().Get("mangaIdentification")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(feed))
	})

	chapters, errs := i.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 3 {
		t.Fatalf("got %d chapters, want 3", len(chapters))
	}
	if gotPath != "/chapter/getall" {
		t.Fatalf("feed request path = %q, want /chapter/getall", gotPath)
	}
	if gotQuery != qaInmangaMangaUUID {
		t.Fatalf("feed mangaIdentification = %q, want %q", gotQuery, qaInmangaMangaUUID)
	}

	wantNumbers := []float64{1, 2, 3}
	wantTitles := []string{"Capítulo 01", "Capítulo 02", "Capítulo 03"}
	for idx, chap := range chapters {
		if chap.GetNumber() != wantNumbers[idx] {
			t.Errorf("chapter[%d].Number = %v, want %v (feed order must be sorted)", idx, chap.GetNumber(), wantNumbers[idx])
		}
		if chap.GetTitle() != wantTitles[idx] {
			t.Errorf("chapter[%d].Title = %q, want %q", idx, chap.GetTitle(), wantTitles[idx])
		}
	}
}

// A failed feed must surface as an error from FetchChapters, not as an empty
// Filterables slice that the CLI would print as "nothing to download".
func TestInmangaQAFetchChaptersFailedFeedIsError(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"success false", `{"data":"{\"message\":\"El manga con identificación: x no existe\",\"success\":false,\"result\":[]}"}`},
		{"empty result", `{"data":"{\"message\":\"OK\",\"success\":true,\"result\":[]}"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			i := qaInmangaWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(tc.body))
			})
			chapters, errs := i.FetchChapters()
			if len(errs) == 0 {
				t.Fatalf("FetchChapters returned %d chapters and no error for a failed feed", len(chapters))
			}
			if len(chapters) != 0 {
				t.Fatalf("FetchChapters returned %d chapters alongside errors", len(chapters))
			}
		})
	}
}

// controlPage builds a chapterIndexControls-shaped document. pageSelects are
// rendered twice by the live site; chapterOptions must never be mistaken for
// pages.
func qaInmangaControlPage(pageSelects []string, chapterOptions int) string {
	var b strings.Builder
	b.WriteString(`<html><body>`)
	b.WriteString(`<input type="hidden" id="ChapterIdentification" value="` + qaInmangaChapterID + `">`)
	b.WriteString(`<input type="hidden" id="MangaIdentification" value="` + qaInmangaMangaUUID + `">`)
	b.WriteString(`<select class="ChapterListClass">`)
	for n := 1; n <= chapterOptions; n++ {
		b.WriteString(`<option value="0000000` + string(rune('0'+n)) + `-0000-0000-0000-000000000000">` + string(rune('0'+n)) + `</option>`)
	}
	b.WriteString(`</select>`)
	for _, sel := range pageSelects {
		b.WriteString(`<select class="PageListClass">` + sel + `</select>`)
	}
	b.WriteString(`</body></html>`)
	return b.String()
}

// Zero page options must be an error: PagesCount would otherwise be 0 and the
// CBZ would be packed empty (a silent success).
func TestInmangaQAFetchChapterZeroPageOptionsIsError(t *testing.T) {
	html := qaInmangaControlPage([]string{"", ""}, 3)

	i := qaInmangaWithServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chapter/chapterIndexControls" {
			t.Errorf("unexpected request path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(html))
	})

	chap, err := i.FetchChapter(qaInmangaChapter(1, "Capítulo 01", qaInmangaChapterID))
	if err == nil {
		t.Fatalf("FetchChapter accepted a page list with 0 options: %+v", chap)
	}
	if !strings.Contains(strings.ToLower(err.Error()), "no page list") {
		t.Fatalf("error %q does not explain the empty page list", err)
	}
}

// Page options are deduplicated (the select is rendered twice) and every URL
// must be the CDN form from spec §2, lower-cased, not the legacy pack-yak host.
func TestInmangaQAFetchChapterBuildsCDNURLs(t *testing.T) {
	// Upper case on the first (authoritative) select, lower case on the
	// duplicate, to exercise case-insensitive de-duplication as well.
	sel1 := `<option value="66D7EB4C-AA6B-4E0E-BB7E-58AE66897323">1</option>` +
		`<option value="9F1E7D22-1111-4222-8333-444455556666">2</option>`
	sel2 := `<option value="66d7eb4c-aa6b-4e0e-bb7e-58ae66897323">1</option>` +
		`<option value="9f1e7d22-1111-4222-8333-444455556666">2</option>`
	html := qaInmangaControlPage([]string{sel1, sel2}, 3)

	var gotPath, gotQuery string
	i := qaInmangaWithServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.Query().Get("identification")
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(html))
	})

	chap, err := i.FetchChapter(qaInmangaChapter(1, "Capítulo 01", strings.ToUpper(qaInmangaChapterID)))
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if gotPath != "/chapter/chapterIndexControls" {
		t.Errorf("controls request path = %q, want /chapter/chapterIndexControls", gotPath)
	}
	if gotQuery != qaInmangaChapterID {
		t.Errorf("controls identification = %q, want lower-case %q", gotQuery, qaInmangaChapterID)
	}
	if len(chap.Pages) != 2 || chap.PagesCount != 2 {
		t.Fatalf("got %d pages (PagesCount %d), want 2", len(chap.Pages), chap.PagesCount)
	}

	want := []string{
		qaInmangaCDNBase + "/i/m/" + qaInmangaMangaUUID + "/c/" + qaInmangaChapterID + "/o/66d7eb4c-aa6b-4e0e-bb7e-58ae66897323.jpg",
		qaInmangaCDNBase + "/i/m/" + qaInmangaMangaUUID + "/c/" + qaInmangaChapterID + "/o/9f1e7d22-1111-4222-8333-444455556666.jpg",
	}
	for idx, page := range chap.Pages {
		if page.Number != int64(idx+1) {
			t.Errorf("page[%d].Number = %d, want %d (1-based)", idx, page.Number, idx+1)
		}
		if page.URL != want[idx] {
			t.Errorf("page[%d].URL = %q, want %q", idx, page.URL, want[idx])
		}
		if strings.Contains(page.URL, "pack-yak") {
			t.Errorf("page[%d].URL still points at the dead pack-yak host: %q", idx, page.URL)
		}
	}
}
