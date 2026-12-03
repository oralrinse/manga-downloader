// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func tonarinoyjFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "tonarinoyj", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestTonarinoyjTest(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"https://tonarinoyj.jp/episode/2550912965853717899", true},
		{"https://tonarinoyj.jp/episode/12207421983319377393/", true},
		{"https://tonarinoyj.jp/rss/series/12207421984544055935", true},
		{"https://tonarinoyj.jp/atom/series/12207421984544055935", true},
		// listings and series pages carry no episode
		{"https://tonarinoyj.jp/", false},
		{"https://tonarinoyj.jp/series", false},
		{"https://tonarinoyj.jp/series/oneshot", false},
		{"https://tonarinoyj.jp/series/12207421984544055935", false},
		// lookalike hosts must not match
		{"https://tonarinoyj.jp.evil.io/episode/1", false},
		{"https://nottorinaroyj.jp/episode/1", false},
	}

	for _, tt := range tests {
		tg := &Tonarinoyj{Grabber: &Grabber{URL: tt.url}}
		got, err := tg.Test()
		if err != nil {
			t.Fatalf("Test(%q) returned error: %v", tt.url, err)
		}
		if got != tt.want {
			t.Errorf("Test(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}

func tonarinoyjFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	episodes := map[string][]byte{
		"/episode/1001.json": tonarinoyjFixture(t, "episode_1001.json"),
		"/episode/1002.json": tonarinoyjFixture(t, "episode_1002.json"),
		"/episode/1003.json": tonarinoyjFixture(t, "episode_1003.json"),
	}

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rss/series/777" {
			// the fixture keeps the canonical origin; serve it pointed at this
			// test server so the seed episode resolves offline
			feed := bytes.ReplaceAll(tonarinoyjFixture(t, "feed.xml"), []byte("https://tonarinoyj.jp"), []byte(srv.URL))
			w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
			w.Write(feed)
			return
		}
		body, ok := episodes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		// the fixture keeps the canonical origin; serve it pointed at this test
		// server so prev/next pointers keep the walk offline
		body = bytes.ReplaceAll(body, []byte("https://tonarinoyj.jp"), []byte(srv.URL))
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestTonarinoyjFixtureChapters(t *testing.T) {
	srv := tonarinoyjFixtureServer(t)

	// the newest episode is the seed; the walk follows prevReadableProductUri
	// back to episode 1001
	tg := &Tonarinoyj{Grabber: &Grabber{URL: srv.URL + "/episode/1003"}}

	title, err := tg.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if want := "テスト連載"; title != want {
		t.Errorf("title = %q, want %q", title, want)
	}

	chapters, errs := tg.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	// episode 1003 is not public, so it is not offered for download
	if len(chapters) != 2 {
		t.Fatalf("got %d chapters, want 2", len(chapters))
	}
	if got := chapters[0].GetNumber(); got != 1 {
		t.Errorf("first chapter number = %v, want 1", got)
	}
	if got := chapters[1].GetNumber(); got != 2 {
		t.Errorf("second chapter number = %v, want 2", got)
	}
	if got := chapters[0].GetTitle(); got != "第1話 はじまり" {
		t.Errorf("first chapter title = %q", got)
	}
	// the reader permalink is preferred over a URL built from the id
	if got, want := chapters[0].(*TonarinoyjChapter).URL, srv.URL+"/episode/1001"; got != want {
		t.Errorf("first chapter URL = %q, want %q", got, want)
	}
	if got := chapters[0].(*TonarinoyjChapter).GetSortOrder(); got != 1 {
		t.Errorf("first chapter SortOrder = %v, want 1", got)
	}
}

func TestTonarinoyjFixturePages(t *testing.T) {
	srv := tonarinoyjFixtureServer(t)

	tg := &Tonarinoyj{Grabber: &Grabber{URL: srv.URL + "/episode/1003"}}

	ch, err := tg.FetchChapter(&TonarinoyjChapter{
		Chapter: Chapter{Number: 1, Title: "第1話 はじまり"},
		URL:     srv.URL + "/episode/1001",
	})
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	// five page entries, but only the two "main" ones are images
	if len(ch.Pages) != 2 {
		t.Fatalf("got %d pages, want 2", len(ch.Pages))
	}
	if got := ch.Pages[0].URL; got != "https://cdn-img.tonarinoyj.jp/public/page/2/1001-a" {
		t.Errorf("first page URL = %q", got)
	}
	if got := ch.Pages[1].Number; got != 2 {
		t.Errorf("second page number = %d, want 2", got)
	}
	if ch.Language != "ja" {
		t.Errorf("Language = %q, want ja", ch.Language)
	}
	if ch.PagesCount != 2 {
		t.Errorf("PagesCount = %d, want 2", ch.PagesCount)
	}
}

func TestTonarinoyjFeedSeed(t *testing.T) {
	srv := tonarinoyjFixtureServer(t)

	// an RSS link is a valid seed: its newest item becomes the episode whose
	// prev chain is walked
	tg := &Tonarinoyj{Grabber: &Grabber{URL: srv.URL + "/rss/series/777"}}

	chapters, errs := tg.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("got %d chapters, want 2", len(chapters))
	}
	if got, want := chapters[1].(*TonarinoyjChapter).URL, srv.URL+"/episode/1002"; got != want {
		t.Errorf("second chapter URL = %q, want %q", got, want)
	}
}

func TestTonarinoyjPrivateEpisode(t *testing.T) {
	srv := tonarinoyjFixtureServer(t)

	tg := &Tonarinoyj{Grabber: &Grabber{URL: srv.URL + "/episode/1003"}}
	_, err := tg.FetchChapter(&TonarinoyjChapter{
		Chapter: Chapter{Number: 3, Title: "第3話 最新"},
		URL:     srv.URL + "/episode/1003",
	})
	if err == nil {
		t.Fatal("FetchChapter on a non-public episode returned no error")
	}
}

func TestTonarinoyjResolveURL(t *testing.T) {
	base, err := url.Parse("https://tonarinoyj.jp/episode/1001")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		raw  string
		want string
	}{
		{"https://cdn-img.tonarinoyj.jp/public/page/2/a", "https://cdn-img.tonarinoyj.jp/public/page/2/a"},
		{"//cdn-img.tonarinoyj.jp/b", "https://cdn-img.tonarinoyj.jp/b"},
		{"/public/page/2/c", "https://tonarinoyj.jp/public/page/2/c"},
		{"public/page/2/d", "https://tonarinoyj.jp/episode/public/page/2/d"},
	}
	for _, tt := range tests {
		if got := tonarinoyjResolveURL(base, tt.raw); got != tt.want {
			t.Errorf("tonarinoyjResolveURL(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}
