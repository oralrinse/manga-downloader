// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// TestMangalibImageServerAndPages pins the fix for P14 E11: the constants
// endpoint still advertises img2.imglib.info ("main") as the page CDN, but
// that host 403s every request shape, while "secondary"
// (img3.cdnrulib.link) serves the same bytes with a Referer.
func TestMangalibImageServerAndPages(t *testing.T) {
	constants, err := os.ReadFile("testdata/mangalib/constants.json")
	if err != nil {
		t.Fatal(err)
	}
	chapter, err := os.ReadFile("testdata/mangalib/chapter.json")
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/constants":
			if r.URL.Query().Get("fields[]") != "imageServers" {
				t.Errorf("constants query = %q", r.URL.RawQuery)
			}
			_, _ = w.Write(constants)
		case "/api/manga/206--one-piece/chapter":
			_, _ = w.Write(chapter)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	oldAPI := mangalibApi
	mangalibApi = srv.URL + "/api"
	defer func() { mangalibApi = oldAPI }()

	m := NewMangalib(&Grabber{URL: srv.URL + "/manga/206--one-piece"})
	ch := &MangalibChapter{
		Chapter: Chapter{Number: 1, Title: "На заре приключений"},
		Volume:  "1",
		Num:     "1",
	}

	got, err := m.FetchChapter(ch)
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if got.PagesCount != 3 || len(got.Pages) != 3 {
		t.Fatalf("pages = %d/%d, want 3", got.PagesCount, len(got.Pages))
	}
	want := "https://img3.cdnrulib.link/manga/one-piece/chapters/54646/01.jpg"
	if got.Pages[0].URL != want {
		t.Errorf("page[0] = %q, want %q", got.Pages[0].URL, want)
	}
	if strings.Contains(got.Pages[0].URL, "img2.imglib.info") {
		t.Error("page urls still point at the 403ing img2.imglib.info CDN")
	}
}

func TestMangalibImageServerNoMatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"imageServers":[{"id":"secondary","url":"https://img2.hentaicdn.org","site_ids":[2]}]}}`))
	}))
	defer srv.Close()

	oldAPI := mangalibApi
	mangalibApi = srv.URL + "/api"
	defer func() { mangalibApi = oldAPI }()

	m := NewMangalib(&Grabber{URL: srv.URL + "/manga/206--one-piece"})
	if _, err := m.imageServer(); err == nil {
		t.Error("expected an error when no image server serves mangalib.me")
	}
}
