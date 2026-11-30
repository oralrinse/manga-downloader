// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"errors"
	"testing"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/profile"
)

func resetSearchGlobals(t *testing.T) {
	t.Helper()
	site, family, lang := searchSite, searchFamily, searchLang
	t.Cleanup(func() {
		searchSite, searchFamily, searchLang = site, family, lang
	})
	searchSite, searchFamily, searchLang = "", "", ""
}

func TestExecuteSearchIsolatesProviderErrors(t *testing.T) {
	providers := []searchProvider{
		{ID: "a", Search: func(string, int) ([]grabber.SearchResult, error) {
			return []grabber.SearchResult{
				{Title: "One", URL: "https://a.example/1"},
				{Title: "Dup", URL: "https://a.example/1"},
			}, nil
		}},
		{ID: "b", Search: func(string, int) ([]grabber.SearchResult, error) {
			return nil, errors.New("boom")
		}},
		{ID: "c", Search: func(string, int) ([]grabber.SearchResult, error) {
			return []grabber.SearchResult{{Title: "火影", URL: "https://c.example/1"}}, nil
		}},
	}
	got := executeSearch(providers, "火影", 1, 10, 0, time.Second)
	if len(got.Results) != 2 {
		t.Fatalf("results=%d want 2 (dedupe): %v", len(got.Results), got.Results)
	}
	if len(got.Errors) != 1 || got.Errors[0] != "b: boom" {
		t.Fatalf("errors=%v", got.Errors)
	}
	if len(got.Providers) != 3 {
		t.Fatalf("providers=%v", got.Providers)
	}
	if got.Results[1].Title != "火影" {
		t.Fatalf("second result=%q", got.Results[1].Title)
	}
}

func TestExecuteSearchLimitStopsEarly(t *testing.T) {
	called := 0
	providers := []searchProvider{
		{ID: "a", Search: func(string, int) ([]grabber.SearchResult, error) {
			called++
			return []grabber.SearchResult{{Title: "One", URL: "https://a.example/1"}}, nil
		}},
		{ID: "b", Search: func(string, int) ([]grabber.SearchResult, error) {
			called++
			return nil, nil
		}},
	}
	got := executeSearch(providers, "q", 1, 1, 0, time.Second)
	if len(got.Results) != 1 || called != 1 {
		t.Fatalf("results=%d called=%d", len(got.Results), called)
	}
}

func TestSearchProviderTimeout(t *testing.T) {
	p := searchProvider{ID: "slow", Search: func(string, int) ([]grabber.SearchResult, error) {
		time.Sleep(200 * time.Millisecond)
		return nil, nil
	}}
	start := time.Now()
	_, err := searchProviderWithTimeout(p, "q", 1, 20*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if elapsed := time.Since(start); elapsed > 150*time.Millisecond {
		t.Fatalf("timeout took %s", elapsed)
	}
}

func TestBuildSearchProvidersFilters(t *testing.T) {
	resetSearchGlobals(t)
	p := profile.Profile{
		SchemaVersion: 1, ID: "auto-madara-zh.example", Family: profile.FamilyMadara,
		Domains: []string{"zh.example"}, BaseURL: "https://zh.example",
		Metadata: profile.Metadata{Name: "中文站", Language: "zh"},
		License:  "test-fixture", AuthorizationStatus: profile.AuthTestFixture,
		VerificationStatus: profile.VerifyFixture, Enabled: true,
	}
	set := &profile.Set{SchemaVersion: 1, Profiles: []profile.Profile{p.Normalized()}}

	all := buildSearchProviders(set)
	if len(all) < 2 {
		t.Fatalf("expected native + profile, got %v", all)
	}
	var native, enabled bool
	for _, sp := range all {
		if sp.Family == "native" {
			native = true
		}
		if sp.ID == p.ID {
			enabled = true
		}
	}
	if !native || !enabled {
		t.Fatalf("providers=%v", all)
	}

	searchLang = "zh"
	zh := buildSearchProviders(set)
	if len(zh) != 2 {
		t.Fatalf("zh providers=%v", zh)
	}
	for _, sp := range zh {
		if sp.Language != "zh" {
			t.Fatalf("language filter leaked %q", sp.Language)
		}
	}

	searchLang = ""
	searchSite = "中文站"
	byName := buildSearchProviders(set)
	if len(byName) != 1 || byName[0].ID != p.ID {
		t.Fatalf("site name filter=%v", byName)
	}

	searchSite = ""
	searchFamily = profile.FamilyMangaThemesia
	if got := buildSearchProviders(set); len(got) != 0 {
		t.Fatalf("family filter=%v", got)
	}
}
