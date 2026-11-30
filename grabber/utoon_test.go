// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import "testing"

func TestUtoonTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://www.utoon.us/en/manga/gachiakuta.html", true},
		{"https://utoon.us/en/manga/gachiakuta.html", true},
		{"https://www.utoon.net/manga/gachiakuta", false}, // hijacked/offline domain, not supported
		{"https://mangak.io/some-manga", false},
	}

	for _, c := range cases {
		u := Utoon{Grabber: &Grabber{URL: c.url}}
		got, err := u.Test()
		if err != nil {
			t.Errorf("Test(%q) returned unexpected error: %v", c.url, err)
			continue
		}
		if got != c.want {
			t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
		}
	}
}

func TestUtoonBuildPages(t *testing.T) {
	// Live shape (2026-11-29): each page is emitted twice, once as a
	// lazyload <img data-src=...> placeholder and once as a plain <img
	// src=...>, so the reader yields 20 URLs for the 10 real pages.
	images := []string{
		"https://cdn.utoon.us/cdn/ReadEn/Baby%20Tyrant/Chapter%20100/001.webp",
		"https://cdn.utoon.us/cdn/ReadEn/Baby%20Tyrant/Chapter%20100/001.webp",
		"https://cdn.utoon.us/cdn/ReadEn/Baby%20Tyrant/Chapter%20100/002.webp",
		"https://cdn.utoon.us/cdn/ReadEn/Baby%20Tyrant/Chapter%20100/002.webp",
		"data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7",
		"/wp-content/uploads/fallback/003.webp",
	}

	pages := buildUtoonPages(images, "https://www.utoon.us")
	if len(pages) != 3 {
		t.Fatalf("got %d pages, want 3: %+v", len(pages), pages)
	}
	want := []string{
		"https://cdn.utoon.us/cdn/ReadEn/Baby%20Tyrant/Chapter%20100/001.webp",
		"https://cdn.utoon.us/cdn/ReadEn/Baby%20Tyrant/Chapter%20100/002.webp",
		"https://www.utoon.us/wp-content/uploads/fallback/003.webp",
	}
	for i, w := range want {
		if pages[i].URL != w {
			t.Errorf("page %d = %q, want %q", i+1, pages[i].URL, w)
		}
		if pages[i].Number != int64(i+1) {
			t.Errorf("page %d number = %d", i+1, pages[i].Number)
		}
	}
}

func TestUtoonAjaxConfigRe(t *testing.T) {
	html := `<script id="mangaverse-load-more-js-extra">
var mangaverse_ajax = {"ajax_url":"https://www.utoon.us/wp-admin/admin-ajax.php","nonce":"223204e60f","current_lang":"en"};
//# sourceURL=mangaverse-load-more-js-extra
</script>`

	m := utoonAjaxConfigRe.FindStringSubmatch(html)
	if len(m) < 3 {
		t.Fatalf("expected ajax config to be found, got %v", m)
	}
	if want := "https://www.utoon.us/wp-admin/admin-ajax.php"; m[1] != want {
		t.Errorf("ajax_url = %q, want %q", m[1], want)
	}
	if want := "223204e60f"; m[2] != want {
		t.Errorf("nonce = %q, want %q", m[2], want)
	}
}
