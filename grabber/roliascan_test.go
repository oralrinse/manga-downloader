// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// roliascanFixture reads an implementation-owned fixture from
// testdata/roliascan. The QA squad keeps its own, separately named fixtures in
// the same directory.
func roliascanFixture(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", "roliascan", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}

	return data
}

// roliascanTestSite serves a fake roliascan.com with the given chapters list
// and chapter-content bodies (keyed by chapter id). The series page always
// advertises the same manga id, so FetchChapters takes the JSON path.
func roliascanTestSite(t *testing.T, chapters []byte, contents map[string][]byte) *Roliascan {
	t.Helper()

	series := roliascanFixture(t, "impl-series.html")

	mux := http.NewServeMux()
	mux.HandleFunc("/manga/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(series)
	})
	mux.HandleFunc("/auth/manga-chapters", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("manga_id"); got != "402551" {
			t.Errorf("chapters request manga_id = %q, want 402551", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(chapters)
	})
	mux.HandleFunc("/auth/chapter-content", func(w http.ResponseWriter, r *http.Request) {
		body, ok := contents[r.URL.Query().Get("chapter_id")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return NewRoliascan(&Grabber{
		URL:      srv.URL + "/manga/test/",
		Settings: &Settings{},
	})
}

func roliascanChapterByNumber(t *testing.T, chapters Filterables, number float64) *RoliascanChapter {
	t.Helper()

	for _, chapter := range chapters {
		if chapter.GetNumber() == number {
			return chapter.(*RoliascanChapter)
		}
	}
	t.Fatalf("chapter %v not found in %d chapters", number, len(chapters))

	return nil
}

// TestRoliascanChapterTitles covers the full placeholder set from the frozen
// spec: empty, "N/A" (any case/whitespace), "-", em dash and en dash all
// collapse to "Chapter <n>"; a real title keeps "Chapter <n>: <title>".
func TestRoliascanChapterTitles(t *testing.T) {
	cases := []struct {
		name   string
		number float64
		raw    string
		want   string
	}{
		{"literal N/A", 10, "N/A", "Chapter 10"},
		{"lowercase N/A", 10, "n/a", "Chapter 10"},
		{"padded N/A", 10, "  N/A  ", "Chapter 10"},
		{"empty", 10, "", "Chapter 10"},
		{"blank", 10, "   ", "Chapter 10"},
		{"hyphen", 10, "-", "Chapter 10"},
		{"em dash", 10, "—", "Chapter 10"},
		{"en dash", 10, "–", "Chapter 10"},
		{"real title", 3, "The Beginning", "Chapter 3: The Beginning"},
		{"trimmed title", 2.5, "  A Real Title  ", "Chapter 2.5: A Real Title"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := roliascanChapterTitle(c.number, c.raw); got != c.want {
				t.Errorf("roliascanChapterTitle(%v, %q) = %q, want %q", c.number, c.raw, got, c.want)
			}
		})
	}
}

// TestRoliascanFetchChaptersRealFixture parses the original
// /auth/manga-chapters JSON captured from the site (13 chapters, every title
// literally "N/A") and proves no placeholder reaches Chapter.Title.
func TestRoliascanFetchChaptersRealFixture(t *testing.T) {
	m := roliascanTestSite(t, roliascanFixture(t, "impl-chapters.json"), nil)

	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors = %v", errs)
	}
	if len(chapters) != 13 {
		t.Fatalf("FetchChapters() returned %d chapters, want 13", len(chapters))
	}

	for _, chapter := range chapters {
		title := chapter.GetTitle()
		want := "Chapter " + strconv.FormatFloat(chapter.GetNumber(), 'f', -1, 64)
		if title != want {
			t.Errorf("chapter %v title = %q, want %q", chapter.GetNumber(), title, want)
		}
		if strings.Contains(strings.ToUpper(title), "N/A") || strings.Contains(title, "N_A") {
			t.Errorf("chapter %v kept the site placeholder: %q", chapter.GetNumber(), title)
		}
	}

	first := chapters[0].(*RoliascanChapter)
	if first.Number != 13 || first.Id != "402810" || first.GetTitle() != "Chapter 13" {
		t.Errorf("first chapter = %+v, want number 13/id 402810/title %q", first, "Chapter 13")
	}
	if first.URL == "" {
		t.Error("chapter URL was not populated from the chapters feed")
	}
}

// TestRoliascanFetchChaptersNormalizesFixtureTitles drives every placeholder
// variant plus real titles through the HTTP path in one list.
func TestRoliascanFetchChaptersNormalizesFixtureTitles(t *testing.T) {
	m := roliascanTestSite(t, roliascanFixture(t, "impl-chapters-titles.json"), nil)

	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors = %v", errs)
	}
	if len(chapters) != 9 {
		t.Fatalf("FetchChapters() returned %d chapters, want 9", len(chapters))
	}

	want := map[float64]string{
		10:  "Chapter 10",
		9:   "Chapter 9",
		8:   "Chapter 8",
		7:   "Chapter 7",
		6:   "Chapter 6",
		5:   "Chapter 5",
		4:   "Chapter 4",
		3:   "Chapter 3: The Beginning",
		2.5: "Chapter 2.5: A Real Title",
	}
	for number, title := range want {
		if got := roliascanChapterByNumber(t, chapters, number).GetTitle(); got != title {
			t.Errorf("chapter %v title = %q, want %q", number, got, title)
		}
	}
}

// TestRoliascanFetchChaptersDeduplicates keeps the first (newest) entry for a
// repeated chapter number, including the "10" / "10.0" representation.
func TestRoliascanFetchChaptersDeduplicates(t *testing.T) {
	m := roliascanTestSite(t, roliascanFixture(t, "impl-chapters-duplicates.json"), nil)

	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors = %v", errs)
	}
	if len(chapters) != 3 {
		t.Fatalf("FetchChapters() returned %d chapters, want 3 after dedupe", len(chapters))
	}

	wantIDs := []string{"first-1199", "first-1198", "ten-int"}
	wantNumbers := []float64{1199, 1198, 10}
	for i, chapter := range chapters {
		got := chapter.(*RoliascanChapter)
		if got.Id != wantIDs[i] || got.Number != wantNumbers[i] {
			t.Errorf("chapter %d = id %q number %v, want id %q number %v", i, got.Id, got.Number, wantIDs[i], wantNumbers[i])
		}
	}
}

// TestRoliascanFetchChaptersReportsInvalidNumber replaces the old silent
// drop: a chapter that cannot be parsed must surface a typed, diagnosable
// error instead of a successful download with one chapter missing.
func TestRoliascanFetchChaptersReportsInvalidNumber(t *testing.T) {
	m := roliascanTestSite(t, roliascanFixture(t, "impl-chapters-invalid.json"), nil)

	chapters, errs := m.FetchChapters()
	if len(errs) == 0 {
		t.Fatalf("FetchChapters() returned %d chapters and no error, want a typed parse error", len(chapters))
	}
	if chapters != nil {
		t.Errorf("FetchChapters() returned %d chapters alongside the error, want none", len(chapters))
	}

	var numErr *RoliascanChapterNumberError
	if !errors.As(errs[0], &numErr) {
		t.Fatalf("FetchChapters() error = %T %v, want *RoliascanChapterNumberError", errs[0], errs[0])
	}
	if numErr.ChapterID != "bad-entry" || numErr.Value != "bonus" {
		t.Errorf("RoliascanChapterNumberError = %+v, want chapter id %q value %q", numErr, "bad-entry", "bonus")
	}
	for _, want := range []string{"bad-entry", "bonus"} {
		if !strings.Contains(numErr.Error(), want) {
			t.Errorf("error %q does not mention %q", numErr.Error(), want)
		}
	}
}

// TestRoliascanFetchChapterEmptyImages proves an empty images array cannot
// become a zero-page chapter.
func TestRoliascanFetchChapterEmptyImages(t *testing.T) {
	m := roliascanTestSite(t, roliascanFixture(t, "impl-chapters.json"), map[string][]byte{
		"402783": roliascanFixture(t, "impl-chapter-content-empty.json"),
	})

	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors = %v", errs)
	}
	_, err := m.FetchChapter(roliascanChapterByNumber(t, chapters, 10))
	if err == nil {
		t.Fatal("FetchChapter() succeeded with an empty images array")
	}

	var noImages *RoliascanNoImagesError
	if !errors.As(err, &noImages) {
		t.Fatalf("FetchChapter() error = %T %v, want *RoliascanNoImagesError", err, err)
	}
	want := "no page images found for chapter 402783 (https://roliascan.com/read/i-don-t-want-to-play-matchmaker/ch10-402783/)"
	if err.Error() != want {
		t.Errorf("FetchChapter() error = %q, want %q", err.Error(), want)
	}
}

// TestRoliascanFetchChapterNovel rejects a text chapter at fetch time, before
// any page is downloaded.
func TestRoliascanFetchChapterNovel(t *testing.T) {
	m := roliascanTestSite(t, roliascanFixture(t, "impl-chapters-novel.json"), map[string][]byte{
		"397946": roliascanFixture(t, "impl-chapter-content-novel.json"),
	})

	_, err := m.FetchChapter(&RoliascanChapter{Chapter: Chapter{Number: 1}, Id: "397946"})
	if err == nil {
		t.Fatal("FetchChapter() accepted a text (novel) chapter")
	}
	if !errors.Is(err, ErrRoliascanNovelChapter) {
		t.Errorf("FetchChapter() error = %v, want errors.Is(ErrRoliascanNovelChapter)", err)
	}
	if !strings.Contains(err.Error(), "novel chapter is not supported") {
		t.Errorf("FetchChapter() error = %q, want the explicit novel message", err)
	}
}

// TestRoliascanFetchChaptersNovel fails on the list itself, so a Novel series
// never reaches the download stage.
func TestRoliascanFetchChaptersNovel(t *testing.T) {
	m := roliascanTestSite(t, roliascanFixture(t, "impl-chapters-novel.json"), nil)

	chapters, errs := m.FetchChapters()
	if len(errs) == 0 {
		t.Fatalf("FetchChapters() returned %d chapters and no error for a Novel series", len(chapters))
	}
	if !errors.Is(errs[0], ErrRoliascanNovelChapter) {
		t.Errorf("FetchChapters() error = %v, want errors.Is(ErrRoliascanNovelChapter)", errs[0])
	}
}

// TestRoliascanFetchChapterMedia is the positive control: the new guards must
// not reject a normal media chapter.
func TestRoliascanFetchChapterMedia(t *testing.T) {
	m := roliascanTestSite(t, roliascanFixture(t, "impl-chapters.json"), map[string][]byte{
		"402810": roliascanFixture(t, "impl-chapter-content-media.json"),
	})

	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors = %v", errs)
	}
	chapter, err := m.FetchChapter(roliascanChapterByNumber(t, chapters, 13))
	if err != nil {
		t.Fatalf("FetchChapter() error = %v", err)
	}
	if chapter.PagesCount != 12 || len(chapter.Pages) != 12 {
		t.Errorf("FetchChapter() pages = %d/%d, want 12/12", chapter.PagesCount, len(chapter.Pages))
	}
	if !strings.HasSuffix(chapter.Pages[0].URL, ".webp") {
		t.Errorf("first page URL = %q, want a .webp image", chapter.Pages[0].URL)
	}
}

// TestRoliascanFetchChaptersStopsRunawayPagination models the QA incident: a
// server that ignores offset, always answers the same page with has_more=true
// and declares no total. FetchChapters must fail on the repeated page instead
// of looping forever; the second request is enough to prove no progress.
func TestRoliascanFetchChaptersStopsRunawayPagination(t *testing.T) {
	const feed = `{
		"success": true,
		"has_more": true,
		"total": 0,
		"chapters": [
			{"id": "loop-3", "chapter": "3", "title": "N/A", "chapter_type": "media", "language": "en", "url": "https://roliascan.com/read/loop/ch3-loop-3/"},
			{"id": "loop-2", "chapter": "2", "title": "N/A", "chapter_type": "media", "language": "en", "url": "https://roliascan.com/read/loop/ch2-loop-2/"},
			{"id": "loop-1", "chapter": "1", "title": "N/A", "chapter_type": "media", "language": "en", "url": "https://roliascan.com/read/loop/ch1-loop-1/"}
		]
	}`

	series := roliascanFixture(t, "impl-series.html")
	var requests int32

	mux := http.NewServeMux()
	mux.HandleFunc("/manga/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(series)
	})
	mux.HandleFunc("/auth/manga-chapters", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(feed))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	m := NewRoliascan(&Grabber{
		URL:      srv.URL + "/manga/loop/",
		Settings: &Settings{},
	})

	start := time.Now()
	chapters, errs := m.FetchChapters()
	elapsed := time.Since(start)

	if elapsed > time.Second {
		t.Errorf("FetchChapters() took %v, want an error within 1s", elapsed)
	}
	if len(errs) == 0 {
		t.Fatalf("FetchChapters() returned %d chapters and no error, want a pagination error", len(chapters))
	}
	if chapters != nil {
		t.Errorf("FetchChapters() returned %d chapters alongside the pagination error, want none", len(chapters))
	}

	got := atomic.LoadInt32(&requests)
	if got > 3 {
		t.Errorf("chapters endpoint was requested %d times, want at most 3", got)
	}
	if got != 2 {
		t.Errorf("chapters endpoint was requested %d times, want 2 (first page plus one replay)", got)
	}

	msg := errs[0].Error()
	for _, want := range []string{"pagination did not advance", "same page again"} {
		if !strings.Contains(msg, want) {
			t.Errorf("FetchChapters() error = %q, want it to mention %q", msg, want)
		}
	}
}

// TestRoliascanFetchChaptersAcceptsEmptyTerminalPage covers the real shape of a
// 500-row feed: the last request returns an empty page with has_more=false.
func TestRoliascanFetchChaptersAcceptsEmptyTerminalPage(t *testing.T) {
	series := roliascanFixture(t, "impl-series.html")
	var requests int32

	mux := http.NewServeMux()
	mux.HandleFunc("/manga/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(series)
	})
	mux.HandleFunc("/auth/manga-chapters", func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&requests, 1)
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			// has_more stays true on the first page so the terminal branch is
			// actually exercised by the second (empty, has_more=false) page.
			_, _ = w.Write([]byte(`{"success":true,"has_more":true,"total":5,"chapters":[
				{"id":"c2","chapter":"2","title":"Two","chapter_type":"media","language":"en","url":"p2"},
				{"id":"c1","chapter":"1","title":"N/A","chapter_type":"media","language":"en","url":"p1"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"has_more":false,"total":0,"chapters":[]}`))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	m := NewRoliascan(&Grabber{URL: srv.URL + "/manga/loop/", Settings: &Settings{}})

	chapters, errs := m.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters() returned errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("got %d chapters, want 2", len(chapters))
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("made %d requests, want 2 (a second, empty page ends the feed)", got)
	}
}
