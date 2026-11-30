package grabber

// Independent acceptance tests for the vortexscans.org adapter (T-VORTEX-QA).
//
// They are intentionally offline: an httptest server serves the captured,
// sanitized payloads under grabber/testdata/vortexscans so the tests exercise
// the adapter's own same-origin API calls (spec §3) without a proxy.
//
// Acceptance basis: docs/site-integration/squads/vortexscans.org/site-spec.md
// §4.1 (title), §4.2 (chapters), §4.3 (reader DOM / locked chapter), §5.

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const (
	vqaSeriesPath = "/series/60-frames-ahead"
	vqaPostAPI    = "/api/post"
	vqaChapsAPI   = "/api/chapters"
)

func vqaFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "vortexscans", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(b)
}

type vqaRoute struct {
	status int
	body   string
}

// vqaServer is an httptest server that serves a fixed route table and counts
// requests per path, so tests can assert cache behaviour and call ordering.
type vqaServer struct {
	*httptest.Server

	mu   sync.Mutex
	hits map[string]int
}

func newVQAServer(t *testing.T, routes map[string]vqaRoute) *vqaServer {
	t.Helper()
	s := &vqaServer{hits: make(map[string]int)}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.hits[r.URL.Path]++
		s.mu.Unlock()

		route, ok := routes[r.URL.Path]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if route.status == 0 {
			route.status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(route.status)
		_, _ = w.Write([]byte(route.body))
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *vqaServer) hitsFor(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits[path]
}

func (s *vqaServer) site(t *testing.T) *Vortexscans {
	t.Helper()
	return NewVortexscans(&Grabber{URL: s.URL + vqaSeriesPath})
}

// The four title classes required by spec §5: a normal payload, a payload with
// no postTitle, an HTTP 500, and a non-JSON body. Every failure must name the
// request URL (spec §4.1) so the CLI diagnosis is actionable.
func TestVortexscansQAFetchTitle(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		body      string
		wantTitle string
		wantErr   bool
		errParts  []string
	}{
		{
			name:      "normal",
			status:    http.StatusOK,
			body:      vqaFixture(t, "api-post-60-frames-ahead.json"),
			wantTitle: "60 Frames Ahead",
		},
		{
			name:     "missing postTitle",
			status:   http.StatusOK,
			body:     vqaFixture(t, "api-post-missing-title.json"),
			wantErr:  true,
			errParts: []string{"postTitle"},
		},
		{
			name:     "http 500",
			status:   http.StatusInternalServerError,
			body:     "",
			wantErr:  true,
			errParts: []string{"500"},
		},
		{
			name:     "non-json body",
			status:   http.StatusOK,
			body:     vqaFixture(t, "api-post-malformed.json"),
			wantErr:  true,
			errParts: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newVQAServer(t, map[string]vqaRoute{
				vqaPostAPI: {status: tc.status, body: tc.body},
			})
			site := srv.site(t)

			title, err := site.FetchTitle()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("FetchTitle() error = %v, want nil", err)
				}
				if title != tc.wantTitle {
					t.Fatalf("FetchTitle() = %q, want %q", title, tc.wantTitle)
				}
				return
			}

			if err == nil {
				t.Fatalf("FetchTitle() = %q, want an error", title)
			}
			if !strings.Contains(err.Error(), srv.URL) {
				t.Errorf("FetchTitle() error must include the request URL %q, got: %v", srv.URL, err)
			}
			for _, part := range tc.errParts {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("FetchTitle() error must mention %q, got: %v", part, err)
				}
			}
		})
	}
}

// The /api/chapters array is the truth (spec §3): 5 entries today, numbers
// {1,2,3,4,6} (chapter-5 does not exist upstream), ascending order (spec §4.2),
// empty titles falling back to "Chapter <number>", ids mapped, locked chapter
// retained.
func TestVortexscansQAFetchChapters(t *testing.T) {
	srv := newVQAServer(t, map[string]vqaRoute{
		vqaPostAPI:  {body: vqaFixture(t, "api-post-60-frames-ahead.json")},
		vqaChapsAPI: {body: vqaFixture(t, "api-chapters-60-frames-ahead.json")},
	})
	site := srv.site(t)

	if _, err := site.FetchTitle(); err != nil {
		t.Fatalf("FetchTitle() error = %v", err)
	}

	chapters, errs := site.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors = %v", errs)
	}
	if len(chapters) != 5 {
		t.Fatalf("FetchChapters() returned %d chapters, want 5 (the /api/chapters array length)", len(chapters))
	}

	wantNumbers := []float64{1, 2, 3, 4, 6}
	wantSlugs := []string{"chapter-1", "chapter-2", "chapter-3", "chapter-4", "chapter-6"}
	wantIDs := []int{35252, 35256, 35265, 35257, 48135}
	for i := range wantNumbers {
		num := chapters[i].GetNumber()
		if num != wantNumbers[i] {
			t.Errorf("chapters[%d].GetNumber() = %v, want %v (spec §4.2: ascending by number)", i, num, wantNumbers[i])
		}
		title := chapters[i].GetTitle()
		wantTitle := fmt.Sprintf("Chapter %g", wantNumbers[i])
		if title != wantTitle {
			t.Errorf("chapters[%d].GetTitle() = %q, want fallback %q", i, title, wantTitle)
		}

		vc, ok := chapters[i].(*VortexChapter)
		if !ok {
			t.Fatalf("chapters[%d] has type %T, want *VortexChapter", i, chapters[i])
		}
		if vc.Slug != wantSlugs[i] {
			t.Errorf("chapters[%d].Slug = %q, want %q", i, vc.Slug, wantSlugs[i])
		}
		if vc.ID != wantIDs[i] {
			t.Errorf("chapters[%d].ID = %d, want %d", i, vc.ID, wantIDs[i])
		}
	}

	// The locked early-access chapter must not be dropped from the listing
	// (spec §4.2 "锁章保留") even though FetchChapter on it fails (spec §4.3).
	if last := chapters[len(chapters)-1]; last.GetNumber() != 6 {
		t.Errorf("locked chapter-6 missing from listing: last number = %v", last.GetNumber())
	}

	// Title and chapters must share the /api/post response (adapter caches it).
	if got := srv.hitsFor(vqaPostAPI); got != 1 {
		t.Errorf("GET /api/post hit %d times, want 1 (FetchTitle+FetchChapters cache)", got)
	}
	if got := srv.hitsFor(vqaChapsAPI); got != 1 {
		t.Errorf("GET /api/chapters hit %d times, want 1", got)
	}
}

// An empty chapter array is a data anomaly, not a valid chapterless series: it
// must be reported as an error instead of silently succeeding with 0 chapters.
func TestVortexscansQAFetchChaptersEmptyListErrors(t *testing.T) {
	srv := newVQAServer(t, map[string]vqaRoute{
		vqaPostAPI:  {body: vqaFixture(t, "api-post-60-frames-ahead.json")},
		vqaChapsAPI: {body: vqaFixture(t, "api-chapters-empty.json")},
	})
	site := srv.site(t)

	chapters, errs := site.FetchChapters()
	if len(errs) == 0 {
		t.Fatalf("FetchChapters() with empty array returned %d chapters and no error; want an error", len(chapters))
	}
	if len(chapters) != 0 {
		t.Errorf("FetchChapters() with empty array returned %d chapters, want 0", len(chapters))
	}
	joined := strings.Join(vqaErrs(errs), "; ")
	if !strings.Contains(joined, "empty") && !strings.Contains(joined, "chapter list") {
		t.Errorf("empty-chapter error should explain the empty list, got: %s", joined)
	}
	if !strings.Contains(joined, srv.URL) {
		t.Errorf("empty-chapter error must include the /api/chapters URL, got: %s", joined)
	}
}

// post.id is required to call /api/chapters; without it the adapter must fail
// with the /api/post URL and must not issue a /api/chapters request.
func TestVortexscansQAFetchChaptersMissingPostIDErrors(t *testing.T) {
	srv := newVQAServer(t, map[string]vqaRoute{
		vqaPostAPI:  {body: vqaFixture(t, "api-post-missing-id.json")},
		vqaChapsAPI: {body: vqaFixture(t, "api-chapters-60-frames-ahead.json")},
	})
	site := srv.site(t)

	chapters, errs := site.FetchChapters()
	if len(errs) == 0 {
		t.Fatalf("FetchChapters() without post.id returned %d chapters and no error; want an error", len(chapters))
	}
	joined := strings.Join(vqaErrs(errs), "; ")
	if !strings.Contains(joined, "post id") {
		t.Errorf("missing-post.id error should mention the missing post id, got: %s", joined)
	}
	if !strings.Contains(joined, srv.URL) {
		t.Errorf("missing-post.id error must include the /api/post URL %q, got: %s", srv.URL, joined)
	}
	if got := srv.hitsFor(vqaChapsAPI); got != 0 {
		t.Errorf("GET /api/chapters hit %d times after missing post.id, want 0", got)
	}
}

// spec §3: totalChapterCount must not be treated as the truth. A stale/high
// count (the design draft mentions 119) with a valid 5-entry array must return
// those 5 chapters, not a spurious "incomplete" error.
func TestVortexscansQAFetchChaptersStaleTotalCount(t *testing.T) {
	post := strings.Replace(
		vqaFixture(t, "api-post-60-frames-ahead.json"),
		`"totalChapterCount":5`,
		`"totalChapterCount":119`,
		1,
	)
	if post == vqaFixture(t, "api-post-60-frames-ahead.json") {
		t.Fatal("fixture rewrite failed: totalChapterCount not found")
	}

	srv := newVQAServer(t, map[string]vqaRoute{
		vqaPostAPI:  {body: post},
		vqaChapsAPI: {body: vqaFixture(t, "api-chapters-60-frames-ahead.json")},
	})
	site := srv.site(t)

	chapters, errs := site.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() with stale totalChapterCount=119 returned errors %v; the array of %d is authoritative", errs, len(chapters))
	}
	if len(chapters) != 5 {
		t.Fatalf("FetchChapters() = %d chapters, want 5 (array is truth, spec §3)", len(chapters))
	}
}

// A locked chapter page renders zero reader images; the adapter must surface an
// error (spec §4.3), never a successful 0-page chapter.
func TestVortexscansQAFetchChapterLockedErrors(t *testing.T) {
	srv := newVQAServer(t, map[string]vqaRoute{
		"/series/60-frames-ahead/chapter-6": {body: vqaFixture(t, "reader-chapter-6-locked.html")},
	})
	site := srv.site(t)

	locked := &VortexChapter{
		AstroChapter: AstroChapter{
			Chapter: Chapter{Number: 6, Title: "Chapter 6"},
			Slug:    "chapter-6",
		},
		ID: 48135,
	}
	chapter, err := site.FetchChapter(locked)
	if err == nil {
		t.Fatalf("FetchChapter(locked) = %+v, want an error (0 reader images means locked)", chapter)
	}
	if chapter != nil {
		t.Errorf("FetchChapter(locked) returned a chapter %+v alongside the error, want nil", chapter)
	}
	msg := err.Error()
	if !strings.Contains(msg, "no pages found") {
		t.Errorf("locked-chapter error should explain the missing pages, got: %v", err)
	}
	if !strings.Contains(msg, "vortexscans") {
		t.Errorf("locked-chapter error should be attributable to the site, got: %v", err)
	}
}

// The reader DOM parsing (spec §4.3) is inherited, not rewritten: the captured
// reader page must yield 30 pages numbered 1..30, matching the page count of the
// /api/chapter payload captured independently.
func TestVortexscansQAFetchChapterUnlocked(t *testing.T) {
	srv := newVQAServer(t, map[string]vqaRoute{
		"/series/60-frames-ahead/chapter-2": {body: vqaFixture(t, "reader-chapter-2.html")},
	})
	site := srv.site(t)

	chapter, err := site.FetchChapter(&VortexChapter{
		AstroChapter: AstroChapter{
			Chapter: Chapter{Number: 2, Title: "Chapter 2"},
			Slug:    "chapter-2",
		},
		ID: 35256,
	})
	if err != nil {
		t.Fatalf("FetchChapter(chapter-2) error = %v", err)
	}
	if chapter.PagesCount != 30 {
		t.Fatalf("FetchChapter(chapter-2).PagesCount = %d, want 30", chapter.PagesCount)
	}
	if len(chapter.Pages) != 30 {
		t.Fatalf("FetchChapter(chapter-2) returned %d pages, want 30", len(chapter.Pages))
	}
	for i, page := range chapter.Pages {
		if page.Number != int64(i+1) {
			t.Errorf("pages[%d].Number = %d, want %d", i, page.Number, i+1)
		}
		if !strings.HasPrefix(page.URL, "https://storage.vortexscans.org/") {
			t.Errorf("pages[%d].URL = %q, want an image on storage.vortexscans.org", i, page.URL)
		}
	}
}

// The URL must contain /series/<slug>; otherwise there is no way to build the
// same-origin /api/post request and the adapter must say so (also the mutation
// target "remove slug validation").
func TestVortexscansQAMissingSeriesSlugErrors(t *testing.T) {
	srv := newVQAServer(t, map[string]vqaRoute{
		vqaPostAPI: {body: vqaFixture(t, "api-post-60-frames-ahead.json")},
	})
	site := NewVortexscans(&Grabber{URL: srv.URL + "/manga/not-a-series"})

	_, err := site.FetchTitle()
	if err == nil {
		t.Fatal("FetchTitle() on a non-/series/ URL returned no error, want a slug error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "slug") {
		t.Errorf("missing-series-slug error should mention the slug, got: %v", err)
	}
	if got := srv.hitsFor(vqaPostAPI); got != 0 {
		t.Errorf("GET /api/post hit %d times without a series slug, want 0", got)
	}
}

func vqaErrs(errs []error) []string {
	out := make([]string, 0, len(errs))
	for _, err := range errs {
		out = append(out, err.Error())
	}
	return out
}
