// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func jestfulFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "jestful", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(data)
}

func jestfulTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

func TestJestfulTest(t *testing.T) {
	cases := []struct {
		name string
		url  string
		want bool
	}{
		{"series", "https://jestful.net/hwms-ao-ashi-raw.html", true},
		{"series-www", "https://www.jestful.net/hwms-ao-ashi-raw.html", false},
		{"series-http", "http://jestful.net/hwms-ao-ashi-raw.html", true},
		{"series-uppercase-host-and-path", "https://WWW.JESTFUL.NET/HWMS-Ao-Ashi.HTML", false},
		{"series-query", "https://jestful.net/hwms-ao-ashi-raw.html?ref=home", true},
		{"reader", "https://jestful.net/bsaq-ao-ashi-raw-chapter-410.html", true},
		{"reader-decimal", "https://jestful.net/bsaq-ao-ashi-raw-chapter-148.2.html", true},
		{"reader-www", "https://www.jestful.net/bsaq-ao-ashi-raw-chapter-410.html", false},
		{"listing", "https://jestful.net/manga-list.html", false},
		{"listing-query", "https://jestful.net/manga-list.html?name=ao+ashi", false},
		{"root", "https://jestful.net/", false},
		{"lookalike-host", "https://jestful.net.evil.example/hwms-ao-ashi-raw.html", false},
		{"lookalike-prefix", "https://notjestful.net/hwms-ao-ashi-raw.html", false},
		{"subdomain", "https://m.jestful.net/hwms-ao-ashi-raw.html", false},
		{"series-trailing-slash", "https://jestful.net/hwms-ao-ashi-raw.html/", false},
		{"series-missing-slug", "https://jestful.net/hwms-.html", false},
		{"series-extra-path", "https://jestful.net/hwms-ao-ashi-raw.html/extra", false},
		{"reader-missing-number", "https://jestful.net/bsaq-ao-ashi-raw-chapter-.html", false},
		{"reader-trailing-slash", "https://jestful.net/bsaq-ao-ashi-raw-chapter-410.html/", false},
		{"host-in-fragment", "https://example.com/#https://jestful.net/hwms-ao-ashi-raw.html", false},
		{"no-scheme", "jestful.net/hwms-ao-ashi-raw.html", false},
		{"ftp", "ftp://jestful.net/hwms-ao-ashi-raw.html", false},
		{"garbage", "://", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := NewJestful(&Grabber{URL: c.url}).Test()
			if err != nil {
				t.Fatalf("Test() error = %v", err)
			}
			if got != c.want {
				t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
			}
		})
	}
}

func TestJestfulSlug(t *testing.T) {
	cases := []struct {
		name    string
		url     string
		want    string
		wantErr bool
	}{
		{"series", "https://jestful.net/hwms-ao-ashi-raw.html", "ao-ashi-raw", false},
		{"reader", "https://jestful.net/bsaq-ao-ashi-raw-chapter-410.html", "ao-ashi-raw", false},
		{"reader-legacy-hwms-prefix", "https://jestful.net/bsaq-hwms-ao-ashi-raw-chapter-410.html", "ao-ashi-raw", false},
		{"listing", "https://jestful.net/manga-list.html", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := NewJestful(&Grabber{URL: c.url})
			got, err := m.slug()
			if c.wantErr {
				if err == nil {
					t.Fatalf("slug() = %q, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("slug() error = %v", err)
			}
			if got != c.want {
				t.Errorf("slug() = %q, want %q", got, c.want)
			}
		})
	}
}

func TestJestfulFetchTitle(t *testing.T) {
	t.Run("h1", func(t *testing.T) {
		page := jestfulFixture(t, "series.html")
		var path string
		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			path = r.URL.Path
			fmt.Fprint(w, page)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/hwms-ao-ashi-raw.html"})
		title, err := m.FetchTitle()
		if err != nil {
			t.Fatalf("FetchTitle() error = %v", err)
		}
		if title != "Ao Ashi - Raw" {
			t.Errorf("title = %q, want %q", title, "Ao Ashi - Raw")
		}
		if path != "/hwms-ao-ashi-raw.html" {
			t.Errorf("fetched %q, want series page", path)
		}
	})

	t.Run("old-selector", func(t *testing.T) {
		page := jestfulFixture(t, "series-old-title.html")
		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, page)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/hwms-ao-ashi-raw.html"})
		title, err := m.FetchTitle()
		if err != nil {
			t.Fatalf("FetchTitle() error = %v", err)
		}
		if title != "Ao Ashi - Raw" {
			t.Errorf("title = %q, want %q", title, "Ao Ashi - Raw")
		}
	})

	t.Run("from-reader-url", func(t *testing.T) {
		page := jestfulFixture(t, "series.html")
		var path string
		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			path = r.URL.Path
			fmt.Fprint(w, page)
		})

		// Initialized with a reader URL: the title still comes from the series page.
		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"})
		title, err := m.FetchTitle()
		if err != nil {
			t.Fatalf("FetchTitle() error = %v", err)
		}
		if title != "Ao Ashi - Raw" {
			t.Errorf("title = %q, want %q", title, "Ao Ashi - Raw")
		}
		if path != "/hwms-ao-ashi-raw.html" {
			t.Errorf("fetched %q, want series page", path)
		}
	})

	t.Run("both-empty", func(t *testing.T) {
		page := jestfulFixture(t, "series-no-title.html")
		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, page)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/hwms-ao-ashi-raw.html"})
		title, err := m.FetchTitle()
		if err == nil {
			t.Fatalf("FetchTitle() = %q, want error", title)
		}

		var je *jestfulError
		if !errors.As(err, &je) {
			t.Fatalf("error type = %T, want *jestfulError", err)
		}
		if want := srv.URL + "/hwms-ao-ashi-raw.html"; je.Endpoint != want {
			t.Errorf("error endpoint = %q, want %q", je.Endpoint, want)
		}
		if !strings.Contains(err.Error(), "no title found") {
			t.Errorf("error = %q, want it to say no title found", err)
		}
	})
}

func TestJestfulFetchChapters(t *testing.T) {
	t.Run("lst-primary", func(t *testing.T) {
		feed := jestfulFixture(t, "chapters.json")
		seriesPage := jestfulFixture(t, "series.html")
		var lstURL, referer, manga string
		seriesHits := 0

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".lst"):
				lstURL = "http://" + r.Host + r.URL.RequestURI()
				referer = r.Header.Get("Referer")
				manga = r.URL.Query().Get("manga")
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, feed)
			case r.URL.Path == "/hwms-ao-ashi-raw.html":
				seriesHits++
				fmt.Fprint(w, seriesPage)
			default:
				http.NotFound(w, r)
			}
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/hwms-ao-ashi-raw.html"})
		chapters, errs := m.FetchChapters()
		if len(errs) != 0 {
			t.Fatalf("FetchChapters() errors = %v", errs)
		}
		if len(chapters) != 261 {
			t.Fatalf("got %d chapters, want 261", len(chapters))
		}
		if seriesHits != 0 {
			t.Errorf("series page fetched %d times, want 0 (feed is primary)", seriesHits)
		}
		if manga != "ao-ashi-raw" {
			t.Errorf("manga query = %q, want %q", manga, "ao-ashi-raw")
		}
		if want := srv.URL + "/hwms-ao-ashi-raw.html"; referer != want {
			t.Errorf("Referer = %q, want %q", referer, want)
		}
		if !strings.Contains(lstURL, ".lst?") {
			t.Errorf("feed URL = %q, want a .lst endpoint", lstURL)
		}

		first, ok := chapters[0].(*JestfulChapter)
		if !ok {
			t.Fatalf("chapters[0] type = %T, want *JestfulChapter", chapters[0])
		}
		if first.GetNumber() != 150 || first.Slug != "150" || first.ID != "77552" {
			t.Errorf("first chapter = number %v slug %q id %q, want 150/150/77552", first.GetNumber(), first.Slug, first.ID)
		}
		if first.GetTitle() != "Chapter 150" {
			t.Errorf("first title = %q, want %q", first.GetTitle(), "Chapter 150")
		}

		last, ok := chapters[260].(*JestfulChapter)
		if !ok {
			t.Fatalf("chapters[260] type = %T, want *JestfulChapter", chapters[260])
		}
		if last.GetNumber() != 410 || last.Slug != "410" || last.ID != "337312" {
			t.Errorf("last chapter = number %v slug %q id %q, want 410/410/337312", last.GetNumber(), last.Slug, last.ID)
		}

		// The feed lists newest first; FetchChapters must sort numerically ascending.
		for i := 1; i < len(chapters); i++ {
			if chapters[i-1].GetNumber() > chapters[i].GetNumber() {
				t.Fatalf("chapters not sorted ascending at %d: %v > %v", i, chapters[i-1].GetNumber(), chapters[i].GetNumber())
			}
		}
	})

	t.Run("ssr-fallback-empty-feed", func(t *testing.T) {
		seriesPage := jestfulFixture(t, "series.html")
		seriesHits := 0

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".lst"):
				fmt.Fprint(w, jestfulFixture(t, "chapters-empty.json"))
			case r.URL.Path == "/hwms-ao-ashi-raw.html":
				seriesHits++
				fmt.Fprint(w, seriesPage)
			default:
				http.NotFound(w, r)
			}
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/hwms-ao-ashi-raw.html"})
		chapters, errs := m.FetchChapters()
		if len(errs) != 0 {
			t.Fatalf("FetchChapters() errors = %v", errs)
		}
		if seriesHits != 1 {
			t.Errorf("series page fetched %d times, want 1", seriesHits)
		}
		if len(chapters) != 3 {
			t.Fatalf("got %d chapters, want 3", len(chapters))
		}
		want := []float64{408, 409, 410}
		for i, chapter := range chapters {
			if chapter.GetNumber() != want[i] {
				t.Errorf("chapters[%d] number = %v, want %v", i, chapter.GetNumber(), want[i])
			}
			jchap, ok := chapter.(*JestfulChapter)
			if !ok {
				t.Fatalf("chapters[%d] type = %T, want *JestfulChapter", i, chapter)
			}
			if jchap.ID != "" {
				t.Errorf("chapters[%d] ID = %q, want empty for SSR entry", i, jchap.ID)
			}
			if jchap.Slug != fmt.Sprintf("%.0f", want[i]) {
				t.Errorf("chapters[%d] slug = %q, want %.0f", i, jchap.Slug, want[i])
			}
		}
	})

	t.Run("ssr-fallback-request-failure", func(t *testing.T) {
		seriesPage := jestfulFixture(t, "series.html")

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".lst"):
				http.Error(w, "feed unavailable", http.StatusInternalServerError)
			case r.URL.Path == "/hwms-ao-ashi-raw.html":
				fmt.Fprint(w, seriesPage)
			default:
				http.NotFound(w, r)
			}
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/hwms-ao-ashi-raw.html"})
		chapters, errs := m.FetchChapters()
		if len(errs) != 0 {
			t.Fatalf("FetchChapters() errors = %v", errs)
		}
		if len(chapters) != 3 {
			t.Fatalf("got %d chapters, want 3", len(chapters))
		}
	})

	t.Run("ssr-fallback-malformed-json", func(t *testing.T) {
		seriesPage := jestfulFixture(t, "series.html")

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".lst"):
				fmt.Fprint(w, `{not json`)
			case r.URL.Path == "/hwms-ao-ashi-raw.html":
				fmt.Fprint(w, seriesPage)
			default:
				http.NotFound(w, r)
			}
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/hwms-ao-ashi-raw.html"})
		chapters, errs := m.FetchChapters()
		if len(errs) != 0 {
			t.Fatalf("FetchChapters() errors = %v", errs)
		}
		if len(chapters) != 3 {
			t.Fatalf("got %d chapters, want 3", len(chapters))
		}
	})

	t.Run("referer-uses-series-page-from-reader-url", func(t *testing.T) {
		seriesPage := jestfulFixture(t, "series.html")
		var referer string

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".lst"):
				referer = r.Header.Get("Referer")
				fmt.Fprint(w, "[]")
			case r.URL.Path == "/hwms-ao-ashi-raw.html":
				fmt.Fprint(w, seriesPage)
			default:
				http.NotFound(w, r)
			}
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"})
		if _, errs := m.FetchChapters(); len(errs) != 0 {
			t.Fatalf("FetchChapters() errors = %v", errs)
		}
		if want := srv.URL + "/hwms-ao-ashi-raw.html"; referer != want {
			t.Errorf("Referer = %q, want %q (not the reader URL)", referer, want)
		}
	})

	t.Run("zero-chapters-is-error", func(t *testing.T) {
		listingPage := jestfulFixture(t, "listing.html")
		var lstURL string

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".lst"):
				lstURL = "http://" + r.Host + r.URL.RequestURI()
				fmt.Fprint(w, "[]")
			case r.URL.Path == "/hwms-ao-ashi-raw.html":
				fmt.Fprint(w, listingPage)
			default:
				http.NotFound(w, r)
			}
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/hwms-ao-ashi-raw.html"})
		chapters, errs := m.FetchChapters()
		if len(chapters) != 0 {
			t.Errorf("got %d chapters, want none", len(chapters))
		}
		if len(errs) != 2 {
			t.Fatalf("errors = %v, want feed and SSR errors", errs)
		}

		var je *jestfulError
		if !errors.As(errs[0], &je) {
			t.Fatalf("feed error type = %T, want *jestfulError", errs[0])
		}
		if je.Endpoint != lstURL {
			t.Errorf("feed error endpoint = %q, want %q", je.Endpoint, lstURL)
		}
		if !strings.Contains(je.Endpoint, ".lst") {
			t.Errorf("feed error endpoint = %q, want it to name the .lst endpoint", je.Endpoint)
		}
		if !strings.Contains(errs[0].Error(), "zero chapters") {
			t.Errorf("feed error = %q, want it to say zero chapters", errs[0])
		}
		if !strings.Contains(errs[1].Error(), "no a.chapter-card-item") {
			t.Errorf("SSR error = %q, want it to name a.chapter-card-item", errs[1])
		}
	})

	t.Run("all-invalid-feed-entries-is-error", func(t *testing.T) {
		listingPage := jestfulFixture(t, "listing.html")

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".lst"):
				fmt.Fprint(w, `[{"id":"1","chapter":"not-a-number","name":""}]`)
			case r.URL.Path == "/hwms-ao-ashi-raw.html":
				fmt.Fprint(w, listingPage)
			default:
				http.NotFound(w, r)
			}
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/hwms-ao-ashi-raw.html"})
		_, errs := m.FetchChapters()
		if len(errs) != 2 {
			t.Fatalf("errors = %v, want feed and SSR errors", errs)
		}
		var je *jestfulError
		if !errors.As(errs[0], &je) || !strings.Contains(je.Endpoint, ".lst") {
			t.Errorf("feed error = %v, want a *jestfulError naming .lst", errs[0])
		}
	})
}

func TestJestfulFetchChapter(t *testing.T) {
	t.Run("reader-img", func(t *testing.T) {
		page := jestfulFixture(t, "reader-410.html")
		var readerPath string
		iogRequested := false

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, ".iog") {
				iogRequested = true
				http.Error(w, "unexpected .iog call", http.StatusInternalServerError)
				return
			}
			readerPath = r.URL.Path
			fmt.Fprint(w, page)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"})
		chap := &JestfulChapter{
			Chapter: Chapter{Number: 410, Title: "Chapter 410"},
			ID:      "337312",
			Slug:    "410",
		}

		got, err := m.FetchChapter(chap)
		if err != nil {
			t.Fatalf("FetchChapter() error = %v", err)
		}
		if readerPath != "/bsaq-ao-ashi-raw-chapter-410.html" {
			t.Errorf("fetched %q, want the reader page", readerPath)
		}
		if iogRequested {
			t.Error(".iog was requested even though the reader page had images")
		}
		if len(got.Pages) != 28 || got.PagesCount != 28 {
			t.Fatalf("got %d pages (count %d), want 28", len(got.Pages), got.PagesCount)
		}
		if got.Pages[0].Number != 1 || got.Pages[27].Number != 28 {
			t.Errorf("page numbers = %d..%d, want 1..28", got.Pages[0].Number, got.Pages[27].Number)
		}
		const firstPage = "https://j4.jfimv2.xyz/images3/20250623/020_6858817d9b6f8.jpg"
		if got.Pages[0].URL != firstPage {
			t.Errorf("first page URL = %q, want %q", got.Pages[0].URL, firstPage)
		}
		if got.Language != "en" {
			t.Errorf("language = %q, want en", got.Language)
		}
		if got.GetTitle() != "Chapter 410" || got.GetNumber() != 410 {
			t.Errorf("chapter = %q/%v, want Chapter 410/410", got.GetTitle(), got.GetNumber())
		}
	})

	t.Run("old-chapter-img-relative-and-dedupe", func(t *testing.T) {
		page := jestfulFixture(t, "reader-old.html")
		iogRequested := false

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, ".iog") {
				iogRequested = true
				http.Error(w, "unexpected .iog call", http.StatusInternalServerError)
				return
			}
			fmt.Fprint(w, page)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-409.html"})
		chap := &JestfulChapter{
			Chapter: Chapter{Number: 409, Title: "Chapter 409"},
			Slug:    "409",
		}

		got, err := m.FetchChapter(chap)
		if err != nil {
			t.Fatalf("FetchChapter() error = %v", err)
		}
		if iogRequested {
			t.Error(".iog was requested even though the old reader page had images")
		}
		if len(got.Pages) != 2 {
			t.Fatalf("got %d pages, want 2 after dedupe and data: filtering: %v", len(got.Pages), got.Pages)
		}
		if want := srv.URL + "/images/old/001.jpg"; got.Pages[0].URL != want {
			t.Errorf("page 1 URL = %q, want %q", got.Pages[0].URL, want)
		}
		if want := "https://j4.jfimv2.xyz/images/old/002.jpg"; got.Pages[1].URL != want {
			t.Errorf("page 2 URL = %q, want %q", got.Pages[1].URL, want)
		}
	})

	t.Run("iog-fallback", func(t *testing.T) {
		readerPage := jestfulFixture(t, "reader-empty.html")
		iogPage := jestfulFixture(t, "iog-410.html")
		var order []string
		var cid, referer string

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".iog"):
				order = append(order, "iog")
				cid = r.URL.Query().Get("cid")
				referer = r.Header.Get("Referer")
				fmt.Fprint(w, iogPage)
			case r.URL.Path == "/bsaq-ao-ashi-raw-chapter-410.html":
				order = append(order, "reader")
				fmt.Fprint(w, readerPage)
			default:
				http.NotFound(w, r)
			}
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"})
		chap := &JestfulChapter{
			Chapter: Chapter{Number: 410, Title: "Chapter 410"},
			ID:      "337312",
			Slug:    "410",
		}

		got, err := m.FetchChapter(chap)
		if err != nil {
			t.Fatalf("FetchChapter() error = %v", err)
		}
		if len(order) != 2 || order[0] != "reader" || order[1] != "iog" {
			t.Errorf("request order = %v, want [reader iog]", order)
		}
		if cid != "337312" {
			t.Errorf("cid = %q, want 337312", cid)
		}
		if want := srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"; referer != want {
			t.Errorf(".iog Referer = %q, want %q", referer, want)
		}
		if len(got.Pages) != 3 {
			t.Fatalf("got %d pages, want 3", len(got.Pages))
		}
		const firstPage = "https://j4.jfimv2.xyz/images3/20250623/020_6858817d9b6f8.jpg"
		if got.Pages[0].URL != firstPage {
			t.Errorf("first page URL = %q, want %q", got.Pages[0].URL, firstPage)
		}
	})

	t.Run("reader-request-failure-iog-fallback", func(t *testing.T) {
		iogPage := jestfulFixture(t, "iog-410.html")

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, ".iog"):
				fmt.Fprint(w, iogPage)
			case r.URL.Path == "/bsaq-ao-ashi-raw-chapter-410.html":
				http.Error(w, "reader unavailable", http.StatusInternalServerError)
			default:
				http.NotFound(w, r)
			}
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"})
		chap := &JestfulChapter{
			Chapter: Chapter{Number: 410, Title: "Chapter 410"},
			ID:      "337312",
			Slug:    "410",
		}

		got, err := m.FetchChapter(chap)
		if err != nil {
			t.Fatalf("FetchChapter() error = %v", err)
		}
		if len(got.Pages) != 3 {
			t.Fatalf("got %d pages, want 3 from the .iog fallback", len(got.Pages))
		}
	})

	t.Run("zero-pages-is-error", func(t *testing.T) {
		readerPage := jestfulFixture(t, "reader-empty.html")
		iogRequested := false

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, ".iog") {
				iogRequested = true
			}
			fmt.Fprint(w, readerPage)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-411.html"})
		chap := &JestfulChapter{
			Chapter: Chapter{Number: 411, Title: "Chapter 411"},
			Slug:    "411",
		}

		got, err := m.FetchChapter(chap)
		if got != nil {
			t.Errorf("FetchChapter() = %+v, want nil chapter", got)
		}
		if err == nil {
			t.Fatal("FetchChapter() error = nil, want error")
		}
		if iogRequested {
			t.Error(".iog was requested without a chapter id")
		}

		var je *jestfulError
		if !errors.As(err, &je) {
			t.Fatalf("error type = %T, want *jestfulError", err)
		}
		want := srv.URL + "/bsaq-ao-ashi-raw-chapter-411.html"
		if je.Endpoint != want {
			t.Errorf("error endpoint = %q, want %q", je.Endpoint, want)
		}
		if !strings.Contains(err.Error(), "no page images") || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to say no page images and name %q", err, want)
		}
	})

	t.Run("both-sources-fail-typed-error", func(t *testing.T) {
		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "unavailable", http.StatusInternalServerError)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"})
		chap := &JestfulChapter{
			Chapter: Chapter{Number: 410, Title: "Chapter 410"},
			ID:      "337312",
			Slug:    "410",
		}

		_, err := m.FetchChapter(chap)
		if err == nil {
			t.Fatal("FetchChapter() error = nil, want error")
		}

		var je *jestfulError
		if !errors.As(err, &je) {
			t.Fatalf("error type = %T, want *jestfulError", err)
		}
		if want := srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"; je.Endpoint != want {
			t.Errorf("error endpoint = %q, want %q", je.Endpoint, want)
		}
		if !strings.Contains(err.Error(), ".iog") {
			t.Errorf("error = %q, want it to mention the .iog fallback", err)
		}
	})

	t.Run("no-hardcoded-slug", func(t *testing.T) {
		page := jestfulFixture(t, "reader-410.html")
		var readerPath string

		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			readerPath = r.URL.Path
			fmt.Fprint(w, page)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-other-manga-chapter-12.5.html"})
		chap := &JestfulChapter{
			Chapter: Chapter{Number: 12.5, Title: "Chapter 12.5"},
			Slug:    "12.5",
		}

		if _, err := m.FetchChapter(chap); err != nil {
			t.Fatalf("FetchChapter() error = %v", err)
		}
		if want := "/bsaq-other-manga-chapter-12.5.html"; readerPath != want {
			t.Errorf("fetched %q, want %q", readerPath, want)
		}
	})

	t.Run("invalid-chapter-type", func(t *testing.T) {
		m := NewJestful(&Grabber{URL: "https://jestful.net/bsaq-ao-ashi-raw-chapter-410.html"})
		_, err := m.FetchChapter(&Chapter{})
		if err == nil || !strings.Contains(err.Error(), "invalid chapter type") {
			t.Fatalf("FetchChapter() error = %v, want invalid chapter type", err)
		}
	})

	// A feed-supplied slug becomes a path segment, so anything that could
	// retarget the request (query, fragment, traversal) must be refused before
	// a single HTTP call is made.
	t.Run("invalid-number-is-refused-before-request", func(t *testing.T) {
		hits := 0
		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			hits++
			fmt.Fprintf(w, "<html><img class=reader-img src=%q></html>", srv1Image)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"})
		for _, bad := range []string{"../evil", "410?x=1", "410#frag", "410/1"} {
			chap := &JestfulChapter{
				Chapter: Chapter{Number: 410, Title: "Chapter 410"},
				Slug:    bad,
			}
			if _, err := m.FetchChapter(chap); err == nil {
				t.Fatalf("FetchChapter(slug=%q) returned no error", bad)
			}
		}
		if hits != 0 {
			t.Fatalf("server received %d requests, want 0 (validation must happen first)", hits)
		}
	})

	// Without a feed id there is nothing to build the .iog fragment URL from;
	// the error must say that instead of claiming .iog was empty.
	t.Run("empty-reader-without-id-explains-iog-not-attempted", func(t *testing.T) {
		srv := jestfulTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `<html><body>no images here</body></html>`)
		})

		m := NewJestful(&Grabber{URL: srv.URL + "/bsaq-ao-ashi-raw-chapter-410.html"})
		chap := &JestfulChapter{
			Chapter: Chapter{Number: 410, Title: "Chapter 410"},
			Slug:    "410",
		}
		_, err := m.FetchChapter(chap)
		if err == nil {
			t.Fatal("FetchChapter() returned no error")
		}
		if !strings.Contains(err.Error(), "not attempted") {
			t.Fatalf("error = %v, want the .iog-not-attempted explanation", err)
		}
	})
}

const srv1Image = "https://j4.jfimv2.xyz/images3/20250623/020_6858817d9b6f8.jpg"
