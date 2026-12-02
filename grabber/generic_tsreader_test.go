// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/profile"
)

const (
	tsReaderFixtureDir  = "testdata/mangathemesia"
	tsReaderChapterPath = "/serena-chapter-1/"
)

func readTSReaderFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(tsReaderFixtureDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return body
}

// mangathemesiaServer serves the minimal MangaThemesia listing that points at
// tsReaderChapterPath, plus the given chapter body there.
func mangathemesiaServer(t *testing.T, chapterBody []byte) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/serena/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1 class="entry-title">Serena</h1>
<div id="chapterlist"><ul><li><a href="` + tsReaderChapterPath + `">Chapter 1</a></li></ul></div>`))
	})
	mux.HandleFunc(tsReaderChapterPath, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(chapterBody)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func mangaThemesiaAdapter(t *testing.T, chapterBody []byte) (*ProfileAdapter, string) {
	t.Helper()
	srv := mangathemesiaServer(t, chapterBody)
	a := newTestAdapter(t, srv.URL, profile.FamilyMangaThemesia, srv.URL+"/serena/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	return a, srv.URL
}

func fixtureAdapter(t *testing.T, name string) (*ProfileAdapter, string) {
	t.Helper()
	return mangaThemesiaAdapter(t, readTSReaderFixture(t, name))
}

func fetchOnlyChapter(t *testing.T, a *ProfileAdapter) (*Chapter, error) {
	t.Helper()
	chapters, errs := a.FetchChapters()
	if len(errs) != 0 || len(chapters) == 0 {
		t.Fatalf("FetchChapters = %v, %v", chapters, errs)
	}
	return a.FetchChapter(chapters[0])
}

func pageURLs(ch *Chapter) []string {
	urls := make([]string, 0, len(ch.Pages))
	for _, p := range ch.Pages {
		urls = append(urls, p.URL)
	}
	return urls
}

func requirePages(t *testing.T, ch *Chapter, want []string) {
	t.Helper()
	if ch.PagesCount != int64(len(want)) {
		t.Fatalf("PagesCount = %d, want %d (got %v)", ch.PagesCount, len(want), pageURLs(ch))
	}
	for i, w := range want {
		if ch.Pages[i].URL != w {
			t.Errorf("page %d = %q, want %q", i+1, ch.Pages[i].URL, w)
		}
	}
}

func requireTSReaderImages(t *testing.T, html string, want []string) {
	t.Helper()
	got, err := tsReaderImages(html)
	if err != nil {
		t.Fatalf("tsReaderImages: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("images = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("image %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestTSReaderEscapedSlashes(t *testing.T) {
	html := `<script>ts_reader.run({"post_id":1,"sources":[{"source":"Server 1","images":["https:\/\/cdn.example\/manga\/001.jpg","https:\/\/cdn.example\/manga\/002.webp"]}]});</script>`
	requireTSReaderImages(t, html, []string{
		"https://cdn.example/manga/001.jpg",
		"https://cdn.example/manga/002.webp",
	})
}

func TestTSReaderBracketInString(t *testing.T) {
	// A naive brace counter would stop at the `}` inside noimagehtml.
	html := `ts_reader.run({"noimagehtml":"<center>{NO} IMAGE ] YET</center>","sources":[{"images":["https:\/\/cdn.example\/page{x}.jpg"]}]})`
	requireTSReaderImages(t, html, []string{"https://cdn.example/page{x}.jpg"})
}

func TestTSReaderFirstNonEmptySource(t *testing.T) {
	t.Run("skips empty first source", func(t *testing.T) {
		html := `ts_reader.run({"sources":[{"source":"Server 1","images":[]},{"source":"Server 2","images":["https:\/\/cdn.example\/a.jpg"]},{"source":"Server 3","images":["https:\/\/cdn.example\/b.jpg"]}]})`
		requireTSReaderImages(t, html, []string{"https://cdn.example/a.jpg"})
	})
	t.Run("never merges sources", func(t *testing.T) {
		html := `ts_reader.run({"sources":[{"images":["https:\/\/cdn.example\/a.jpg"]},{"images":["https:\/\/cdn.example\/b.jpg"]}]})`
		requireTSReaderImages(t, html, []string{"https://cdn.example/a.jpg"})
	})
}

func TestTSReaderImageURLsAlias(t *testing.T) {
	t.Run("source imageUrls", func(t *testing.T) {
		requireTSReaderImages(t, `ts_reader.run({"sources":[{"imageUrls":["https:\/\/cdn.example\/alias.jpg"]}]})`,
			[]string{"https://cdn.example/alias.jpg"})
	})
	t.Run("root images", func(t *testing.T) {
		requireTSReaderImages(t, `ts_reader.run({"images":["https:\/\/cdn.example\/root.jpg"]})`,
			[]string{"https://cdn.example/root.jpg"})
	})
	t.Run("root imageUrls", func(t *testing.T) {
		requireTSReaderImages(t, `ts_reader.run({"imageUrls":["https:\/\/cdn.example\/root-alias.jpg"]})`,
			[]string{"https://cdn.example/root-alias.jpg"})
	})
}

func TestTSReaderMultipleCallsOnPage(t *testing.T) {
	html := `ts_reader.run({"sources":[{"images":[]}]});
ts_reader.run({"sources":[{"images":["https:\/\/cdn.example\/second.jpg"]}]});`
	requireTSReaderImages(t, html, []string{"https://cdn.example/second.jpg"})
}

func TestTSReaderNoPayload(t *testing.T) {
	_, err := tsReaderImages(`<div id="readerarea"></div>`)
	if !errors.Is(err, errTSReaderNotFound) {
		t.Fatalf("err = %v, want %v", err, errTSReaderNotFound)
	}
}

func TestTSReaderMalformed(t *testing.T) {
	for _, html := range []string{
		`ts_reader.run({"sources":[{"images":["a.jpg",]}]})`,
		`ts_reader.run({"sources":[{"images":"a.jpg"}]})`,
	} {
		_, err := tsReaderImages(html)
		if err == nil {
			t.Fatalf("malformed payload accepted: %q", html)
		}
		if !strings.Contains(err.Error(), "invalid ts_reader payload") {
			t.Fatalf("err = %v, want invalid ts_reader payload", err)
		}
	}
}

func TestTSReaderNoImages(t *testing.T) {
	for _, html := range []string{
		`ts_reader.run({"sources":[]})`,
		`ts_reader.run({"sources":[{"images":[]}]})`,
		`ts_reader.run({"sources":[{"images":[]},{"images":[]}],"images":[],"imageUrls":[]})`,
	} {
		_, err := tsReaderImages(html)
		if !errors.Is(err, errTSReaderNoImages) {
			t.Fatalf("err = %v, want %v (%q)", err, errTSReaderNoImages, html)
		}
	}
}

func TestTSReaderUnterminated(t *testing.T) {
	_, err := tsReaderImages(`ts_reader.run({"sources":[{"images":["a.jpg"]}]`)
	if !errors.Is(err, errTSReaderUnterminated) {
		t.Fatalf("err = %v, want %v", err, errTSReaderUnterminated)
	}
}

func TestTSReaderObjectFirstBalancedArgument(t *testing.T) {
	obj, err := tsReaderObject(`x ts_reader.run(  {"a":{"b":"}"}} ); y ts_reader.run({"c":1});`)
	if err != nil {
		t.Fatal(err)
	}
	if obj != `{"a":{"b":"}"}}` {
		t.Fatalf("object = %q", obj)
	}
}

func TestProfileAdapterVioletMangaFixture(t *testing.T) {
	a, _ := fixtureAdapter(t, "chapter-1.html")
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	if ch.PagesCount != 60 {
		t.Fatalf("PagesCount = %d, want 60", ch.PagesCount)
	}
	if got, want := ch.Pages[0].URL, "https://violetmanga.com/wp-content/uploads/manga/serena/1/0.jpg"; got != want {
		t.Errorf("first page = %q, want %q", got, want)
	}
	if got, want := ch.Pages[59].URL, "https://violetmanga.com/wp-content/uploads/manga/serena/1/59.jpg"; got != want {
		t.Errorf("last page = %q, want %q", got, want)
	}
	for i, p := range ch.Pages {
		if !strings.HasPrefix(p.URL, "https://violetmanga.com/wp-content/uploads/manga/serena/1/") {
			t.Errorf("page %d = %q, not under the captured chapter directory", i+1, p.URL)
		}
		if p.Number != int64(i+1) {
			t.Errorf("page %d number = %d", i+1, p.Number)
		}
	}
}

func TestProfileAdapterMangaThemesiaTSReaderFallback(t *testing.T) {
	body := []byte(`<div id="readerarea"></div>
<script>ts_reader.run({"sources":[{"source":"Server 1","images":["https:\/\/violetmanga.com\/wp-content\/uploads\/manga\/serena\/1\/0.jpg","https:\/\/violetmanga.com\/wp-content\/uploads\/manga\/serena\/1\/1.jpg","https:\/\/violetmanga.com\/wp-content\/uploads\/manga\/serena\/1\/2.jpg"]}]});</script>`)
	a, _ := mangaThemesiaAdapter(t, body)
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	requirePages(t, ch, []string{
		"https://violetmanga.com/wp-content/uploads/manga/serena/1/0.jpg",
		"https://violetmanga.com/wp-content/uploads/manga/serena/1/1.jpg",
		"https://violetmanga.com/wp-content/uploads/manga/serena/1/2.jpg",
	})
}

func TestProfileAdapterMangaThemesiaDOMWins(t *testing.T) {
	body := []byte(`<div id="readerarea"><img data-src="/dom-1.jpg"><img src="/dom-2.jpg"></div>
<script>ts_reader.run({"sources":[{"images":["https:\/\/cdn.example\/1.jpg","https:\/\/cdn.example\/2.jpg","https:\/\/cdn.example\/3.jpg","https:\/\/cdn.example\/4.jpg","https:\/\/cdn.example\/5.jpg"]}]});</script>`)
	a, base := mangaThemesiaAdapter(t, body)
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	requirePages(t, ch, []string{base + "/dom-1.jpg", base + "/dom-2.jpg"})
}

func TestProfileAdapterTSReaderRelativeURLs(t *testing.T) {
	a, base := fixtureAdapter(t, "chapter-relative.html")
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	requirePages(t, ch, []string{
		base + "/wp-content/uploads/manga/relative/001.jpg",
		base + "/serena-chapter-1/images/002.webp",
		base + "/shared/003.jpg",
		"http://cdn.violetmanga.test/manga/relative/004.jpg",
	})
}

func TestProfileAdapterTSReaderMultipleSources(t *testing.T) {
	a, _ := fixtureAdapter(t, "chapter-multi-source.html")
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	// Source 1 is empty, source 2 is used as a whole, source 3 is never merged.
	requirePages(t, ch, []string{
		"https://violetmanga.com/wp-content/uploads/manga/multi/001.jpg",
		"https://violetmanga.com/wp-content/uploads/manga/multi/002.webp",
	})
}

func TestProfileAdapterTSReaderBraceInString(t *testing.T) {
	a, _ := fixtureAdapter(t, "chapter-brace-in-string.html")
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	requirePages(t, ch, []string{
		"https://violetmanga.com/wp-content/uploads/manga/brace/001.jpg",
		"https://violetmanga.com/wp-content/uploads/manga/brace/002.webp",
	})
}

func TestProfileAdapterTSReaderMixedFormats(t *testing.T) {
	a, _ := fixtureAdapter(t, "chapter-mixed.html")
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"https://violetmanga.com/wp-content/uploads/manga/mixed/001.jpg",
		"https://violetmanga.com/wp-content/uploads/manga/mixed/002.webp",
		"https://violetmanga.com/wp-content/uploads/manga/mixed/003.jpg",
		"https://violetmanga.com/wp-content/uploads/manga/mixed/004.webp",
	}
	requirePages(t, ch, want)
	for i, w := range want {
		if ext := filepath.Ext(w); filepath.Ext(ch.Pages[i].URL) != ext {
			t.Errorf("page %d extension = %q, want %q", i+1, filepath.Ext(ch.Pages[i].URL), ext)
		}
	}
}

func TestProfileAdapterTSReaderEmptyImages(t *testing.T) {
	a, base := fixtureAdapter(t, "chapter-empty-images.html")
	ch, err := fetchOnlyChapter(t, a)
	if err == nil {
		t.Fatalf("empty ts_reader payload accepted: %v", pageURLs(ch))
	}
	for _, want := range []string{
		"no page images found on " + base + tsReaderChapterPath,
		"DOM: 0 images",
		"ts_reader payload has no images",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want substring %q", err, want)
		}
	}
}

func TestProfileAdapterTSReaderMalformed(t *testing.T) {
	a, base := fixtureAdapter(t, "chapter-malformed.html")
	ch, err := fetchOnlyChapter(t, a)
	if err == nil {
		t.Fatalf("malformed ts_reader payload accepted: %v", pageURLs(ch))
	}
	for _, want := range []string{
		"no page images found on " + base + tsReaderChapterPath,
		"invalid ts_reader payload",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want substring %q", err, want)
		}
	}
}

func TestProfileAdapterMadaraIgnoresTSReader(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/x/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>Madara Manga</h1>
<li class="wp-manga-chapter"><a href="/manga/x/1/">Chapter 1</a></li>`))
	})
	mux.HandleFunc("/manga/x/1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<div id="readerarea"></div>
<script>ts_reader.run({"sources":[{"images":["https:\/\/violetmanga.com\/page.jpg"]}]});</script>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMadara, srv.URL+"/manga/x/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	ch, err := fetchOnlyChapter(t, a)
	if err == nil {
		t.Fatalf("madara accepted a ts_reader payload: %v", pageURLs(ch))
	}
	if !strings.Contains(err.Error(), "no page images found") {
		t.Errorf("err = %v, want no page images found", err)
	}
	if strings.Contains(err.Error(), "ts_reader") {
		t.Errorf("madara consulted ts_reader: %v", err)
	}
}

func TestProfileAdapterTSReaderMaxImages(t *testing.T) {
	body := []byte(`<div id="readerarea"></div>
<script>ts_reader.run({"sources":[{"images":["https:\/\/cdn.example\/1.jpg","https:\/\/cdn.example\/2.jpg","https:\/\/cdn.example\/3.jpg","https:\/\/cdn.example\/4.jpg","https:\/\/cdn.example\/5.jpg"]}]});</script>`)
	a, _ := mangaThemesiaAdapter(t, body)
	a.prof.Limits.MaxImages = 2
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	requirePages(t, ch, []string{"https://cdn.example/1.jpg", "https://cdn.example/2.jpg"})
}

func TestProfileAdapterTSReaderRejectsPrivateHost(t *testing.T) {
	newAdapter := func(t *testing.T) *ProfileAdapter {
		t.Helper()
		set := profileSet("https://violetmanga.com", profile.FamilyMangaThemesia)
		a := newProfileAdapter(&Grabber{URL: "https://violetmanga.com/serena/", Settings: &Settings{}}, profile.FamilyMangaThemesia, set, nil)
		a.prof = set.Profiles[0]
		a.prof.Limits.AllowPrivateHosts = false
		return a
	}
	const base = "https://violetmanga.com/serena-chapter-1/"

	t.Run("private URL dropped, public kept", func(t *testing.T) {
		payload := `ts_reader.run({"sources":[{"images":["http:\/\/10.0.0.5\/secret.jpg","http:\/\/93.184.216.34\/ok.jpg"]}]})`
		pages, err := newAdapter(t).fetchTSReaderPages([]byte(payload), base)
		if err != nil {
			t.Fatal(err)
		}
		if len(pages) != 1 || pages[0] != "http://93.184.216.34/ok.jpg" {
			t.Fatalf("pages = %v", pages)
		}
	})
	t.Run("all URLs rejected", func(t *testing.T) {
		payload := `ts_reader.run({"sources":[{"images":["http:\/\/10.0.0.5\/secret.jpg"]}]})`
		_, err := newAdapter(t).fetchTSReaderPages([]byte(payload), base)
		if !errors.Is(err, errTSReaderNoImages) {
			t.Fatalf("err = %v, want %v", err, errTSReaderNoImages)
		}
	})
}

func TestProfileAdapterTSReaderUsesStyleListBody(t *testing.T) {
	paged := []byte(`<div id="single-pager"><select id="select-paged"><option value="?style=list">1</option></select></div>
<div id="readerarea"></div>
<script>ts_reader.run({"sources":[{"images":["https:\/\/cdn.example\/paged-only.jpg"]}]});</script>`)
	list := []byte(`<div id="readerarea"></div>
<script>ts_reader.run({"sources":[{"images":["https:\/\/cdn.example\/list-001.jpg","https:\/\/cdn.example\/list-002.jpg"]}]});</script>`)

	mux := http.NewServeMux()
	mux.HandleFunc("/serena/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1 class="entry-title">Serena</h1>
<div id="chapterlist"><ul><li><a href="` + tsReaderChapterPath + `">Chapter 1</a></li></ul></div>`))
	})
	mux.HandleFunc(tsReaderChapterPath, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("style") == "list" {
			_, _ = w.Write(list)
			return
		}
		_, _ = w.Write(paged)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMangaThemesia, srv.URL+"/serena/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	// tsReader normally never coexists with styleList (Madara vs MangaThemesia),
	// so force both here to prove the fallback reads the body that produced the
	// chapter document, not the pre-refetch one.
	a.spec.styleList = true
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	requirePages(t, ch, []string{"https://cdn.example/list-001.jpg", "https://cdn.example/list-002.jpg"})
}

// TestTSReaderFlagFamilyIsolation proves the ts_reader fallback is unreachable,
// not merely untested, for every family except MangaThemesia. A new family must
// state its expectation here explicitly.
func TestTSReaderFlagFamilyIsolation(t *testing.T) {
	want := map[string]bool{
		profile.FamilyMangaThemesia: true,
		profile.FamilyMadara:        false,
		// P24: several MangaReader installs render the chapter list with the
		// MangaReader theme and the reader with the MangaThemesia one, so the
		// fallback is required there too (it only runs when the DOM is empty).
		profile.FamilyMangaReader: true,
		profile.FamilyFoolSlide:   false,
	}
	seen := map[string]bool{}
	for family, spec := range genericSpecs {
		expect, ok := want[family]
		if !ok {
			t.Fatalf("family %q has no tsReader expectation in this test", family)
		}
		seen[family] = true
		if spec.tsReader != expect {
			t.Errorf("genericSpecs[%q].tsReader = %v, want %v", family, spec.tsReader, expect)
		}
	}
	for family := range want {
		if !seen[family] {
			t.Errorf("genericSpecs has no %q entry", family)
		}
	}
}

// TestProfileAdapterMangaReaderFallsBackToTSReader covers the mixed install
// found in P24 (up-manga.com): the series page is a MangaReader chapter list,
// the chapter page ships an empty #readerarea and only the ts_reader payload
// carries the page URLs. Without the fallback such a site lists 221 chapters
// and then downloads none.
func TestProfileAdapterMangaReaderFallsBackToTSReader(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/x/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>Reader Manga</h1>
<div id="chapterlist"><ul><li><a href="/manga/x/1/">Chapter 1</a></li></ul></div>`))
	})
	mux.HandleFunc("/manga/x/1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<div id="readerarea"></div>
<script>ts_reader.run({"sources":[{"images":["https:\/\/cdn.example\/mr-1.jpg","https:\/\/cdn.example\/mr-2.jpg"]}]});</script>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMangaReader, srv.URL+"/manga/x/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	ch, err := fetchOnlyChapter(t, a)
	if err != nil {
		t.Fatal(err)
	}
	requirePages(t, ch, []string{"https://cdn.example/mr-1.jpg", "https://cdn.example/mr-2.jpg"})
}

func TestMadaraAjaxChaptersURL(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"https://site.example/manga/one-piece/", "https://site.example/manga/one-piece/ajax/chapters", true},
		{"https://site.example/manga/one-piece", "https://site.example/manga/one-piece/ajax/chapters", true},
		{"https://site.example/comic/batman-bad-seeds-2026/", "https://site.example/comic/batman-bad-seeds-2026/ajax/chapters", true},
		{"https://site.example/series/solo/", "https://site.example/series/solo/ajax/chapters", true},
		{"https://site.example/?s=x", "", false},
		{"not a url", "", false},
	}
	for _, tc := range tests {
		got, ok := madaraAjaxChaptersURL(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("madaraAjaxChaptersURL(%q) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

// TestProfileAdapterMadaraFallsBackToAjaxChapters pins the P24 gap: a Madara
// series page without chapter rows must still resolve its chapters through the
// AJAX endpoint instead of reporting "no chapters found".
func TestProfileAdapterMadaraFallsBackToAjaxChapters(t *testing.T) {
	var ajaxHits int
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/ajax-x/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>Ajax Manga</h1><div class="listing-chapters_wrap"></div>`))
	})
	mux.HandleFunc("/manga/ajax-x/ajax/chapters", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("ajax chapters hit with %s, want POST", r.Method)
		}
		ajaxHits++
		_, _ = w.Write([]byte(`<li class="wp-manga-chapter"><a href="/manga/ajax-x/2/">Chapter 2</a></li>
<li class="wp-manga-chapter"><a href="/manga/ajax-x/1/">Chapter 1</a></li>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMadara, srv.URL+"/manga/ajax-x/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, errs := a.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters errs = %v", errs)
	}
	if len(chapters) != 2 || ajaxHits != 1 {
		t.Fatalf("chapters = %d, ajax hits = %d; want 2 and 1", len(chapters), ajaxHits)
	}
	if chapters[0].GetNumber() != 2 {
		t.Errorf("first chapter number = %v, want 2", chapters[0].GetNumber())
	}
}

// TestProfileAdapterMangaThemesiaSkipsMadaraAjax makes sure the fallback is
// Madara-only: a Themesia site whose list is genuinely empty must not start
// POSTing Madara endpoints.
func TestProfileAdapterMangaThemesiaSkipsMadaraAjax(t *testing.T) {
	var ajaxHits int
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/empty-x/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1 class="entry-title">Empty</h1><div id="chapterlist"></div>`))
	})
	mux.HandleFunc("/manga/empty-x/ajax/chapters", func(w http.ResponseWriter, r *http.Request) {
		ajaxHits++
		_, _ = w.Write([]byte(`<li class="wp-manga-chapter"><a href="/manga/empty-x/1/">Chapter 1</a></li>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMangaThemesia, srv.URL+"/manga/empty-x/")
	if ok, _ := a.Test(); ok {
		t.Fatal("themesia accepted a series page with no chapters")
	}
	if ajaxHits != 0 {
		t.Errorf("themesia hit the Madara ajax endpoint %d times", ajaxHits)
	}
}
