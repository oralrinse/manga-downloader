// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func manwaFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "manwa", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestManwaTest(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"https://manwauu.cc/comic/108", true},
		{"https://manwauu.cc/comic/108/3663", true},
		{"http://www.manwauu.cc/comic/108/3663", true},
		{"https://manwali.cc/comic/108", true},
		{"https://mwuu.cc/comic/108", true},
		{"https://manwari.cc/comic/108", true},
		{"https://manwadz.cc/comic/108", true},
		// non-comic pages are not claimed
		{"https://manwauu.cc/", false},
		{"https://manwauu.cc/comic/", false},
		// lookalike hosts must not match
		{"https://manwauu.cc.evil.io/comic/108", false},
		{"https://notmanwauu.cc/comic/108", false},
	}

	for _, tt := range tests {
		m := &Manwa{Grabber: &Grabber{URL: tt.url}}
		got, err := m.Test()
		if err != nil {
			t.Fatalf("Test(%q) returned error: %v", tt.url, err)
		}
		if got != tt.want {
			t.Errorf("Test(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}

func TestManwaComicID(t *testing.T) {
	tests := []struct {
		url  string
		want int64
	}{
		{"https://manwauu.cc/comic/108", 108},
		{"https://manwauu.cc/comic/108/3663", 108},
		{"https://manwauu.cc/comic/108/3663_2", 108},
	}
	for _, tt := range tests {
		m := &Manwa{Grabber: &Grabber{URL: tt.url}}
		got, err := m.comicID()
		if err != nil {
			t.Fatalf("comicID(%q): %v", tt.url, err)
		}
		if got != tt.want {
			t.Errorf("comicID(%q) = %d, want %d", tt.url, got, tt.want)
		}
	}
}

func manwaFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	series := manwaFixture(t, "series.html")
	chapters := manwaFixture(t, "chapters.json")
	page1 := manwaFixture(t, "images_page1.json")
	page2 := manwaFixture(t, "images_page2.json")
	baseJS := manwaFixture(t, "base.js")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/comic/108":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(series)
		case r.URL.Path == "/api/comic/108/chapters":
			w.Header().Set("Content-Type", "application/json")
			w.Write(chapters)
		case r.URL.Path == "/api/comic/image/3663":
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("page") == "1" {
				w.Write(page1)
				return
			}
			w.Write(page2)
		case r.URL.Path == "/static/assets/js/base.js":
			w.Header().Set("Content-Type", "application/javascript")
			w.Write(baseJS)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestManwaFixtureTitle(t *testing.T) {
	srv := manwaFixtureServer(t)

	m := &Manwa{Grabber: &Grabber{URL: srv.URL + "/comic/108"}}
	title, err := m.FetchTitle()
	if err != nil {
		t.Fatalf("FetchTitle: %v", err)
	}
	if want := "说谎的小狗会被吃掉的"; title != want {
		t.Errorf("title = %q, want %q", title, want)
	}
}

func TestManwaFixtureChapters(t *testing.T) {
	srv := manwaFixtureServer(t)

	m := &Manwa{Grabber: &Grabber{URL: srv.URL + "/comic/108"}}
	chapters, errs := m.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	// the unnumbered 番外 and the VIP/coin row are not free numbered chapters
	if len(chapters) != 2 {
		t.Fatalf("got %d chapters, want 2", len(chapters))
	}
	if got := chapters[0].GetNumber(); got != 1 {
		t.Errorf("first chapter number = %v, want 1", got)
	}
	if got := chapters[1].GetNumber(); got != 2 {
		t.Errorf("second chapter number = %v, want 2", got)
	}
	first, ok := chapters[0].(*ManwaChapter)
	if !ok {
		t.Fatalf("chapter type = %T, want *ManwaChapter", chapters[0])
	}
	if first.chapterID != 3663 {
		t.Errorf("chapter id = %d, want 3663", first.chapterID)
	}
	if got := first.GetSortOrder(); got != 1 {
		t.Errorf("SortOrder = %v, want 1", got)
	}
}

func TestManwaFixturePages(t *testing.T) {
	srv := manwaFixtureServer(t)

	m := &Manwa{Grabber: &Grabber{URL: srv.URL + "/comic/108"}}
	chapters, _ := m.FetchChapters()
	if len(chapters) == 0 {
		t.Fatal("no chapters parsed")
	}

	ch, err := m.FetchChapter(chapters[0])
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	// page 1 carries 4 rows but one has an empty URL; page 2 carries the last
	// image, so the adapter must have walked both feed pages
	if got := len(ch.Pages); got != 4 {
		t.Fatalf("got %d pages, want 4", got)
	}
	for i, page := range ch.Pages {
		if page.Number != int64(i+1) {
			t.Errorf("page %d number = %d, want %d", i, page.Number, i+1)
		}
		if page.URL == "" {
			t.Errorf("page %d has an empty URL", i)
		}
		if page.Transform == nil {
			t.Errorf("page %d has no Transform (the AES layer must be undone)", i)
		}
	}
	if got := ch.Pages[3].URL; got != "https://tu.mhttu.example/en_images/fixture/108/3663/3.jpg" {
		t.Errorf("last page URL = %q", got)
	}
	if ch.Language != "zh" {
		t.Errorf("Language = %q, want zh", ch.Language)
	}
}

func TestManwaImageKeyFromBaseJS(t *testing.T) {
	srv := manwaFixtureServer(t)

	m := &Manwa{Grabber: &Grabber{URL: srv.URL + "/comic/108"}}
	// the fixture publishes a different key than the compiled-in fallback, so a
	// match proves base.js was actually parsed
	if got, want := string(m.imageKey()), "11112222333344445555666677778888"; got != want {
		t.Errorf("imageKey() = %q, want %q", got, want)
	}
}

func TestManwaDecryptImage(t *testing.T) {
	plain := manwaFixture(t, "page.png")
	encrypted := manwaFixture(t, "page_enc.bin")
	key := []byte(manwaFallbackAESKey)

	if isPlainImage(encrypted) {
		t.Fatal("fixture page_enc.bin is not encrypted")
	}

	got, err := decryptManwaImage(encrypted, key)
	if err != nil {
		t.Fatalf("decryptManwaImage: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Errorf("decrypted bytes differ from page.png")
	}

	// an unencrypted page passes through untouched
	got, err = decryptManwaImage(plain, key)
	if err != nil {
		t.Fatalf("decryptManwaImage(plain): %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Errorf("plain image was modified")
	}
}

func TestManwaDecryptImageErrors(t *testing.T) {
	encrypted := manwaFixture(t, "page_enc.bin")
	key := []byte(manwaFallbackAESKey)

	if _, err := decryptManwaImage([]byte("too short"), key); err == nil {
		t.Error("expected an error for a short ciphertext")
	}
	if _, err := decryptManwaImage(encrypted[:len(encrypted)-1], key); err == nil {
		t.Error("expected an error for a misaligned ciphertext")
	}
	if _, err := decryptManwaImage(encrypted, []byte("short key")); err == nil {
		t.Error("expected an error for a short key")
	}
	// a wrong key must fail loudly rather than return garbage
	wrongKey := []byte("0123456789abcdef0123456789abcdef")
	if _, err := decryptManwaImage(encrypted, wrongKey); err == nil {
		t.Error("expected an error for a wrong key")
	}
}
