// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/elboletaire/manga-downloader/profile"
)

// swapAdapterConstructor replaces one registry constructor for the duration of
// a test. Tests in this package do not run in parallel, so mutating the
// package-level slice is safe as long as the returned restore func runs.
func swapAdapterConstructor(t *testing.T, id string, newFn func(*Grabber) Site) func() {
	t.Helper()
	saved := append([]Adapter(nil), adapters...)
	for i := range adapters {
		if adapters[i].ID == id {
			adapters[i].New = newFn
			return func() { adapters = saved }
		}
	}
	t.Fatalf("adapter %q not found in registry", id)
	return func() {}
}

// urlOnlyTestSite is a minimal Site whose Test only inspects the URL, like
// mangadex.Test does. It lets the fetch-count test inject a URL-only winner at
// a known registry position without depending on a real site. Grabber already
// supplies the flag/format accessors; only the fetch and Test methods are stubs.
type urlOnlyTestSite struct{ *Grabber }

func (s *urlOnlyTestSite) Test() (bool, error) { return true, nil }

func (s *urlOnlyTestSite) FetchChapters() (Filterables, []error) { return nil, nil }

func (s *urlOnlyTestSite) FetchChapter(Filterable) (*Chapter, error) { return nil, nil }

func (s *urlOnlyTestSite) FetchTitle() (string, error) { return "", nil }

// TestIdentifySitePlainHTMLNeverPreemptsFamily is the red-if-reverted test for
// P13 D-46: an enabled Madara profile claims a host whose page also matches
// plain-html's table, so a single-pass order (plain-html #37 before the profile
// adapters #50-53) would return *PlainHTML instead of *ProfileAdapter.
func TestIdentifySitePlainHTMLNeverPreemptsFamily(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body>
<h1>Fixture Manga</h1>
<ul>
<li class="wp-manga-chapter"><a href="/series/one/1/">Chapter 1</a></li>
<li class="wp-manga-chapter"><a href="/series/one/2/">Chapter 2</a></li>
</ul>
</body></html>`))
	}))
	defer srv.Close()

	set := profileSet(srv.URL, profile.FamilyMadara)
	restore := swapAdapterConstructor(t, "profile-madara", func(g *Grabber) Site {
		return NewProfileAdapterFromSet(g, profile.FamilyMadara, set)
	})
	defer restore()

	g := &Grabber{URL: srv.URL + "/series/one/", Settings: &Settings{}}
	site, errs := g.IdentifySite()
	if len(errs) > 0 {
		t.Logf("IdentifySite collected non-fatal errors: %v", errs)
	}
	adapter, ok := site.(*ProfileAdapter)
	if !ok {
		t.Fatalf("IdentifySite returned %T, want *ProfileAdapter for the enabled Madara profile", site)
	}
	if adapter.family != profile.FamilyMadara {
		t.Fatalf("profile family = %q, want %q", adapter.family, profile.FamilyMadara)
	}
}

// TestIdentifySitePlainHTMLFallbackStillWorks proves the two-pass split does
// not drop the 27 plain-html domains: with no family profile and no native
// adapter accepting the host, the page must still be served by *PlainHTML.
func TestIdentifySitePlainHTMLFallbackStillWorks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body>
<h1>Fallback Manga</h1>
<div id="chapters"><a href="/read/one/1"><span class="text-sm truncate">Chapter 1</span></a></div>
</body></html>`))
	}))
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/read/one/", Settings: &Settings{}}
	site, errs := g.IdentifySite()
	if len(errs) > 0 {
		t.Logf("IdentifySite collected non-fatal errors: %v", errs)
	}
	if _, ok := site.(*PlainHTML); !ok {
		t.Fatalf("IdentifySite returned %T, want *PlainHTML fallback", site)
	}
}

// TestIdentifySitePassOneSkipsPlainHTMLFetch asserts that pass 1 never runs
// plain-html: with a URL-only adapter at mangadex's registry position (after
// plain-html), IdentifySite must return it without a single request reaching
// the page server. If plain-html ran in pass 1, its unconditional fetch would
// be observable here and it would win with the wp-manga-chapter row.
func TestIdentifySitePassOneSkipsPlainHTMLFetch(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		_, _ = w.Write([]byte(`<html><body>
<h1>Fetch Count</h1>
<ul><li class="wp-manga-chapter"><a href="/series/one/1/">Chapter 1</a></li></ul>
</body></html>`))
	}))
	defer srv.Close()

	// mangadex.Test is URL-only; inject that shape at the real registry
	// position (after plain-html) so a reverted single pass would hit
	// plain-html first.
	restore := swapAdapterConstructor(t, "mangadex", func(g *Grabber) Site {
		return &urlOnlyTestSite{Grabber: g}
	})
	defer restore()

	g := &Grabber{URL: srv.URL + "/series/one/", Settings: &Settings{}}
	site, _ := g.IdentifySite()
	if _, ok := site.(*urlOnlyTestSite); !ok {
		t.Fatalf("IdentifySite returned %T, want the URL-only adapter", site)
	}
	if n := atomic.LoadInt32(&requests); n != 0 {
		t.Fatalf("plain-html performed %d page fetch(es) during pass 1; it must only run as the last resort", n)
	}
}
