// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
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
