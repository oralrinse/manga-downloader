// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elboletaire/manga-downloader/profile"
)

// TestProfileAdapterMadaraListModeNoRefetch guards the common Madara case: when
// the chapter already renders as a list (no #single-pager) it must be parsed
// as-is, without any style=list round trip.
func TestProfileAdapterMadaraListModeNoRefetch(t *testing.T) {
	var requests int
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/rel/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><h1>Rel</h1>
<ul><li class="wp-manga-chapter"><a href="/manga/rel/1/">Chapter 1</a></li></ul></body></html>`))
	})
	mux.HandleFunc("/manga/rel/1/", func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = w.Write([]byte(`<html><body>
<div class="reading-content"><div class="page-break no-gaps"><img src="1.png"></div><div class="page-break no-gaps"><img src="2.png"></div></div>
</body></html>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMadara, srv.URL+"/manga/rel/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, _ := a.FetchChapters()
	if len(chapters) != 1 {
		t.Fatalf("chapters = %d", len(chapters))
	}
	ch, err := a.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(ch.Pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(ch.Pages))
	}
	if requests != 1 {
		t.Fatalf("chapter requests = %d, want 1 (no style=list refetch in list mode)", requests)
	}
	want := srv.URL + "/manga/rel/1/2.png"
	if ch.Pages[1].URL != want {
		t.Fatalf("page2 = %s, want %s", ch.Pages[1].URL, want)
	}
}

// TestProfileAdapterMangaReaderKeiSourceVariant pins the second upstream
// MangaReader rule set (KeiSource MangaReader.kt): #en-chapters > li.chapter-item
// and .container-reader-chapter > div > img. It must keep working alongside the
// Kotatsu selectors.
func TestProfileAdapterMangaReaderKeiSourceVariant(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/series/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>Kei Manga</h1>
<ul id="en-chapters"><li class="chapter-item"><a href="/series/7/">Chapter 7</a></li></ul>`))
	})
	mux.HandleFunc("/series/7/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<div class="container-reader-chapter"><div><img src="/k1.jpg"></div><div><img src="/k2.jpg"></div></div>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a := newTestAdapter(t, srv.URL, profile.FamilyMangaReader, srv.URL+"/series/")
	if ok, err := a.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, errs := a.FetchChapters()
	if len(errs) != 0 || len(chapters) != 1 {
		t.Fatalf("chapters = %d, errs = %v", len(chapters), errs)
	}
	ch, err := a.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if ch.PagesCount != 2 {
		t.Fatalf("pages = %d, want 2", ch.PagesCount)
	}
}
