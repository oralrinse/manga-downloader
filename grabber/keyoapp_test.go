// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const keyoappSeriesHTML = `<!DOCTYPE html>
<html><head><title>Fixture</title></head><body>
<div class="grid"><h1>Moonlit Blade</h1></div>
<div id="chapters">
  <div><a href="/series/moonlit-blade/chapter-3"><span class="text-sm">Chapter 3</span><span class="text-xs">2024-03-01</span><img alt="Coin"></a></div>
  <div><a href="/series/moonlit-blade/chapter-2"><span class="text-sm">Chapter 2</span><span class="text-xs">2024-02-01</span></a></div>
  <div><span class="text-sm">Chapter 4</span><span class="text-sm"><span>Upcoming</span></span></div>
  <a href="/series/moonlit-blade/chapter-1"><span class="text-sm">Chapter 1</span><span class="text-xs">2024-01-01</span></a>
</div>
</body></html>`

const keyoappChapterHTML = `<!DOCTYPE html>
<html><body>
<script>realUrl = ` + "`" + `${realUrl}//cdn.keyoapp.example` + "`" + `;</script>
<div id="pages">
  <img uid="uploads/001.jpg">
  <img uid="002.jpg">
  <img src="data:image/gif;base64,AAAA">
</div>
</body></html>`

const keyoappSearchHTML = `<!DOCTYPE html>
<html><body>
<div id="searched_series_page">
  <button><a href="/series/moonlit-blade" title="Moonlit Blade"><h3>Moonlit Blade</h3></a></button>
  <button><a href="/series/ember-sword" title="Ember Sword"><h3>Ember Sword</h3></a></button>
</div>
</body></html>`

func newKeyoappFixture(t *testing.T) (*Keyoapp, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/series/moonlit-blade", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(keyoappSeriesHTML))
	})
	mux.HandleFunc("/series/moonlit-blade/chapter-3", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(keyoappChapterHTML))
	})
	mux.HandleFunc("/series", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(keyoappSearchHTML))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	k := NewKeyoapp(&Grabber{URL: server.URL + "/series/moonlit-blade", Settings: &Settings{}})
	return k, server
}

func TestKeyoappFetchTitleAndChapters(t *testing.T) {
	k, _ := newKeyoappFixture(t)

	title, err := k.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if title != "Moonlit Blade" {
		t.Fatalf("title = %q", title)
	}

	chapters, errs := k.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters: %v", errs)
	}
	if len(chapters) != 3 {
		t.Fatalf("expected 3 chapters (Upcoming skipped), got %d", len(chapters))
	}
	want := []struct {
		number float64
		url    string
	}{
		{1, "/series/moonlit-blade/chapter-1"},
		{2, "/series/moonlit-blade/chapter-2"},
		{3, "/series/moonlit-blade/chapter-3"},
	}
	for i, w := range want {
		kc, ok := chapters[i].(*KeyoappChapter)
		if !ok {
			t.Fatalf("chapter %d has unexpected type %T", i, chapters[i])
		}
		if kc.GetNumber() != w.number {
			t.Errorf("chapter %d number = %v, want %v", i, kc.GetNumber(), w.number)
		}
		if !strings.HasSuffix(kc.URL, w.url) {
			t.Errorf("chapter %d url = %q, want suffix %q", i, kc.URL, w.url)
		}
	}

	if sorted := chapters.SortByNumber(); sorted[0].GetNumber() != 1 || sorted[2].GetNumber() != 3 {
		t.Fatalf("unexpected sort result: %v %v", sorted[0].GetNumber(), sorted[2].GetNumber())
	}
}

func TestKeyoappFetchChapterBuildsCDNURLs(t *testing.T) {
	k, server := newKeyoappFixture(t)
	chapters, _ := k.FetchChapters()
	chapter, err := k.FetchChapter(chapters[2])
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if chapter.PagesCount != 2 {
		t.Fatalf("expected 2 pages (placeholder skipped), got %d", chapter.PagesCount)
	}
	if got := chapter.Pages[0].URL; got != "https://cdn.keyoapp.example/uploads/001.jpg" {
		t.Errorf("page 1 url = %q", got)
	}
	if got := chapter.Pages[1].URL; got != "https://cdn.keyoapp.example/uploads/002.jpg" {
		t.Errorf("page 2 url = %q", got)
	}
	_ = server
}

func TestKeyoappSearchSinglePage(t *testing.T) {
	k, _ := newKeyoappFixture(t)
	results, err := k.Search("moon", 1)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Title != "Moonlit Blade" {
		t.Errorf("first result title = %q", results[0].Title)
	}
	if _, err := k.Search("moon", 2); err != ErrSearchNoPagination {
		t.Fatalf("page 2 should report ErrSearchNoPagination, got %v", err)
	}
}

// newKeyoappFileFixture serves a sanitised real-page fixture from
// grabber/testdata/kewnscans for every request.
func newKeyoappFileFixture(t *testing.T, file, pagePath string) *Keyoapp {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "kewnscans", file))
	if err != nil {
		t.Fatalf("read fixture %s: %v", file, err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(body)
	}))
	t.Cleanup(server.Close)
	return NewKeyoapp(&Grabber{URL: server.URL + pagePath, Settings: &Settings{}})
}

// TestKeyoappSkipsLinkedUpcomingChapters uses the series page as kewnscans.org
// served it on 2026-11-30 (theme v3.8): chapters 15 and 16 are scheduled but
// still rendered as full links with an "Upcoming" badge in a sibling span, so
// the title alone does not reveal them. They must be skipped; numbering them
// as released chapters made a full-series run fail with "no pages found".
func TestKeyoappSkipsLinkedUpcomingChapters(t *testing.T) {
	k := newKeyoappFileFixture(t, "series.html", "/series/bitter-side-cranberries")
	chapters, errs := k.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("expected 2 released chapters (13, 14), got %d", len(chapters))
	}
	for i, want := range []float64{13, 14} {
		if got := chapters[i].GetNumber(); got != want {
			t.Errorf("chapter %d number = %v, want %v", i, got, want)
		}
	}
}

// TestKeyoappChapterUsesLiveCDNTemplate pins the reader markup of the same
// capture: pages carry only a bare `uid` and the CDN host lives in the inline
// `realUrl` template.
func TestKeyoappChapterUsesLiveCDNTemplate(t *testing.T) {
	k := newKeyoappFileFixture(t, "chapter-3.html", "/chapter/63e9f15b09e-63ea0073fe9/")
	chapter, err := k.FetchChapter(&KeyoappChapter{Chapter: Chapter{Number: 3}, URL: k.URL})
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if chapter.PagesCount != 3 {
		t.Fatalf("expected 3 pages, got %d", chapter.PagesCount)
	}
	if got := chapter.Pages[0].URL; got != "https://cdn.meowing.org/uploads/nrp6lLIjPek" {
		t.Errorf("page 1 url = %q", got)
	}
	if got := chapter.Pages[2].URL; got != "https://cdn.meowing.org/uploads/V8UIOphxUfv" {
		t.Errorf("page 3 url = %q", got)
	}
}

func TestKeyoappTestMatchesDomains(t *testing.T) {
	cases := map[string]bool{
		"https://4uscans.com/series/x":                   true,
		"https://www.kenscans.com/series/x":              false, // kencomics theme owns the host now
		"https://genzupdates.com/series/x":               false, // native genztoon
		"https://luacomic.org/series/x":                  false, // native luascans
		"https://example.com/series/x":                   false,
		"https://notkewnscans.org.evil.example/series/x": false,
	}
	for u, want := range cases {
		k := NewKeyoapp(&Grabber{URL: u, Settings: &Settings{}})
		got, err := k.Test()
		if err != nil {
			t.Fatalf("Test(%s): %v", u, err)
		}
		if got != want {
			t.Errorf("Test(%s) = %v, want %v", u, got, want)
		}
	}
}
