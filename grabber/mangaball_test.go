// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mangaballFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "mangaball", name))
	if err != nil {
		t.Fatalf("could not read fixture %s: %v", name, err)
	}
	return b
}

func mangaballGrabber(url string) *Grabber {
	return &Grabber{URL: url, Settings: &Settings{}}
}

func TestMangaballTest(t *testing.T) {
	cases := []struct {
		name string
		url  string
		want bool
	}{
		{"apex net", "https://mangaball.net/title-detail/6a5ffe5d90273b5b995225d2-baki", true},
		{"www net", "https://www.mangaball.net/title-detail/6a5ffe5d90273b5b995225d2-baki", true},
		{"apex com", "https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki", true},
		{"www com", "http://www.mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki", true},
		{"port", "https://mangaball.com:8443/title-detail/6a5ffe5d90273b5b995225d2-baki", true},
		{"lookalike suffix", "https://mangaball.net.evil.com/title-detail/6a5ffe5d90273b5b995225d2-baki", false},
		{"lookalike prefix", "https://notmangaball.net/title-detail/6a5ffe5d90273b5b995225d2-baki", false},
		{"lookalike tld", "https://mangaball.com.br/title-detail/6a5ffe5d90273b5b995225d2-baki", false},
		{"other host", "https://example.com/title-detail/6a5ffe5d90273b5b995225d2-baki", false},
		{"userinfo trick", "https://mangaball.com@evil.com/title-detail/6a5ffe5d90273b5b995225d2-baki", false},
		{"empty", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMangaball(mangaballGrabber(tc.url))
			got, err := m.Test()
			if err != nil {
				t.Fatalf("Test() returned error: %v", err)
			}
			if got != tc.want {
				t.Errorf("Test(%q) = %v, want %v", tc.url, got, tc.want)
			}
		})
	}
}

func TestMangaballTitleID(t *testing.T) {
	cases := []struct {
		name    string
		url     string
		want    string
		wantErr bool
	}{
		{
			"id prefix",
			"https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki-gaiden-shin-chiharu",
			"6a5ffe5d90273b5b995225d2", false,
		},
		{
			"bare id",
			"https://mangaball.net/title-detail/6a5ffe5d90273b5b995225d2/",
			"6a5ffe5d90273b5b995225d2", false,
		},
		{
			"legacy slug id",
			"https://mangaball.net/title-detail/baki-gaiden-shin-chiharu-6a5ffe5d90273b5b995225d2/",
			"6a5ffe5d90273b5b995225d2", false,
		},
		{
			"query string ignored",
			"https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki?chapter=12&lang=en",
			"6a5ffe5d90273b5b995225d2", false,
		},
		{"missing path segment", "https://mangaball.com/title/6a5ffe5d90273b5b995225d2-baki", "", true},
		{"no id", "https://mangaball.com/title-detail/baki-gaiden-shin-chiharu", "", true},
		{"short id", "https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d-baki", "", true},
		{"title detail without id", "https://mangaball.com/title-detail/", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := Mangaball{Grabber: mangaballGrabber(tc.url)}
			got, err := m.titleID()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("titleID() = %q, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("titleID() error: %v", err)
			}
			if got != tc.want {
				t.Errorf("titleID() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMangaballFetchTitle(t *testing.T) {
	fixture := mangaballFixture(t, "series-baki.html")
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	m := NewMangaball(mangaballGrabber(srv.URL + "/title-detail/6a5ffe5d90273b5b995225d2-baki-gaiden-shin-chiharu"))
	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle() error: %v", err)
	}
	if want := "Baki Gaiden: Shin Chiharu"; title != want {
		t.Errorf("FetchTitle() = %q, want %q", title, want)
	}

	// The title is cached: a second call must not hit the network again.
	if _, err := m.FetchTitle(); err != nil {
		t.Fatalf("second FetchTitle() error: %v", err)
	}
	if requests != 1 {
		t.Errorf("series page requested %d times, want 1", requests)
	}

	t.Run("empty title", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`<html><body><main><h1>   </h1></main></body></html>`))
		}))
		defer srv.Close()

		m := NewMangaball(mangaballGrabber(srv.URL + "/title-detail/6a5ffe5d90273b5b995225d2-baki"))
		title, err := m.FetchTitle()
		if err == nil {
			t.Fatalf("FetchTitle() = %q, want an error for an empty title", title)
		}
		if !strings.Contains(err.Error(), "title") {
			t.Errorf("error %q does not mention the missing title", err)
		}
	})
}

func TestMangaballFetchChapters(t *testing.T) {
	fixture := mangaballFixture(t, "chapter-listing-baki.json")
	seriesURL := "https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki-gaiden-shin-chiharu"

	var (
		method   string
		path     string
		ct       string
		referer  string
		csrf     string
		posted   map[string]string
		requests int
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		method = r.Method
		path = r.URL.Path
		ct = r.Header.Get("Content-Type")
		referer = r.Header.Get("Referer")
		csrf = r.Header.Get("X-CSRF-TOKEN")
		if err := json.NewDecoder(r.Body).Decode(&posted); err != nil {
			t.Errorf("could not decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	m := NewMangaball(mangaballGrabber(seriesURL))
	m.apiBase = srv.URL + "/api/v1"

	chapters, errs := m.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters() errors: %v", errs)
	}
	if len(chapters) != 1 {
		t.Fatalf("FetchChapters() returned %d chapters, want 1 (3 en rows, all number 1)", len(chapters))
	}

	ch, ok := chapters[0].(*MangaballChapter)
	if !ok {
		t.Fatalf("chapter has type %T, want *MangaballChapter", chapters[0])
	}
	if ch.Number != 1 || ch.Title != "Up for the Challenge" || ch.Language != "en" {
		t.Errorf("chapter = {number:%v title:%q language:%q}, want {1 \"Up for the Challenge\" \"en\"}", ch.Number, ch.Title, ch.Language)
	}
	if want := "6a6711d656b91853f2dc9927"; ch.ID != want {
		t.Errorf("chapter id = %q, want %q (first English release in server priority order)", ch.ID, want)
	}

	if method != http.MethodPost {
		t.Errorf("method = %q, want POST", method)
	}
	if want := "/api/v1/chapter/chapter-listing-by-title-id"; path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	if want := "application/json"; ct != want {
		t.Errorf("Content-Type = %q, want %q", ct, want)
	}
	if referer != seriesURL {
		t.Errorf("Referer = %q, want %q", referer, seriesURL)
	}
	if csrf != "" {
		t.Errorf("unexpected X-CSRF-TOKEN header %q", csrf)
	}
	if posted["title_id"] != "6a5ffe5d90273b5b995225d2" || posted["user_id"] != "demo_user" {
		t.Errorf("request body = %v, want title_id=6a5ffe5d90273b5b995225d2 user_id=demo_user", posted)
	}

	t.Run("language filter and decimals", func(t *testing.T) {
		m := NewMangaball(mangaballGrabber(seriesURL))
		m.apiBase = srv.URL + "/api/v1"
		m.Settings.Language = "ru"

		chapters, errs := m.FetchChapters()
		if len(errs) != 0 {
			t.Fatalf("FetchChapters(ru) errors: %v", errs)
		}
		want := []float64{3, 3.5, 4}
		if len(chapters) != len(want) {
			t.Fatalf("FetchChapters(ru) returned %d chapters, want %d", len(chapters), len(want))
		}
		for i, number := range want {
			if chapters[i].GetNumber() != number {
				t.Errorf("chapter %d number = %v, want %v", i, chapters[i].GetNumber(), number)
			}
		}
	})

	if requests == 0 {
		t.Error("the listing endpoint was never requested")
	}
}

func TestMangaballFetchChaptersDedupe365Shape(t *testing.T) {
	type row struct {
		ID     string  `json:"id"`
		Lang   string  `json:"lang"`
		Name   string  `json:"name"`
		Number float64 `json:"number"`
	}

	// 365 numbers, three releases each plus a fourth release for the first 53
	// numbers: 1148 English rows, the measured God of Blackfield shape.
	rows := make([]row, 0, 1148)
	for n := 365; n >= 1; n-- {
		releases := 3
		if n <= 53 {
			releases = 4
		}
		for i := 0; i < releases; i++ {
			rows = append(rows, row{
				ID:     fmt.Sprintf("%024x", n*10+i),
				Lang:   "en",
				Name:   fmt.Sprintf("release-%d-%d", n, i),
				Number: float64(n),
			})
		}
	}
	if len(rows) != 1148 {
		t.Fatalf("test fixture has %d rows, want 1148", len(rows))
	}
	body, err := json.Marshal(map[string]any{"status": "success", "data": rows})
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	m := NewMangaball(mangaballGrabber("https://mangaball.com/title-detail/6851548e702284f83417837b-god-of-blackfield"))
	m.apiBase = srv.URL + "/api/v1"

	chapters, errs := m.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters() errors: %v", errs)
	}
	if len(chapters) != 365 {
		t.Fatalf("FetchChapters() returned %d chapters, want 365", len(chapters))
	}
	for i, chapter := range chapters {
		if want := float64(i + 1); chapter.GetNumber() != want {
			t.Fatalf("chapter %d number = %v, want %v", i, chapter.GetNumber(), want)
		}
	}
	if title := chapters[0].GetTitle(); title != "release-1-0" {
		t.Errorf("chapter 1 title = %q, want first release %q", title, "release-1-0")
	}
}

func TestMangaballFetchChaptersFilteringAndErrors(t *testing.T) {
	cases := []struct {
		name        string
		body        string
		statusCode  int
		language    string
		wantNumbers []float64
		wantTitles  []string
		wantErr     string
	}{
		{
			name:    "empty data",
			body:    `{"status":"success","data":[]}`,
			wantErr: "no chapters",
		},
		{
			name:    "business status failure",
			body:    `{"status":"error","message":"title not found"}`,
			wantErr: "title not found",
		},
		{
			name: "three languages and duplicates",
			body: `{"status":"success","data":[
				{"id":"es1","lang":"es","name":"Español","number":1},
				{"id":"en2","lang":"en","name":"First English","number":2},
				{"id":"ru2","lang":"ru","name":"Русский","number":2},
				{"id":"en2b","lang":"en","name":"Second English","number":2},
				{"id":"en15","lang":"en","name":"Decimal","number":1.5}
			]}`,
			wantNumbers: []float64{1.5, 2},
			wantTitles:  []string{"Decimal", "First English"},
		},
		{
			name: "duplicate numbers keep first",
			body: `{"status":"success","data":[
				{"id":"a","lang":"en","name":"oldest","number":3},
				{"id":"b","lang":"en","name":"newer","number":3},
				{"id":"c","lang":"en","name":"newest","number":3}
			]}`,
			wantNumbers: []float64{3},
			wantTitles:  []string{"oldest"},
		},
		{
			name: "decimal ordering",
			body: `{"status":"success","data":[
				{"id":"a","lang":"en","name":"four","number":4},
				{"id":"b","lang":"en","name":"three and a half","number":3.5},
				{"id":"c","lang":"en","name":"three and a quarter","number":3.25}
			]}`,
			wantNumbers: []float64{3.25, 3.5, 4},
			wantTitles:  []string{"three and a quarter", "three and a half", "four"},
		},
		{
			name:       "http error",
			body:       `{"status":"success","data":[]}`,
			statusCode: http.StatusInternalServerError,
			wantErr:    "500",
		},
		{
			name:    "invalid json",
			body:    `not json`,
			wantErr: "invalid character",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			statusCode := tc.statusCode
			if statusCode == 0 {
				statusCode = http.StatusOK
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(statusCode)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			m := NewMangaball(mangaballGrabber("https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki"))
			m.apiBase = srv.URL + "/api/v1"
			if tc.language != "" {
				m.Settings.Language = tc.language
			}

			chapters, errs := m.FetchChapters()
			if tc.wantErr != "" {
				if len(errs) == 0 {
					t.Fatalf("FetchChapters() returned %d chapters and no error, want error containing %q", len(chapters), tc.wantErr)
				}
				if !strings.Contains(errs[0].Error(), tc.wantErr) {
					t.Errorf("error = %q, want it to contain %q", errs[0], tc.wantErr)
				}
				return
			}
			if len(errs) != 0 {
				t.Fatalf("FetchChapters() errors: %v", errs)
			}
			if len(chapters) != len(tc.wantNumbers) {
				t.Fatalf("FetchChapters() returned %d chapters, want %d", len(chapters), len(tc.wantNumbers))
			}
			for i := range tc.wantNumbers {
				if chapters[i].GetNumber() != tc.wantNumbers[i] {
					t.Errorf("chapter %d number = %v, want %v", i, chapters[i].GetNumber(), tc.wantNumbers[i])
				}
				if chapters[i].GetTitle() != tc.wantTitles[i] {
					t.Errorf("chapter %d title = %q, want %q", i, chapters[i].GetTitle(), tc.wantTitles[i])
				}
			}
		})
	}
}

func TestMangaballFetchChapter(t *testing.T) {
	fixture := mangaballFixture(t, "chapter-detail-baki-ch1.json")
	const chapterID = "6a6711d656b91853f2dc9927"
	seriesURL := "https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki-gaiden-shin-chiharu"

	var (
		path     string
		queryID  string
		referer  string
		requests int
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		path = r.URL.Path
		queryID = r.URL.Query().Get("chapter_id")
		referer = r.Header.Get("Referer")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	m := NewMangaball(mangaballGrabber(seriesURL))
	m.apiBase = srv.URL + "/api/v1"
	m.siteBase = srv.URL

	chapter := &MangaballChapter{
		Chapter: Chapter{Title: "Up for the Challenge", Number: 1, Language: "en"},
		ID:      chapterID,
	}
	result, err := m.FetchChapter(chapter)
	if err != nil {
		t.Fatalf("FetchChapter() error: %v", err)
	}

	if want := "/api/v1/chapter-detail"; path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	if queryID != chapterID {
		t.Errorf("chapter_id = %q, want %q", queryID, chapterID)
	}
	if referer != seriesURL {
		t.Errorf("Referer = %q, want %q", referer, seriesURL)
	}
	if result.PagesCount != 34 || len(result.Pages) != 34 {
		t.Fatalf("pages = %d (PagesCount %d), want 34", len(result.Pages), result.PagesCount)
	}
	if result.Title != "Up for the Challenge" || result.Number != 1 || result.Language != "en" {
		t.Errorf("chapter metadata = {%q %v %q}, want {\"Up for the Challenge\" 1 \"en\"}", result.Title, result.Number, result.Language)
	}
	for i, page := range result.Pages {
		if page.Number != int64(i+1) {
			t.Errorf("page %d number = %d, want %d", i, page.Number, i+1)
		}
	}
	wantFirst := "https://bulbasaur.poke-black-and-white.net/storage/6a5ffe5d90273b5b995225d2/1/1/mangadex/en/6a6711d656b91853f2dc9927-001.webp"
	wantLast := "https://bulbasaur.poke-black-and-white.net/storage/6a5ffe5d90273b5b995225d2/1/1/mangadex/en/6a6711d656b91853f2dc9927-034.webp"
	if result.Pages[0].URL != wantFirst {
		t.Errorf("first page = %q, want %q", result.Pages[0].URL, wantFirst)
	}
	if result.Pages[33].URL != wantLast {
		t.Errorf("last page = %q, want %q", result.Pages[33].URL, wantLast)
	}
	if requests != 1 {
		t.Errorf("chapter-detail requested %d times, want 1", requests)
	}
}

func TestMangaballFetchChapterPageHandling(t *testing.T) {
	const chapterID = "6a6711d656b91853f2dc9927"

	cases := []struct {
		name    string
		body    string
		want    []string
		wantErr string
	}{
		{
			name: "resolves relative urls",
			body: `{"status":"success","data":{"chapter":{"pages":["/pages/001.webp","002.webp"]}}}`,
			want: []string{"/pages/001.webp", "/chapter-detail/002.webp"},
		},
		{
			name: "removes exact consecutive duplicates",
			body: `{"status":"success","data":{"chapter":{"pages":["https://cdn.example/a.webp","https://cdn.example/a.webp","https://cdn.example/b.webp"]}}}`,
			want: []string{"https://cdn.example/a.webp", "https://cdn.example/b.webp"},
		},
		{
			name: "keeps non-consecutive duplicates",
			body: `{"status":"success","data":{"chapter":{"pages":["https://cdn.example/a.webp","https://cdn.example/b.webp","https://cdn.example/a.webp"]}}}`,
			want: []string{"https://cdn.example/a.webp", "https://cdn.example/b.webp", "https://cdn.example/a.webp"},
		},
		{
			name:    "empty page list",
			body:    `{"status":"success","data":{"chapter":{"pages":[]}}}`,
			wantErr: "no pages",
		},
		{
			name:    "blank page urls",
			body:    `{"status":"success","data":{"chapter":{"pages":["","   "]}}}`,
			wantErr: "no pages",
		},
		{
			name:    "null chapter",
			body:    `{"status":"success","data":{"chapter":null}}`,
			wantErr: "no details",
		},
		{
			name:    "business status failure",
			body:    `{"status":"error","data":null}`,
			wantErr: "status",
		},
		{
			name:    "unsafe page url",
			body:    `{"status":"success","data":{"chapter":{"pages":["javascript:alert(1)"]}}}`,
			wantErr: "scheme",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			m := NewMangaball(mangaballGrabber("https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki"))
			m.apiBase = srv.URL + "/api/v1"
			m.siteBase = srv.URL

			chapter := &MangaballChapter{Chapter: Chapter{Number: 1}, ID: chapterID}
			result, err := m.FetchChapter(chapter)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("FetchChapter() returned %d pages and no error, want error containing %q", len(result.Pages), tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("error = %q, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("FetchChapter() error: %v", err)
			}
			if len(result.Pages) != len(tc.want) {
				t.Fatalf("got %d pages, want %d", len(result.Pages), len(tc.want))
			}
			for i, want := range tc.want {
				got := result.Pages[i].URL
				if strings.HasPrefix(want, "https://") {
					if got != want {
						t.Errorf("page %d = %q, want %q", i, got, want)
					}
					continue
				}
				if got != srv.URL+want {
					t.Errorf("page %d = %q, want %q", i, got, srv.URL+want)
				}
			}
		})
	}

	t.Run("missing chapter id", func(t *testing.T) {
		m := NewMangaball(mangaballGrabber("https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki"))
		if _, err := m.FetchChapter(&MangaballChapter{}); err == nil || !strings.Contains(err.Error(), "id") {
			t.Errorf("FetchChapter() error = %v, want a missing-id error", err)
		}
	})

	t.Run("wrong filterable type", func(t *testing.T) {
		m := NewMangaball(mangaballGrabber("https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki"))
		if _, err := m.FetchChapter(&Chapter{Number: 1}); err == nil {
			t.Error("FetchChapter() accepted a plain *Chapter, want a type error")
		}
	})
}

func TestMangaballFetchChaptersTearsFixture(t *testing.T) {
	fixture := mangaballFixture(t, "chapter-listing-tears-reduced.json")
	seriesURL := "https://mangaball.com/title-detail/685155e6702284f834178607-tears-on-a-withered-flower"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	m := NewMangaball(mangaballGrabber(seriesURL))
	m.apiBase = srv.URL + "/api/v1"

	chapters, errs := m.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters() errors: %v", errs)
	}
	// The reduced fixture holds 40 real rows: 17 English releases over 9
	// distinct numbers (121..129), interleaved with id/pt-br/vi rows.
	if len(chapters) != 9 {
		t.Fatalf("FetchChapters() returned %d chapters, want 9", len(chapters))
	}
	for i := range chapters {
		if want := float64(121 + i); chapters[i].GetNumber() != want {
			t.Errorf("chapter %d number = %v, want %v", i, chapters[i].GetNumber(), want)
		}
	}
}
