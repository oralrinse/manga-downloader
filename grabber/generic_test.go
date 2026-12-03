// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/elboletaire/manga-downloader/profile"
)

func profileSet(base, family string) *profile.Set {
	p := profile.Profile{
		SchemaVersion:       1,
		ID:                  "fixture-" + family,
		Family:              family,
		Domains:             []string{"127.0.0.1"},
		BaseURL:             base,
		Metadata:            profile.Metadata{Name: "Fixture", Language: "en"},
		License:             "test-fixture",
		AuthorizationStatus: profile.AuthTestFixture,
		VerificationStatus:  profile.VerifyFixture,
		Enabled:             true,
	}
	p = p.Normalized()
	p.Limits.AllowPrivateHosts = true
	return &profile.Set{SchemaVersion: 1, Profiles: []profile.Profile{p}}
}

func newTestAdapter(t *testing.T, base, family, pageURL string) *ProfileAdapter {
	t.Helper()
	g := &Grabber{URL: pageURL, Settings: &Settings{MaxConcurrency: MaxConcurrency{Chapters: 2, Pages: 2}}}
	return newProfileAdapter(g, family, profileSet(base, family), nil)
}

func TestProfileAdapterImageRedirectPolicy(t *testing.T) {
	set := profileSet("https://example.com", profile.FamilyMadara)
	a := newProfileAdapter(&Grabber{URL: "https://example.com/manga/one/", Settings: &Settings{}}, profile.FamilyMadara, set, nil)
	a.prof = set.Profiles[0]
	a.prof.Limits.AllowPrivateHosts = false
	private, _ := url.Parse("http://127.0.0.1/secret.png")
	if err := a.ValidateRedirect(private); err == nil {
		t.Fatal("private redirect target was accepted")
	}
	public, _ := url.Parse("https://cdn.example.com/page.png")
	if err := a.ValidateRedirect(public); err != nil {
		t.Fatalf("public redirect rejected: %v", err)
	}
	if a.MaxRedirects() != 3 {
		t.Fatalf("MaxRedirects = %d", a.MaxRedirects())
	}
}

func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/one/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><head><meta property="og:title" content="Fixture Manga"></head><body>
<h1>Fixture Manga</h1>
<ul>
<li class="wp-manga-chapter"><a href="/manga/one/1/">Chapter 1</a></li>
<li class="wp-manga-chapter"><a href="/manga/one/2/">Chapter 2</a></li>
<li class="wp-manga-chapter"><a href="/manga/one/1/">Chapter 1 duplicate</a></li>
</ul></body></html>`))
	})
	mux.HandleFunc("/manga/one/1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body>
<div class="reading-content"><div class="page-break no-gaps"><img data-src="/img/1.jpg"></div><div class="page-break no-gaps"><img src="/img/2.jpg"></div></div>
</body></html>`))
	})
	return httptest.NewServer(mux)
}

func TestProfileAdapterMadara(t *testing.T) {
	srv := fixtureServer(t)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMadara, srv.URL+"/manga/one/")
	ok, err := a.Test()
	if err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	title, err := a.FetchTitle()
	if err != nil || title != "Fixture Manga" {
		t.Fatalf("title = %q, %v", title, err)
	}
	chapters, errs := a.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("chapter errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("chapters = %d, want 2 (duplicates deduped)", len(chapters))
	}
	if chapters[0].GetNumber() != 1 {
		t.Fatalf("chapter number = %v", chapters[0].GetNumber())
	}
	ch, err := a.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if ch.PagesCount != 2 {
		t.Fatalf("pages = %d, want 2", ch.PagesCount)
	}
	if want := srv.URL + "/img/1.jpg"; ch.Pages[0].URL != want {
		t.Fatalf("page url = %q, want %q", ch.Pages[0].URL, want)
	}
}

// TestProfileAdapterMangaReaderKotatsuMarkup pins the Kotatsu MangaReaderParser
// contract (upstream MangaReaderParser.kt): chapters live in #chapterlist > ul >
// li and images in div#readerarea. Chapter URLs may be flat and unrelated to the
// series path, and .pagination links are reader chrome, not page evidence.
func TestProfileAdapterMangaReaderKotatsuMarkup(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/ugly-wife/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>MR Manga</h1>
<div class="eplister" id="chapterlist"><ul>
<li data-num="60"><div class="chbox"><div class="eph-num"><a href="/ugly-wife-chapter-60/"><span class="chapternum">Chapter 60</span></a></div></div></li>
<li data-num="59"><div class="chbox"><div class="eph-num"><a href="/ugly-wife-chapter-59/"><span class="chapternum">Chapter 59</span></a></div></div></li>
</ul></div>`))
	})
	mux.HandleFunc("/ugly-wife-chapter-60/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<div id="readerarea">
<img src="/wp-content/uploads/manga/60-1.jpg"><img src="/wp-content/uploads/manga/60-2.jpg">
</div><div class="pagination"><a href="/ugly-wife-chapter-60/?page=2">2</a></div>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMangaReader, srv.URL+"/manga/ugly-wife/")
	ok, err := a.Test()
	if err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, errs := a.FetchChapters()
	if len(errs) != 0 || len(chapters) != 2 {
		t.Fatalf("chapters = %d, errs = %v, want 2", len(chapters), errs)
	}
	if chapters[0].GetNumber() != 60 {
		t.Fatalf("chapter number = %v, want 60", chapters[0].GetNumber())
	}
	ch, err := a.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if ch.PagesCount != 2 {
		t.Fatalf("pages = %d, want 2 (pagination links are not pages)", ch.PagesCount)
	}
}

func TestProfileAdapterMangaThemesia(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/x/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1 class="entry-title">Themesia Manga</h1>
<div id="chapterlist"><ul><li><a href="/manga/x/1/">Chapter 1</a></li></ul></div>`))
	})
	mux.HandleFunc("/manga/x/1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<div id="readerarea"><img data-src="/t1.jpg"><img data-src="/t1.jpg"><img src="/t2.jpg"></div>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMangaThemesia, srv.URL+"/manga/x/")
	ok, err := a.Test()
	if err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, _ := a.FetchChapters()
	ch, err := a.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if ch.PagesCount != 2 {
		t.Fatalf("pages = %d, want 2 (duplicate image deduped)", ch.PagesCount)
	}
}

func TestProfileAdapterEmptyListing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>Nothing</h1>`))
	}))
	defer srv.Close()
	a := newTestAdapter(t, srv.URL, profile.FamilyMadara, srv.URL+"/manga/one/")
	ok, err := a.Test()
	if err == nil || ok {
		t.Fatalf("empty listing accepted: %v %v", ok, err)
	}
	if !strings.Contains(err.Error(), "no chapters found") {
		t.Fatalf("err = %v, want no chapters found", err)
	}
	if _, err := a.FetchChapters(); err == nil {
		t.Fatal("FetchChapters without a listing should error")
	}
}

// TestProfileAdapterRecognisesAdultProfile pins the P25.1 decision: an adult
// label must not make a profile invisible to identification. Whether the
// profile may be used is decided at activation time, not here, so the same
// markup that identifies a general site identifies an adult one.
func TestProfileAdapterRecognisesAdultProfile(t *testing.T) {
	srv := fixtureServer(t)
	defer srv.Close()
	set := profileSet(srv.URL, profile.FamilyMadara)
	set.Profiles[0].Metadata.NSFW = true
	set.Profiles[0].Metadata.ContentRating = "ADULT"
	set.Profiles[0].Metadata.AgeGate = "SELF_ATTEST"
	g := &Grabber{URL: srv.URL + "/manga/one/", Settings: &Settings{}}
	a := newProfileAdapter(g, profile.FamilyMadara, set, nil)
	ok, err := a.Test()
	if err != nil {
		t.Fatalf("adult profile failed identification: %v", err)
	}
	if !ok {
		t.Fatal("adult profile not recognised")
	}
	if a.prof.Metadata.Rating() != "ADULT" {
		t.Fatalf("rating = %q, want ADULT", a.prof.Metadata.Rating())
	}
	if a.prof.Metadata.Gate() != "SELF_ATTEST" {
		t.Fatalf("age gate = %q, want SELF_ATTEST", a.prof.Metadata.Gate())
	}
}

func TestProfileAdapterBodyLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", 64<<10)))
	}))
	defer srv.Close()
	set := profileSet(srv.URL, profile.FamilyMadara)
	set.Profiles[0].Limits.MaxBodyBytes = 1024
	g := &Grabber{URL: srv.URL + "/manga/one/", Settings: &Settings{}}
	a := newProfileAdapter(g, profile.FamilyMadara, set, nil)
	if _, err := a.Test(); err == nil {
		t.Fatal("oversized body accepted")
	}
}

func TestProfileAdapterTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1500 * time.Millisecond)
		_, _ = w.Write([]byte(`<h1>x</h1>`))
	}))
	defer srv.Close()
	set := profileSet(srv.URL, profile.FamilyMadara)
	set.Profiles[0].Limits.TimeoutSeconds = 1
	g := &Grabber{URL: srv.URL + "/manga/one/", Settings: &Settings{}}
	a := newProfileAdapter(g, profile.FamilyMadara, set, nil)
	start := time.Now()
	if _, err := a.Test(); err == nil {
		t.Fatal("timeout not enforced")
	}
	if time.Since(start) > 1400*time.Millisecond {
		t.Fatal("request exceeded configured timeout by too much")
	}
}

// TestProfileAdapterMadaraStyleList fetches a paged Madara chapter exactly
// once with ?style=list and then parses the whole chapter from that response.
// Other query parameters on the paged URL must survive the rewrite, and the
// style-list response's relative images must resolve against the URL that was
// actually fetched.
func TestProfileAdapterMadaraStyleList(t *testing.T) {
	var pagedRequests, listRequests int
	var listQuery url.Values
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/one/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>x</h1><li class="wp-manga-chapter"><a href="/manga/one/1/?token=abc">Chapter 1</a></li>`))
	})
	mux.HandleFunc("/manga/one/1/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("style") == "list" {
			listRequests++
			listQuery = r.URL.Query()
			if r.URL.Query().Get("token") != "abc" {
				t.Errorf("style=list rewrite dropped token: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`<div class="reading-content"><img src="1.png"><img src="2.png"><img src="3.png"></div>`))
			return
		}
		pagedRequests++
		_, _ = w.Write([]byte(`<div class="reading-content"><img src="1.png"></div>
<select id="single-pager"><option data-redirect="/manga/one/2/">2</option></select>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	set := profileSet(srv.URL, profile.FamilyMadara)
	set.Profiles[0].Limits.MaxImages = 2
	g := &Grabber{URL: srv.URL + "/manga/one/", Settings: &Settings{}}
	a := newProfileAdapter(g, profile.FamilyMadara, set, nil)
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, _ := a.FetchChapters()
	ch, err := a.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if pagedRequests != 1 || listRequests != 1 {
		t.Fatalf("paged requests = %d, list requests = %d; want 1 and 1 (the #single-pager dropdown must not be walked)", pagedRequests, listRequests)
	}
	if ch.PagesCount != 2 {
		t.Fatalf("pages = %d, want 2 (MaxImages cap)", ch.PagesCount)
	}
	if want := srv.URL + "/manga/one/1/1.png"; ch.Pages[0].URL != want {
		t.Fatalf("page url = %q, want %q (relative to the style=list URL)", ch.Pages[0].URL, want)
	}
	if got := listQuery.Get("style"); got != "list" {
		t.Fatalf("style = %q", got)
	}
}

func TestProfileAdapterSearch(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("s") != "manga" {
			return
		}
		_, _ = w.Write([]byte(`<div class="item"><a href="/manga/a/">A Manga</a></div>
<div class="item"><a href="/manga/b/">B Manga</a></div>`))
	})
	mux.HandleFunc("/manga/one/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>x</h1><li class="wp-manga-chapter"><a href="/manga/one/1/">Chapter 1</a></li>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	set := profileSet(srv.URL, profile.FamilyMadara)
	set.Profiles[0].Selectors.SearchItem = ".item"
	set.Profiles[0].Selectors.SearchTitle = "a"
	g := &Grabber{URL: srv.URL + "/manga/one/", Settings: &Settings{}}
	a := newProfileAdapter(g, profile.FamilyMadara, set, nil)
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	results, err := a.Search("manga", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].Title != "A Manga" {
		t.Fatalf("unexpected results: %+v", results)
	}
	if results[0].URL != srv.URL+"/manga/a/" {
		t.Fatalf("unresolved result URL: %s", results[0].URL)
	}
}

// foolslideFixture serves the FoolSlide shape: an HTML chapter list on the
// series page and a `var pages = [...]` JSON manifest on the reader page.
func foolslideFixture(t *testing.T, manifest string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/fs/series/one/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><h1 class="title">Fool Manga</h1>
<div class="list"><div class="group">
<div class="element"><div class="title"><a href="/fs/read/1/" title="Vol.1 Chapter 1">Chapter 1</a></div><div class="meta_r">by Team, 2024.01.02</div></div>
<div class="element"><div class="title"><a href="/fs/read/2/" title="Vol.1 Chapter 2">Chapter 2</a></div><div class="meta_r">by Team, 2024.01.03</div></div>
<div class="element"><div class="title"><a href="/fs/read/1/" title="Vol.1 Chapter 1 duplicate">Chapter 1 duplicate</a></div><div class="meta_r">by Team, 2024.01.02</div></div>
</div></div></body></html>`))
	})
	mux.HandleFunc("/fs/read/1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><script>` + manifest + `</script></body></html>`))
	})
	mux.HandleFunc("/search/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("search method = %s, want POST", r.Method)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("search form: %v", err)
			return
		}
		if got := r.Form.Get("search"); got != "火影" {
			t.Errorf("search field = %q, want 火影", got)
		}
		_, _ = w.Write([]byte(`<div class="group"><a href="/fs/series/two/" title="火影">火影</a></div>`))
	})
	return httptest.NewServer(mux)
}

func TestProfileAdapterFoolSlidePagesJSON(t *testing.T) {
	manifest := `var pages = [{"id":1,"url":"\/img\/1.png"},{"id":2,"url":"/img/2.png"},{"id":3,"url":"/img/2.png"},{"id":4,"url":"/img/page with space.png"}];`
	srv := foolslideFixture(t, manifest)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyFoolSlide, srv.URL+"/fs/series/one/")
	ok, err := a.Test()
	if err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	title, err := a.FetchTitle()
	if err != nil || title != "Fool Manga" {
		t.Fatalf("title = %q, %v", title, err)
	}
	chapters, errs := a.FetchChapters()
	if len(errs) != 0 || len(chapters) != 2 {
		t.Fatalf("chapters = %d errors %v, want 2 unique", len(chapters), errs)
	}
	if chapters[0].GetNumber() != 1 || chapters[1].GetNumber() != 2 {
		t.Fatalf("chapter numbers = %v, %v", chapters[0].GetNumber(), chapters[1].GetNumber())
	}
	ch, err := a.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if ch.PagesCount != 3 {
		t.Fatalf("pages = %d, want 3 (duplicate deduped)", ch.PagesCount)
	}
	if ch.Pages[0].URL != srv.URL+"/img/1.png" {
		t.Fatalf("page url = %q", ch.Pages[0].URL)
	}
	if !strings.Contains(ch.Pages[2].URL, "page%20with%20space.png") {
		t.Fatalf("spaces not escaped: %q", ch.Pages[2].URL)
	}
}

func TestProfileAdapterFoolSlideSearchPOST(t *testing.T) {
	srv := foolslideFixture(t, `var pages = [{"url":"/img/1.png"}];`)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyFoolSlide, srv.URL+"/fs/series/one/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	results, err := a.Search("火影", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Title != "火影" {
		t.Fatalf("results = %+v", results)
	}
	if results[0].URL != srv.URL+"/fs/series/two/" {
		t.Fatalf("result URL = %q", results[0].URL)
	}
	if results[0].Language != "en" || results[0].Family != profile.FamilyFoolSlide {
		t.Fatalf("result metadata = %+v", results[0])
	}
}

func TestProfileAdapterFoolSlideSearchPathOverride(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/slide/search/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("search method = %s, want POST", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("search form: %v", err)
		}
		if got := r.Form.Get("search"); got != "火影" {
			t.Errorf("search field = %q, want 火影", got)
		}
		_, _ = w.Write([]byte(`<div class="list"><div class="group"><div class="title"><a href="/fs/series/two/" title="火影">火影</a></div></div></div>`))
	})
	mux.HandleFunc("/fs/series/one/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1 class="title">Fool Manga</h1><div class="list"><div class="group">
<div class="element"><div class="title"><a href="/fs/read/1/" title="Vol.1 Chapter 1">Chapter 1</a></div></div>
</div></div>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	set := profileSet(srv.URL, profile.FamilyFoolSlide)
	set.Profiles[0].Selectors.SearchPath = "slide/search/"
	g := &Grabber{URL: srv.URL + "/fs/series/one/", Settings: &Settings{}}
	a := newProfileAdapter(g, profile.FamilyFoolSlide, set, nil)
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}

	results, err := a.Search("火影", 1)
	if err != nil {
		t.Fatalf("prefixed search path failed: %v", err)
	}
	if len(results) != 1 || results[0].Title != "火影" {
		t.Fatalf("results = %+v", results)
	}

	// A26: page>1 must report the missing capability, never silently repeat
	// page 1 as if it were new results.
	if _, err := a.Search("火影", 2); err != ErrSearchNoPagination {
		t.Fatalf("page 2 error = %v, want ErrSearchNoPagination", err)
	}
}

func TestProfileAdapterFoolSlideMissingManifest(t *testing.T) {
	srv := foolslideFixture(t, `var somethingElse = 1;`)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyFoolSlide, srv.URL+"/fs/series/one/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, _ := a.FetchChapters()
	if _, err := a.FetchChapter(chapters[0]); err == nil || !strings.Contains(err.Error(), "page manifest not found") {
		t.Fatalf("err = %v, want page manifest not found", err)
	}
}

func TestProfileAdapterFoolSlideMalformedManifest(t *testing.T) {
	srv := foolslideFixture(t, `var pages = [{"url":"/img/1.png"},];`)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyFoolSlide, srv.URL+"/fs/series/one/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, _ := a.FetchChapters()
	if _, err := a.FetchChapter(chapters[0]); err == nil || !strings.Contains(err.Error(), "invalid page manifest") {
		t.Fatalf("err = %v, want invalid page manifest", err)
	}
}

func TestProfileAdapterFoolSlideMaxImages(t *testing.T) {
	srv := foolslideFixture(t, `var pages = [{"url":"/img/1.png"},{"url":"/img/2.png"},{"url":"/img/3.png"}];`)
	defer srv.Close()

	set := profileSet(srv.URL, profile.FamilyFoolSlide)
	set.Profiles[0].Limits.MaxImages = 2
	g := &Grabber{URL: srv.URL + "/fs/series/one/", Settings: &Settings{}}
	a := newProfileAdapter(g, profile.FamilyFoolSlide, set, nil)
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, _ := a.FetchChapters()
	ch, err := a.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if ch.PagesCount != 2 {
		t.Fatalf("pages = %d, want max_images=2", ch.PagesCount)
	}
}

func TestExtractPageManifestBracketInString(t *testing.T) {
	html := `<script>var pages = [{"url":"/a]b.png"},{"url":"/c.png"}];</script>`
	got, err := extractPageManifest(html, "var pages =")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "/a]b.png" {
		t.Fatalf("manifest = %v", got)
	}
}
