// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"strings"
	"testing"
)

// The fixtures below are trimmed copies of the live payloads fetched on
// 2026-11-29 from https://en-hijala.com/series/fog-land (series id 58) and
// https://en-hijala.com/series/fog-land/chapter-0 / chapter-66.
func TestHijalaPostID(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
		ok   bool
	}{
		{
			name: "2026-11 vcomics series page",
			body: `l:$R[48]={data:$R[49]={slug:"fog-land",post:$R[50]={id:58,slug:"fog-land",postTitle:"Fog Land",postContent:"<p>...` +
				`,chaptersPricing:100,_count:$R[64]={bookmarks:913,ratings:97,chapters:67}},initialChapters:[]}`,
			want: "58",
			ok:   true,
		},
		{
			name: "2026-11 vcomics chapter page",
			body: `{"chapter":{...,"mangaPostId":58,"isLocked":false}}`,
			want: "58",
			ok:   true,
		},
		{
			// a recommendation card for another series must not win over the
			// requested one
			name: "slug anchored, ignores other recommendations",
			body: `post:$R[50]={id:58,slug:"fog-land"},...,$R[224]={id:56,slug:"mimosa"}`,
			want: "58",
			ok:   true,
		},
		{
			name: "pre-2026-11 RSC payload",
			body: `...,\"postId\":39,...`,
			want: "39",
			ok:   true,
		},
		{
			name: "no id at all",
			body: `<html><title>Fog Land Manhwa</title></html>`,
			want: "",
			ok:   false,
		},
	}

	for _, c := range cases {
		got, ok := parseHijalaPostID(c.body, "fog-land")
		if got != c.want || ok != c.ok {
			t.Errorf("%s: parseHijalaPostID() = (%q, %v), want (%q, %v)", c.name, got, ok, c.want, c.ok)
		}
	}
}

// TestHijalaPages covers both storage layouts seen on 2026-11-29: chapter-0
// uses numeric basenames with a doubled slash after the host, chapter-66 uses
// the older page-NNNN_ prefix. Feature images live under /upload/series/featured
// and must never be treated as pages.
func TestHijalaPages(t *testing.T) {
	body := `<img src="https://storage.en-hijala.com//upload/series/fog-land/X2b1K0rE04/03.webp"/>` +
		`<script>self.__next_f.push([1,"https:\/\/storage.en-hijala.com\/\/upload\/series\/fog-land\/X2b1K0rE04\/01.webp"])</script>` +
		`<img src="https://storage.en-hijala.com//upload/series/fog-land/X2b1K0rE04/02.webp"/>` +
		`<img src="https://storage.en-hijala.com//upload/series/fog-land/X2b1K0rE04/01.webp"/>` +
		`<img src="https://storage.en-hijala.com//upload/series/featured/cmc8zqikz00008o5qm3zfi3iv/df696597.jpg"/>`

	pages := parseHijalaPages(body, "fog-land")
	if len(pages) != 3 {
		t.Fatalf("parseHijalaPages() got %d pages, want 3: %+v", len(pages), pages)
	}
	want := []string{
		"https://storage.en-hijala.com/upload/series/fog-land/X2b1K0rE04/01.webp",
		"https://storage.en-hijala.com/upload/series/fog-land/X2b1K0rE04/02.webp",
		"https://storage.en-hijala.com/upload/series/fog-land/X2b1K0rE04/03.webp",
	}
	for i, p := range pages {
		if p.URL != want[i] {
			t.Errorf("page %d = %q, want %q", i+1, p.URL, want[i])
		}
		if p.Number != int64(i+1) {
			t.Errorf("page %d Number = %d, want %d", i+1, p.Number, i+1)
		}
	}

	old := `<img src="https://storage.en-hijala.com/upload/series/fog-land/9c08155d/page-0003_02_179.webp"/>` +
		`<img src="https://storage.en-hijala.com/upload/series/fog-land/9c08155d/page-0001_01_179.webp"/>` +
		`<img src="https://storage.en-hijala.com/upload/series/fog-land/9c08155d/page-0002_01_179.webp"/>`
	pages = parseHijalaPages(old, "fog-land")
	if len(pages) != 3 {
		t.Fatalf("old layout: got %d pages, want 3", len(pages))
	}
	for i, wantName := range []string{"page-0001", "page-0002", "page-0003"} {
		if got := pages[i].URL; !strings.Contains(got, wantName) {
			t.Errorf("old layout page %d = %q, want %s", i+1, got, wantName)
		}
	}

	if got := parseHijalaPages(`<html>no images</html>`, "fog-land"); len(got) != 0 {
		t.Errorf("parseHijalaPages() with no images = %d pages, want 0", len(got))
	}
}

func TestHijalaSlug(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		{"https://en-hijala.com/series/double-click", "double-click"},
		{"https://en-hijala.com/series/fog-land/chapter-66", "fog-land"},
		{"https://en-hijala.to/series/happy-face:-from-slave-to-arena-legend/chapter-12", "happy-face:-from-slave-to-arena-legend"},
	}
	for _, c := range cases {
		h := Hijala{Grabber: &Grabber{URL: c.url}}
		got, err := h.seriesSlug()
		if err != nil || got != c.want {
			t.Errorf("seriesSlug(%q) = (%q, %v), want %q", c.url, got, err, c.want)
		}
	}

	h := Hijala{Grabber: &Grabber{URL: "https://example.com/manga/x"}}
	if _, err := h.seriesSlug(); err == nil {
		t.Error("seriesSlug() on a non-series URL should error")
	}
}

func TestHijalaTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://en-hijala.com/series/fog-land", true},
		{"https://en-hijala.to/series/fog-land", true},
		{"https://example.com/series/fog-land", false},
	}
	for _, c := range cases {
		h := Hijala{Grabber: &Grabber{URL: c.url}}
		got, err := h.Test()
		if err != nil || got != c.want {
			t.Errorf("Test(%q) = (%v, %v), want %v", c.url, got, err, c.want)
		}
	}
}
