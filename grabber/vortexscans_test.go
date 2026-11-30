// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestVortexscansTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://vortexscans.org/series/archmage-curriculum", true},
		{"https://example.com/series/archmage-curriculum", false},
	}

	for _, c := range cases {
		v := NewVortexscans(&Grabber{URL: c.url})
		got, err := v.Test()
		if err != nil {
			t.Errorf("Test(%q) error = %v", c.url, err)
			continue
		}
		if got != c.want {
			t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
		}
	}
}

// vortexscansImplFixture reads a capture of the live site from the shared
// vortexscans testdata dir (fetched through the proxy the site requires; see
// MANIFEST.md there for URLs, dates and hashes). The happy-path cases use the
// real bodies on purpose: the API shape is what the adapter is written against.
func vortexscansImplFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "vortexscans", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(data)
}

// vortexscansImplRoute is a canned response: status 0 means 200.
type vortexscansImplRoute struct {
	status int
	body   string
}

// vortexscansImplStub serves canned bodies per request path and counts hits,
// so a test can prove that /api/post is requested once (cached) and that a
// failing step never went on to request the next one.
type vortexscansImplStub struct {
	*httptest.Server
	mu     sync.Mutex
	routes map[string]vortexscansImplRoute
	hits   map[string]int
}

func newVortexscansImplStub(t *testing.T, routes map[string]vortexscansImplRoute) *vortexscansImplStub {
	t.Helper()
	stub := &vortexscansImplStub{routes: routes, hits: map[string]int{}}
	stub.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stub.mu.Lock()
		stub.hits[r.URL.Path]++
		route, ok := stub.routes[r.URL.Path]
		stub.mu.Unlock()

		if !ok {
			http.NotFound(w, r)
			return
		}
		if route.status != 0 {
			w.WriteHeader(route.status)
		}
		_, _ = io.WriteString(w, route.body)
	}))
	t.Cleanup(stub.Close)
	return stub
}

func (s *vortexscansImplStub) hitsFor(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits[path]
}

func (s *vortexscansImplStub) seriesURL(slug string) string {
	return s.URL + "/series/" + slug
}

// TestVortexscansFetchTitleAndChaptersFromAPI covers the two API-backed
// methods against real /api/post and /api/chapters bodies: title from
// postTitle, every chapter (locked included) mapped from the array, ascending
// by number, with "Chapter <number>" for the empty titles the site sends.
func TestVortexscansFetchTitleAndChaptersFromAPI(t *testing.T) {
	stub := newVortexscansImplStub(t, map[string]vortexscansImplRoute{
		"/api/post":     {body: vortexscansImplFixture(t, "api-post-60-frames-ahead.json")},
		"/api/chapters": {body: vortexscansImplFixture(t, "api-chapters-60-frames-ahead.json")},
	})

	v := NewVortexscans(&Grabber{URL: stub.seriesURL("60-frames-ahead")})

	title, err := v.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle() err = %v", err)
	}
	if title != "60 Frames Ahead" {
		t.Errorf("FetchTitle() = %q, want %q", title, "60 Frames Ahead")
	}

	chapters, errs := v.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters() errs = %v", errs)
	}

	// the API lists them 6,4,3,2,1: the adapter must hand them over ascending
	wantNumbers := []float64{1, 2, 3, 4, 6}
	wantTitles := []string{"Chapter 1", "Chapter 2", "Chapter 3", "Chapter 4", "Chapter 6"}
	wantSlugs := []string{"chapter-1", "chapter-2", "chapter-3", "chapter-4", "chapter-6"}

	if len(chapters) != len(wantNumbers) {
		t.Fatalf("FetchChapters() = %d chapters, want %d: %+v", len(chapters), len(wantNumbers), chapters)
	}

	for i, want := range wantNumbers {
		c, ok := chapters[i].(*VortexChapter)
		if !ok {
			t.Fatalf("chapter %d is %T, want *VortexChapter", i, chapters[i])
		}
		if c.GetNumber() != want {
			t.Errorf("chapter %d number = %g, want %g", i, c.GetNumber(), want)
		}
		if c.GetTitle() != wantTitles[i] {
			t.Errorf("chapter %d title = %q, want %q", i, c.GetTitle(), wantTitles[i])
		}
		if c.Slug != wantSlugs[i] {
			t.Errorf("chapter %d slug = %q, want %q", i, c.Slug, wantSlugs[i])
		}
	}

	// the paid-early-access chapter stays in the list, with its API id
	locked := chapters[len(chapters)-1].(*VortexChapter)
	if locked.GetNumber() != 6 {
		t.Fatalf("last chapter number = %g, want the locked 6", locked.GetNumber())
	}
	if locked.ID != 48135 {
		t.Errorf("locked chapter id = %d, want 48135", locked.ID)
	}

	// FetchTitle already fetched /api/post; FetchChapters must reuse it
	if got := stub.hitsFor("/api/post"); got != 1 {
		t.Errorf("/api/post requests = %d, want 1 (cached)", got)
	}
	if got := stub.hitsFor("/api/chapters"); got != 1 {
		t.Errorf("/api/chapters requests = %d, want 1", got)
	}
}

// TestVortexscansFetchTitleErrors pins the three failure modes the spec calls
// out - non-200, undecodable body, missing post id (plus an empty title, which
// must not be reported as success) - and that each error names the request URL.
func TestVortexscansFetchTitleErrors(t *testing.T) {
	cases := []struct {
		name   string
		route  vortexscansImplRoute
		substr []string
	}{
		{
			name:   "http-500",
			route:  vortexscansImplRoute{status: http.StatusInternalServerError, body: "upstream exploded"},
			substr: []string{"500"},
		},
		{
			name:   "non-json",
			route:  vortexscansImplRoute{body: "<html><body>maintenance</body></html>"},
			substr: []string{"could not decode the post"},
		},
		{
			name:   "missing-post-id",
			route:  vortexscansImplRoute{body: `{"post":{"slug":"60-frames-ahead","postTitle":"60 Frames Ahead"},"totalChapterCount":5}`},
			substr: []string{"no post id"},
		},
		{
			name:   "missing-post-title",
			route:  vortexscansImplRoute{body: `{"post":{"id":732,"slug":"60-frames-ahead"},"totalChapterCount":5}`},
			substr: []string{"empty postTitle"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stub := newVortexscansImplStub(t, map[string]vortexscansImplRoute{"/api/post": c.route})
			v := NewVortexscans(&Grabber{URL: stub.seriesURL("60-frames-ahead")})

			title, err := v.FetchTitle()
			if err == nil {
				t.Fatalf("FetchTitle() = %q, nil; want an error", title)
			}
			want := append([]string{stub.URL + "/api/post?postSlug=60-frames-ahead"}, c.substr...)
			for _, s := range want {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("FetchTitle() err = %q, want it to contain %q", err, s)
				}
			}
		})
	}
}

// TestVortexscansFetchTitleNeedsSeriesSlug: the API is keyed by slug, so a URL
// without /series/<slug> must fail before any request instead of guessing.
func TestVortexscansFetchTitleNeedsSeriesSlug(t *testing.T) {
	v := NewVortexscans(&Grabber{URL: "https://vortexscans.org/"})

	if _, err := v.FetchTitle(); err == nil {
		t.Fatal("FetchTitle() err = nil, want a missing-slug error")
	} else if !strings.Contains(err.Error(), "could not find series slug in url") {
		t.Errorf("FetchTitle() err = %q, want a missing-slug error", err)
	}
}

// TestVortexscansFetchChaptersErrors pins that every way of getting no usable
// chapter list is an error (never empty-but-successful) and that a broken
// /api/post stops the flow before /api/chapters is requested.
func TestVortexscansFetchChaptersErrors(t *testing.T) {
	realPost := vortexscansImplFixture(t, "api-post-60-frames-ahead.json")

	truncated := `{"post":{"chapters":[` +
		`{"id":35252,"slug":"chapter-1","number":1,"title":""},` +
		`{"id":35253,"slug":"chapter-2","number":2,"title":""},` +
		`{"id":35254,"slug":"chapter-3","number":3,"title":""},` +
		`{"id":35255,"slug":"chapter-4","number":4,"title":""}]}}`

	withoutSlug := `{"post":{"chapters":[{"id":35252,"slug":"","number":1,"title":""}]}}`

	cases := []struct {
		name          string
		postBody      string
		chaptersRoute vortexscansImplRoute
		substr        []string
		noFetch       bool
	}{
		{
			name:          "missing-post-id",
			postBody:      `{"post":{"slug":"60-frames-ahead","postTitle":"60 Frames Ahead"}}`,
			chaptersRoute: vortexscansImplRoute{body: `{"post":{"chapters":[]}}`},
			substr:        []string{"no post id"},
			noFetch:       true,
		},
		{
			name:          "http-500",
			postBody:      realPost,
			chaptersRoute: vortexscansImplRoute{status: http.StatusInternalServerError, body: "upstream exploded"},
			substr:        []string{"500"},
		},
		{
			name:          "non-json",
			postBody:      realPost,
			chaptersRoute: vortexscansImplRoute{body: "<html><body>maintenance</body></html>"},
			substr:        []string{"could not decode the chapter list"},
		},
		{
			name:          "empty-array",
			postBody:      realPost,
			chaptersRoute: vortexscansImplRoute{body: `{"post":{"chapters":[]}}`},
			substr:        []string{"chapter list", "is empty"},
		},
		{
			name:          "truncated-array",
			postBody:      realPost, // advertises lastChapter chapter-6
			chaptersRoute: vortexscansImplRoute{body: truncated},
			substr:        []string{"incomplete", "chapter-6"},
		},
		{
			name:          "chapter-without-slug",
			postBody:      realPost,
			chaptersRoute: vortexscansImplRoute{body: withoutSlug},
			substr:        []string{"has no slug"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stub := newVortexscansImplStub(t, map[string]vortexscansImplRoute{
				"/api/post":     {body: c.postBody},
				"/api/chapters": c.chaptersRoute,
			})
			v := NewVortexscans(&Grabber{URL: stub.seriesURL("60-frames-ahead")})

			chapters, errs := v.FetchChapters()
			if len(errs) == 0 {
				t.Fatalf("FetchChapters() = %d chapters, no errors; want an error", len(chapters))
			}
			if len(chapters) != 0 {
				t.Errorf("FetchChapters() = %d chapters with %v, want none", len(chapters), errs)
			}
			for _, s := range append([]string{stub.URL}, c.substr...) {
				if !strings.Contains(errs[0].Error(), s) {
					t.Errorf("FetchChapters() err = %q, want it to contain %q", errs[0], s)
				}
			}
			if c.noFetch {
				if got := stub.hitsFor("/api/chapters"); got != 0 {
					t.Errorf("/api/chapters requests = %d, want 0 when the post id is missing", got)
				}
			}
		})
	}
}

// TestVortexscansFetchChapterPages: reader pages are still server rendered, so
// FetchChapter must keep parsing img[data-reader-page-image] through
// astroPlatform (30 real pages here, no cover/emote images counted).
func TestVortexscansFetchChapterPages(t *testing.T) {
	stub := newVortexscansImplStub(t, map[string]vortexscansImplRoute{
		"/series/60-frames-ahead/chapter-2": {body: vortexscansImplFixture(t, "reader-chapter-2.html")},
	})
	v := NewVortexscans(&Grabber{URL: stub.seriesURL("60-frames-ahead")})

	chapter, err := v.FetchChapter(&VortexChapter{
		AstroChapter: AstroChapter{Chapter: Chapter{Number: 2, Title: "Chapter 2"}, Slug: "chapter-2"},
		ID:           48136,
	})
	if err != nil {
		t.Fatalf("FetchChapter() err = %v", err)
	}

	if len(chapter.Pages) != 30 || chapter.PagesCount != 30 {
		t.Fatalf("FetchChapter() = %d pages (PagesCount %d), want 30", len(chapter.Pages), chapter.PagesCount)
	}
	for i, page := range chapter.Pages {
		if page.Number != int64(i+1) {
			t.Errorf("page %d number = %d", i, page.Number)
		}
		if !strings.HasPrefix(page.URL, "https://storage.vortexscans.org/") {
			t.Errorf("page %d url = %q, want a storage.vortexscans.org image", i, page.URL)
		}
	}
}

// TestVortexscansFetchChapterLockedReturnsError: a locked chapter serves 200
// with zero reader images. That must be a diagnosable error, never a
// successful zero-page chapter that would pack into an empty CBZ.
func TestVortexscansFetchChapterLockedReturnsError(t *testing.T) {
	stub := newVortexscansImplStub(t, map[string]vortexscansImplRoute{
		"/series/60-frames-ahead/chapter-6": {body: vortexscansImplFixture(t, "reader-chapter-6-locked.html")},
	})
	v := NewVortexscans(&Grabber{URL: stub.seriesURL("60-frames-ahead")})

	chapter, err := v.FetchChapter(&VortexChapter{
		AstroChapter: AstroChapter{Chapter: Chapter{Number: 6, Title: "Chapter 6"}, Slug: "chapter-6"},
		ID:           48135,
	})
	if err == nil {
		t.Fatalf("FetchChapter() = %+v, nil; want a locked-chapter error", chapter)
	}
	if chapter != nil {
		t.Errorf("FetchChapter() chapter = %+v with err %v, want nil", chapter, err)
	}
	for _, s := range []string{"no pages found", "locked"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("FetchChapter() err = %q, want it to contain %q", err, s)
		}
	}
}
