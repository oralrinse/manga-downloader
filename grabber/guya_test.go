// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestGuyaSlug(t *testing.T) {
	cases := []struct {
		url     string
		want    string
		wantErr bool
	}{
		{"https://guya.moe/read/manga/Kaguya-Wants-To-Be-Confessed-To/", "Kaguya-Wants-To-Be-Confessed-To", false},
		{"https://guya.moe/read/manga/Kaguya-Wants-To-Be-Confessed-To/281/7/", "Kaguya-Wants-To-Be-Confessed-To", false},
		{"https://guya.cubari.moe/read/manga/Oshi-No-Ko/", "Oshi-No-Ko", false},
		{"https://danke.moe/read/manga/100-girlfriends/", "100-girlfriends", false},
		{"https://guya.moe/", "", true},
	}

	for _, c := range cases {
		g := Guya{Grabber: &Grabber{URL: c.url}}
		got, err := g.slug()
		if (err != nil) != c.wantErr {
			t.Errorf("slug(%q) error = %v, wantErr %v", c.url, err, c.wantErr)
			continue
		}
		if got != c.want {
			t.Errorf("slug(%q) = %q, want %q", c.url, got, c.want)
		}
	}
}

func TestGuyaBaseUrlCanonical(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		// guya.moe only 302s to guya.cubari.moe: keep the extra hop out of
		// the API call and of every page download (2026-11-30: guya.moe page
		// requests timed out with "TLS handshake timeout").
		{"https://guya.moe/read/manga/Kaguya-Wants-To-Be-Confessed-To/", "https://guya.cubari.moe"},
		{"https://www.guya.moe/read/manga/Kaguya-Wants-To-Be-Confessed-To/", "https://guya.cubari.moe"},
		{"https://guya.cubari.moe/read/manga/Kaguya-Wants-To-Be-Confessed-To/", "https://guya.cubari.moe"},
		{"https://danke.moe/read/manga/100-girlfriends/", "https://danke.moe"},
	}

	for _, c := range cases {
		g := Guya{Grabber: &Grabber{URL: c.url}}
		if got := g.BaseUrl(); got != c.want {
			t.Errorf("BaseUrl(%q) = %q, want %q", c.url, got, c.want)
		}
	}
}

// TestGuyaSeriesFeedAndPages decodes a sanitised real /api/series/{slug}/
// payload and checks that chapter folders, preferred groups and the
// `?vN` cache-busting query on page filenames survive into the media URLs
// (the site appends query strings to filenames, e.g. "01_w.jpg?v4").
func TestGuyaSeriesFeedAndPages(t *testing.T) {
	body, err := os.ReadFile("testdata/guya/series.json")
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/series/Kaguya-Wants-To-Be-Confessed-To/" {
			t.Errorf("unexpected API path %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	g := NewGuya(&Grabber{URL: srv.URL + "/read/manga/Kaguya-Wants-To-Be-Confessed-To/"})

	title, err := g.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if title != "Kaguya-sama: Love is War" {
		t.Errorf("title = %q", title)
	}

	chapters, errs := g.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("chapters = %d, want 2", len(chapters))
	}

	var ch Filterable
	for _, c := range chapters {
		if c.GetNumber() == 45.5 {
			ch = c
		}
	}
	if ch == nil {
		t.Fatal("chapter 45.5 not found")
	}
	if ch.GetTitle() != "I Can't Hear the Fireworks (Extra)" {
		t.Errorf("chapter title = %q", ch.GetTitle())
	}

	chapter, err := g.FetchChapter(ch)
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if chapter.PagesCount != 5 || len(chapter.Pages) != 5 {
		t.Fatalf("pages = %d, want 5", len(chapter.Pages))
	}
	want := srv.URL + "/media/manga/Kaguya-Wants-To-Be-Confessed-To/chapters/0045-5_vngyl34n/3/2.jpg?v2"
	if got := chapter.Pages[1].URL; got != want {
		t.Errorf("page 2 URL = %q, want %q", got, want)
	}
}

func TestGuyaTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://guya.moe/read/manga/Kaguya-Wants-To-Be-Confessed-To/", true},
		{"https://guya.cubari.moe/read/manga/Kaguya-Wants-To-Be-Confessed-To/", true},
		{"https://danke.moe/read/manga/100-girlfriends/", true},
		{"https://cubari.moe/read/gist/...", false},
		{"https://mangak.io/some-series", false},
	}

	for _, c := range cases {
		g := Guya{Grabber: &Grabber{URL: c.url}}
		got, _ := g.Test()
		if got != c.want {
			t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
		}
	}
}

func TestGuyaPreferredGroup(t *testing.T) {
	cases := []struct {
		name          string
		groups        map[string][]string
		preferredSort []string
		want          string
	}{
		{
			name:          "single group",
			groups:        map[string][]string{"1": {"01.png"}},
			preferredSort: []string{"7", "3", "2", "1", "4"},
			want:          "1",
		},
		{
			name:          "picks first match in preferred_sort order",
			groups:        map[string][]string{"3": {"01.png"}, "4": {"01.png"}},
			preferredSort: []string{"7", "3", "2", "1", "4"},
			want:          "3",
		},
		{
			name:          "falls back to any group when none preferred",
			groups:        map[string][]string{"9": {"01.png"}},
			preferredSort: []string{"7", "3", "2", "1", "4"},
			want:          "9",
		},
		{
			name:          "no groups",
			groups:        map[string][]string{},
			preferredSort: []string{"7", "3"},
			want:          "",
		},
	}

	for _, c := range cases {
		if got := preferredGroup(c.groups, c.preferredSort); got != c.want {
			t.Errorf("%s: preferredGroup() = %q, want %q", c.name, got, c.want)
		}
	}
}
