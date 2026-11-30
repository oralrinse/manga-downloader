// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// QA-owned acceptance tests for the roliascan.com adapter (T-ROL-QA).
//
// These are independent of grabber/roliascan_test.go (implementer-owned) and
// assert only the frozen contract in
// docs/site-integration/squads/roliascan.com/site-spec.md §4/§5:
//   D1 placeholder titles ("N/A", "-", "—", "–", empty, case/space variants)
//      must become "Chapter <n>"; real titles keep the form "Chapter <n>: <t>".
//   D2 an unparsable chapter number must not be dropped silently.
//   D3 duplicate chapter numbers are collapsed to the first occurrence.
//   D4 an empty images[] is a typed error, never a 0-page success.
//   D5 a text (Novel) chapter is rejected before any download work.
//
// Everything runs against httptest servers serving the real JSON responses in
// testdata/roliascan/ (see MANIFEST.json for URL/time/sha256/provenance); no
// test performs live network I/O. The fixtures are QA-owned; the production
// and implementer-test files are not touched.

package grabber

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const qaRoliFixtureDir = "testdata/roliascan"

// qaRoliFixture reads a QA fixture and fails the test if it is missing.
func qaRoliFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(qaRoliFixtureDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return body
}

// qaRoliServer is the fixture server plus a log of the offsets FetchChapters
// asked for, so a test can prove pagination terminated instead of looping.
type qaRoliServer struct {
	*httptest.Server
	mu                 sync.Mutex
	chapterOffsets     []string
	chapterPageFetches int
}

// offsets returns the offsets seen so far, in request order.
func (s *qaRoliServer) offsets() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.chapterOffsets...)
}

// qaRoliNewServer serves the series page plus the two JSON endpoints the
// adapter uses, so FetchChapters/FetchChapter exercise the real request path
// without touching roliascan.com. chaptersJSON and contentJSON are raw fixture
// bytes.
//
// Pagination contract: the captured One Piece page really has has_more=true,
// so the first offset=0 response is the fixture verbatim, while any later
// offset gets an empty terminal page (has_more=false). That mirrors the real
// site's paging and keeps a client that paginates from refetching page 1
// forever (which would hang the suite instead of failing a test).
func qaRoliNewServer(t *testing.T, chaptersJSON, contentJSON []byte) *qaRoliServer {
	t.Helper()
	qs := &qaRoliServer{}
	qs.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manga/qa/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><body data-manga-id="402551"><h1>QA Manga</h1></body></html>`))
		case "/auth/manga-chapters":
			offset := r.URL.Query().Get("offset")
			qs.mu.Lock()
			qs.chapterOffsets = append(qs.chapterOffsets, offset)
			qs.chapterPageFetches++
			qs.mu.Unlock()
			if got := r.URL.Query().Get("limit"); got != "500" {
				t.Errorf("chapters limit = %q, want 500 (server hard cap)", got)
			}
			if got := r.URL.Query().Get("order"); got != "DESC" {
				t.Errorf("chapters order = %q, want DESC", got)
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			if offset != "" && offset != "0" {
				// Terminal page: two rows that repeat chapter numbers already
				// seen on page 1 (a scanlator re-upload would look like this).
				// It exercises cross-page dedupe and gives FetchChapters a
				// non-empty page with has_more=false, so pagination ends after
				// exactly two requests instead of refetching page 1 forever.
				_, _ = w.Write([]byte(`{"success":true,"chapters":[` +
					`{"id":"385252","chapter":"1199","title":"N/A","language":"en","chapter_type":"media","url":"https://roliascan.com/manga/one-piece/chapter-1199/"},` +
					`{"id":"361899","chapter":"1198","title":"N/A","language":"en","chapter_type":"media","url":"https://roliascan.com/manga/one-piece/chapter-1198/"}` +
					`],"total":1208,"offset":500,"limit":500,"has_more":false}`))
				return
			}
			_, _ = w.Write(chaptersJSON)
		case "/auth/chapter-content":
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write(contentJSON)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(qs.Server.Close)
	return qs
}

// qaRoliNew builds the adapter through its public constructor with the series
// URL pointing at the fixture server (BaseUrl() therefore resolves to it).
func qaRoliNew(srv *qaRoliServer) *Roliascan {
	return NewRoliascan(&Grabber{
		URL:      srv.URL + "/manga/qa/",
		Settings: &Settings{Language: "en"},
	})
}

// qaRoliFetchChapters runs FetchChapters and fails on any error, so each test
// can focus on the returned chapters.
func qaRoliFetchChapters(t *testing.T, r *Roliascan) Filterables {
	t.Helper()
	chapters, errs := r.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters returned errors: %v", errs)
	}
	return chapters
}

// qaRoliChapter returns a chapter handle without going through FetchChapters.
func qaRoliChapter(number float64, title, id string) *RoliascanChapter {
	return &RoliascanChapter{
		Chapter: Chapter{Number: number, Title: title, Language: "en"},
		Id:      id,
	}
}

// rawChapter is the subset of the wire shape the assertions need to rebuild the
// expected feed order independently of production code.
type rawChapter struct {
	Id      string `json:"id"`
	Chapter string `json:"chapter"`
	Title   string `json:"title"`
}

// TestRoliascanQARealChapterFeedTitles covers the real /auth/manga-chapters
// response of the acceptance series: every title is the server-side literal
// "N/A", so D1 must turn every one of them into "Chapter <n>" - and the source
// keeps a tiny real-title feed in the One Piece fixture (see below).
func TestRoliascanQARealChapterFeedTitles(t *testing.T) {
	feedBytes := qaRoliFixture(t, "manga-chapters-402551.json")
	var raw struct {
		Chapters []rawChapter `json:"chapters"`
	}
	if err := json.Unmarshal(feedBytes, &raw); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if len(raw.Chapters) == 0 {
		t.Fatal("fixture has no chapters")
	}

	srv := qaRoliNewServer(t, feedBytes, nil)
	chapters := qaRoliFetchChapters(t, qaRoliNew(srv))

	if len(chapters) != len(raw.Chapters) {
		t.Fatalf("got %d chapters, want %d (fixture)", len(chapters), len(raw.Chapters))
	}
	for i, want := range raw.Chapters {
		got := chapters[i]
		if got.GetNumber() != mustFloat(t, want.Chapter) {
			t.Errorf("chapter[%d] number = %v, want %s", i, got.GetNumber(), want.Chapter)
		}
		if strings.Contains(strings.ToUpper(got.GetTitle()), "N/A") {
			t.Errorf("chapter[%d] title still leaks the N/A placeholder: %q", i, got.GetTitle())
		}
		wantTitle := "Chapter " + want.Chapter
		if got.GetTitle() != wantTitle {
			t.Errorf("chapter[%d] title = %q, want %q", i, got.GetTitle(), wantTitle)
		}
	}
}

// TestRoliascanQAOnePieceDedupesAndKeepsRealTitles covers the real One Piece
// first page: 500 rows, 219 literal "N/A", two duplicated numbers (1198, 1199)
// and 281 real titles. D1/D3 require 498 rows, N/A normalized and the first
// occurrence of each duplicated number retained, in feed order.
func TestRoliascanQAOnePieceDedupesAndKeepsRealTitles(t *testing.T) {
	feedBytes := qaRoliFixture(t, "manga-chapters-10724-p1.json")
	var raw struct {
		Chapters []rawChapter `json:"chapters"`
	}
	if err := json.Unmarshal(feedBytes, &raw); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}

	// Independent expectation: first occurrence per numeric chapter value.
	var wantIDs []string
	var wantTitles []string
	seen := map[string]bool{}
	for _, c := range raw.Chapters {
		num := mustFloat(t, c.Chapter)
		key := strconv.FormatFloat(num, 'f', -1, 64)
		if seen[key] {
			continue
		}
		seen[key] = true
		wantIDs = append(wantIDs, c.Id)
		title := strings.TrimSpace(c.Title)
		if title == "" || strings.EqualFold(title, "N/A") || title == "-" || title == "—" || title == "–" {
			wantTitles = append(wantTitles, "Chapter "+key)
		} else {
			wantTitles = append(wantTitles, "Chapter "+key+": "+title)
		}
	}
	if len(wantIDs) != 498 {
		t.Fatalf("fixture sanity: expected 498 unique chapters, got %d", len(wantIDs))
	}

	srv := qaRoliNewServer(t, feedBytes, nil)
	chapters := qaRoliFetchChapters(t, qaRoliNew(srv))

	// The captured page has has_more=true; pagination must terminate on the
	// non-empty terminal page, not refetch page 1 forever. Exactly two page
	// requests (offset 0 then 500) is the expected shape.
	if got := srv.offsets(); len(got) != 2 || got[0] != "0" || got[1] != "500" {
		t.Fatalf("chapter page offsets = %v, want [0 500] (pagination must stop after the terminal page)", got)
	}

	if len(chapters) != len(wantIDs) {
		t.Fatalf("got %d chapters after dedupe, want %d", len(chapters), len(wantIDs))
	}
	for i := range wantIDs {
		got := chapters[i]
		if got.GetTitle() != wantTitles[i] {
			t.Errorf("chapter[%d] (%s) title = %q, want %q", i, wantIDs[i], got.GetTitle(), wantTitles[i])
		}
		rc, ok := got.(*RoliascanChapter)
		if !ok {
			t.Fatalf("chapter[%d] has type %T, want *RoliascanChapter", i, got)
		}
		if rc.Id != wantIDs[i] {
			t.Errorf("chapter[%d] id = %q, want first occurrence %q", i, rc.Id, wantIDs[i])
		}
	}

	// Spot-check the two duplicated numbers: the first feed row wins.
	for _, tc := range []struct {
		number int
		id     string
		title  string
	}{
		{1199, "385252", "Chapter 1199"},
		{1198, "361899", "Chapter 1198"},
	} {
		found := false
		for _, ch := range chapters {
			if ch.GetNumber() == float64(tc.number) {
				found = true
				if ch.GetTitle() != tc.title {
					t.Errorf("chapter %d title = %q, want %q", tc.number, ch.GetTitle(), tc.title)
				}
				if ch.(*RoliascanChapter).Id != tc.id {
					t.Errorf("chapter %d id = %q, want %q", tc.number, ch.(*RoliascanChapter).Id, tc.id)
				}
			}
		}
		if !found {
			t.Errorf("chapter %d missing from deduped feed", tc.number)
		}
	}

	// A named chapter from the same real feed must keep its subtitle.
	for _, ch := range chapters {
		if ch.GetNumber() == 1182 {
			if got, want := ch.GetTitle(), "Chapter 1182: Zaza"; got != want {
				t.Errorf("named chapter title = %q, want %q", got, want)
			}
		}
	}
}

// TestRoliascanQAPlaceholderSet exercises the full D1 placeholder set from
// spec §4 (empty, "N/A" in any case, "-", "—", "–", surrounding spaces) plus a
// real title and a duplicated number, using a fixture derived from the live
// wire shape (the site itself only ever emits literal "N/A").
func TestRoliascanQAPlaceholderSet(t *testing.T) {
	feedBytes := qaRoliFixture(t, "manga-chapters-placeholders.json")
	srv := qaRoliNewServer(t, feedBytes, nil)
	chapters := qaRoliFetchChapters(t, qaRoliNew(srv))

	want := []struct {
		number float64
		title  string
		id     string
	}{
		{9, "Chapter 9", "9001"},
		{8, "Chapter 8", "9002"},
		{7, "Chapter 7", "9003"}, // duplicate row 9004 must be dropped
		{6, "Chapter 6", "9005"},
		{5, "Chapter 5", "9006"},
		{4, "Chapter 4", "9007"},
		{3, "Chapter 3", "9008"},
		{2, "Chapter 2: The Real Title", "9009"},
		{1.5, "Chapter 1.5", "9010"},
		{0, "Chapter 0", "9011"},
	}
	if len(chapters) != len(want) {
		t.Fatalf("got %d chapters, want %d (duplicate chapter 7 collapsed)", len(chapters), len(want))
	}
	for i, w := range want {
		got := chapters[i]
		if got.GetNumber() != w.number {
			t.Errorf("chapter[%d] number = %v, want %v", i, got.GetNumber(), w.number)
		}
		if got.GetTitle() != w.title {
			t.Errorf("chapter[%d] title = %q, want %q", i, got.GetTitle(), w.title)
		}
		if rc := got.(*RoliascanChapter); rc.Id != w.id {
			t.Errorf("chapter[%d] id = %q, want %q (first occurrence)", i, rc.Id, w.id)
		}
	}
	for i, ch := range chapters {
		title := ch.GetTitle()
		if strings.Contains(strings.ToUpper(title), "N/A") {
			t.Errorf("chapter[%d] title = %q still contains the placeholder", i, title)
		}
		if strings.HasSuffix(title, ": -") || strings.HasSuffix(title, ": —") || strings.HasSuffix(title, ": –") {
			t.Errorf("chapter[%d] title = %q kept a placeholder dash", i, title)
		}
	}
}

// TestRoliascanQAParseFailureIsNotSilent covers D2: an unparsable chapter
// number ("番外") must surface as an error, not as a silently shorter list.
func TestRoliascanQAParseFailureIsNotSilent(t *testing.T) {
	feedBytes := qaRoliFixture(t, "manga-chapters-bad-number.json")
	srv := qaRoliNewServer(t, feedBytes, nil)

	chapters, errs := qaRoliNew(srv).FetchChapters()
	if len(errs) == 0 {
		t.Fatalf("FetchChapters swallowed an unparsable chapter number: returned %d chapters with no error", len(chapters))
	}
	msg := ""
	for _, err := range errs {
		msg += err.Error() + "\n"
	}
	if !strings.Contains(msg, "番外") && !strings.Contains(msg, "9101") {
		t.Errorf("error does not identify the offending chapter (want raw value 番外 or id 9101): %v", errs)
	}
}

// TestRoliascanQAEmptyImagesIsError covers D4: a media chapter whose images[]
// is empty must fail with a clear error instead of packing a 0-page CBZ.
func TestRoliascanQAEmptyImagesIsError(t *testing.T) {
	content := qaRoliFixture(t, "chapter-content-empty-images.json")
	srv := qaRoliNewServer(t, nil, content)

	chap, err := qaRoliNew(srv).FetchChapter(qaRoliChapter(13, "Chapter 13", "402810"))
	if err == nil {
		t.Fatalf("FetchChapter accepted an empty images[]: %+v", chap)
	}
	if !strings.Contains(strings.ToLower(err.Error()), "no page images") {
		t.Errorf("error %q does not explain the empty page list", err)
	}
	if !strings.Contains(err.Error(), "402810") {
		t.Errorf("error %q does not identify the chapter id", err)
	}
}

// TestRoliascanQANovelIsRejected covers D5: chapter_type=text (a Novel) must
// fail immediately with an explicit error, using the real Murim Psychopath
// novel chapter payload.
func TestRoliascanQANovelIsRejected(t *testing.T) {
	content := qaRoliFixture(t, "chapter-content-397946-novel.json")
	srv := qaRoliNewServer(t, nil, content)

	chap, err := qaRoliNew(srv).FetchChapter(qaRoliChapter(171, "Lawless City (2)", "397946"))
	if err == nil {
		t.Fatalf("FetchChapter accepted a Novel (text) chapter: %+v", chap)
	}
	lower := strings.ToLower(err.Error())
	if !strings.Contains(lower, "novel") {
		t.Errorf("error %q does not name the novel chapter type", err)
	}
	if !strings.Contains(lower, "support") {
		t.Errorf("error %q does not state that the Novel is unsupported", err)
	}
}

// TestRoliascanQARealMediaChapter is the positive control: the real 11-image
// chapter 10 payload must still produce 11 ordered pages pointing at the
// roliascan.org CDN, with the title carried from the chapter handle.
func TestRoliascanQARealMediaChapter(t *testing.T) {
	content := qaRoliFixture(t, "chapter-content-402783.json")
	srv := qaRoliNewServer(t, nil, content)

	chap, err := qaRoliNew(srv).FetchChapter(qaRoliChapter(10, "Chapter 10", "402783"))
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if chap.PagesCount != 11 || len(chap.Pages) != 11 {
		t.Fatalf("got %d pages (PagesCount %d), want 11", len(chap.Pages), chap.PagesCount)
	}
	if chap.Title != "Chapter 10" || chap.Number != 10 {
		t.Errorf("chapter metadata = %q/%v, want Chapter 10/10", chap.Title, chap.Number)
	}
	for i, page := range chap.Pages {
		if page.Number != int64(i+1) {
			t.Errorf("page[%d].Number = %d, want %d", i, page.Number, i+1)
		}
		if !strings.HasPrefix(page.URL, "https://roliascan.org/storage/chapters/") {
			t.Errorf("page[%d].URL = %q, want roliascan.org CDN", i, page.URL)
		}
	}
}

// mustFloat parses a fixture chapter number, failing the test on bad data.
func mustFloat(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		t.Fatalf("fixture chapter number %q is not numeric: %v", s, err)
	}
	return v
}
