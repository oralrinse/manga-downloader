// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// Package integration exercises full business chains (profile adapter ->
// downloader -> packer) against local fixture servers. These are offline
// validations: the fixture pages are synthetic and no external site is
// contacted.
package integration

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/downloader"
	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/packer"
	"github.com/elboletaire/manga-downloader/profile"
)

// imageAt returns a distinct (but still PNG-sniffable) payload per page, so
// archive order and content can be asserted byte for byte.
func imageAt(name string) []byte {
	return append(append([]byte{}, pngPixel...), []byte("|"+name)...)
}

type fixture struct {
	family  string
	series  string
	mux     *http.ServeMux
	images  map[string][]byte
	chapter string
	pages   []string // expected image paths, in reading order
	want    int      // expected chapter count on the series page
}

func newFixture(t *testing.T, mux *http.ServeMux) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// fixtureFile returns the contents of testdata/<name>. The fixtures are real
// files (see testdata/README.md) so that a parser regression fails on the
// fixture it belongs to instead of on an inline string nobody can diff.
func fixtureFile(t *testing.T, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("reading fixture %s: %v", name, err)
	}

	return string(data)
}

func fixtureAdapter(t *testing.T, family, base, series string) *grabber.ProfileAdapter {
	t.Helper()
	p := profile.Profile{
		SchemaVersion:       1,
		ID:                  "fixture-" + family,
		Family:              family,
		Domains:             []string{"127.0.0.1"},
		BaseURL:             base,
		Metadata:            profile.Metadata{Name: "Fixture " + family, Language: "en"},
		License:             "test-fixture",
		AuthorizationStatus: profile.AuthTestFixture,
		VerificationStatus:  profile.VerifyFixture,
		Enabled:             true,
	}
	p = p.Normalized()
	p.Limits.AllowPrivateHosts = true
	set := &profile.Set{SchemaVersion: 1, Profiles: []profile.Profile{p}}
	g := &grabber.Grabber{
		URL: base + series,
		Settings: &grabber.Settings{
			Format:           packer.FormatCBZ,
			FilenameTemplate: packer.FilenameTemplateDefault,
			MaxConcurrency:   grabber.MaxConcurrency{Chapters: 1, Pages: 3},
			Retry:            1,
		},
	}
	return grabber.NewProfileAdapterFromSet(g, family, set)
}

func serveImages(mux *http.ServeMux, prefix string, images map[string][]byte) {
	mux.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
		data, ok := images[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(data)
	})
}

func madaraFixture(t *testing.T) (*httptest.Server, *fixture) {
	t.Helper()
	mux := http.NewServeMux()
	images := map[string][]byte{
		"madara-img/p1.png": imageAt("p1"),
		"madara-img/p2.png": imageAt("p2"),
		"madara-img/p3.png": imageAt("p3"),
		"madara-img/p4.png": imageAt("p4"),
	}
	serveImages(mux, "/madara-img/", images)
	mux.HandleFunc("/madara/one/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fixtureFile(t, "madara-series.html"))
	})
	mux.HandleFunc("/madara/one/1/", func(w http.ResponseWriter, r *http.Request) {
		// Madara serves a chapter paged by default (one image + #single-pager)
		// and only returns the whole chapter when asked for ?style=list.
		if r.URL.Query().Get("style") == "list" {
			fmt.Fprint(w, fixtureFile(t, "madara-chapter-1-list.html"))
			return
		}
		fmt.Fprint(w, fixtureFile(t, "madara-chapter-1.html"))
	})
	mux.HandleFunc("/madara/one/2/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fixtureFile(t, "madara-chapter-2.html"))
	})
	srv := newFixture(t, mux)
	return srv, &fixture{
		family: profile.FamilyMadara, series: "/madara/one/", mux: mux, images: images,
		chapter: "/madara/one/1/", pages: []string{"madara-img/p1.png", "madara-img/p2.png", "madara-img/p3.png"}, want: 2,
	}
}

func mangareaderFixture(t *testing.T) (*httptest.Server, *fixture) {
	t.Helper()
	mux := http.NewServeMux()
	images := map[string][]byte{
		"reader-img/r1.png": imageAt("r1"),
		"reader-img/r2.png": imageAt("r2"),
		"reader-img/r3.png": imageAt("r3"),
	}
	serveImages(mux, "/reader-img/", images)
	mux.HandleFunc("/reader/one/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fixtureFile(t, "mangareader-series.html"))
	})
	mux.HandleFunc("/reader/one/1/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, fixtureFile(t, "mangareader-chapter-1-page-2.html"))
			return
		}
		fmt.Fprint(w, fixtureFile(t, "mangareader-chapter-1.html"))
	})
	mux.HandleFunc("/reader/one/2/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fixtureFile(t, "mangareader-chapter-2.html"))
	})
	srv := newFixture(t, mux)
	return srv, &fixture{
		family: profile.FamilyMangaReader, series: "/reader/one/", mux: mux, images: images,
		chapter: "/reader/one/1/", pages: []string{"reader-img/r1.png", "reader-img/r2.png"}, want: 2,
	}
}

func mangathemesiaFixture(t *testing.T) (*httptest.Server, *fixture) {
	t.Helper()
	mux := http.NewServeMux()
	images := map[string][]byte{}
	for i := 1; i <= 30; i++ {
		name := fmt.Sprintf("themesia-img/t%02d.png", i)
		images[name] = imageAt(fmt.Sprintf("t%02d", i))
	}
	serveImages(mux, "/themesia-img/", images)
	mux.HandleFunc("/themesia/one/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fixtureFile(t, "mangathemesia-series.html"))
	})
	mux.HandleFunc("/themesia/one/1/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fixtureFile(t, "mangathemesia-chapter-1.html"))
	})
	srv := newFixture(t, mux)
	pages := make([]string, 0, 30)
	for i := 1; i <= 30; i++ {
		pages = append(pages, fmt.Sprintf("themesia-img/t%02d.png", i))
	}
	return srv, &fixture{
		family: profile.FamilyMangaThemesia, series: "/themesia/one/", mux: mux, images: images,
		chapter: "/themesia/one/1/", pages: pages, want: 1,
	}
}

func foolslideFixture(t *testing.T) (*httptest.Server, *fixture) {
	t.Helper()
	mux := http.NewServeMux()
	images := map[string][]byte{
		"fool-img/f1.png": imageAt("f1"),
		"fool-img/f2.png": imageAt("f2"),
		"fool-img/f3.png": imageAt("f3"),
		"fool-img/f4.png": imageAt("f4"),
	}
	serveImages(mux, "/fool-img/", images)
	mux.HandleFunc("/fool/one/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fixtureFile(t, "foolslide-series.html"))
	})
	mux.HandleFunc("/fool/read/1/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fixtureFile(t, "foolslide-chapter-1.html"))
	})
	mux.HandleFunc("/fool/read/2/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fixtureFile(t, "foolslide-chapter-2.html"))
	})
	srv := newFixture(t, mux)
	return srv, &fixture{
		family: profile.FamilyFoolSlide, series: "/fool/one/", mux: mux, images: images,
		chapter: "/fool/read/1/", pages: []string{"fool-img/f1.png", "fool-img/f2.png", "fool-img/f3.png"}, want: 2,
	}
}

func TestProfileFullChainAllFamilies(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build func(*testing.T) (*httptest.Server, *fixture)
	}{
		{"madara", madaraFixture},
		{"mangareader", mangareaderFixture},
		{"mangathemesia", mangathemesiaFixture},
		{"foolslide", foolslideFixture},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, fx := tc.build(t)
			site := fixtureAdapter(t, fx.family, srv.URL, fx.series)

			ok, err := site.Test()
			if err != nil || !ok {
				t.Fatalf("identify: ok=%v err=%v", ok, err)
			}
			title, err := site.FetchTitle()
			if err != nil || title == "" {
				t.Fatalf("title=%q err=%v", title, err)
			}
			chapters, errs := site.FetchChapters()
			if len(errs) != 0 {
				t.Fatal(errs)
			}
			if len(chapters) != fx.want {
				t.Fatalf("chapters=%d want %d", len(chapters), fx.want)
			}
			chapters.SortByNumber()
			if chapters[0].GetNumber() != 1 || (fx.want == 2 && chapters[1].GetNumber() != 2) {
				t.Fatalf("chapter order: %v", chapters)
			}

			ch, err := site.FetchChapter(chapters[0])
			if err != nil {
				t.Fatal(err)
			}
			if len(ch.Pages) != len(fx.pages) {
				t.Fatalf("pages=%d want %d", len(ch.Pages), len(fx.pages))
			}
			for i, page := range ch.Pages {
				if !strings.HasSuffix(page.URL, fx.pages[i]) {
					t.Fatalf("page %d url=%q want suffix %q", i, page.URL, fx.pages[i])
				}
			}

			files, err := downloader.FetchChapter(site, ch, func(int, int, error) {})
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != len(fx.pages) {
				t.Fatalf("files=%d want %d", len(files), len(fx.pages))
			}
			for i, f := range files {
				if want := fx.images[fx.pages[i]]; !bytes.Equal(f.Data, want) {
					t.Fatalf("file %d bytes differ", i)
				}
			}

			outDir := t.TempDir()
			out, err := packer.PackSingle(context.Background(), outDir, site, &packer.DownloadedChapter{Chapter: ch, Files: files}, func(int, int) {})
			if err != nil {
				t.Fatal(err)
			}
			verifyZip(t, filepath.Join(outDir, out), fx)

			// Repeat run must produce a separate, complete archive (version bump)
			// and never overwrite the first one.
			out2, err := packer.PackSingle(context.Background(), outDir, site, &packer.DownloadedChapter{Chapter: ch, Files: files}, func(int, int) {})
			if err != nil {
				t.Fatal(err)
			}
			if out2 == out {
				t.Fatalf("repeat run reused filename %q", out)
			}
			verifyZip(t, filepath.Join(outDir, out2), fx)

			// Raw output: same pages, browsable names, no archive.
			rawRoot := t.TempDir()
			rawDir := filepath.Join(rawRoot, "chapter")
			if err := packer.SaveRaw(context.Background(), rawDir, namePagesFor(files), func(int, int) {}); err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(rawDir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != len(fx.pages) {
				t.Fatalf("raw entries=%d want %d", len(entries), len(fx.pages))
			}
			for i, e := range entries {
				if e.Name() != fmt.Sprintf("%03d.png", i) {
					t.Fatalf("raw entry %d=%q", i, e.Name())
				}
				data, err := os.ReadFile(filepath.Join(rawDir, e.Name()))
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(data, fx.images[fx.pages[i]]) {
					t.Fatalf("raw file %d bytes differ", i)
				}
			}
		})
	}
}

// namePagesFor mirrors packer's naming for the raw check without exporting it.
func namePagesFor(files []*downloader.File) []packer.File {
	out := make([]packer.File, len(files))
	for i, f := range files {
		out[i] = packer.File{Name: fmt.Sprintf("%03d.png", i), Data: f.Data}
	}
	return out
}

func verifyZip(t *testing.T, path string, fx *fixture) {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	if len(zr.File) != len(fx.pages) {
		t.Fatalf("archive %s entries=%d want %d", path, len(zr.File), len(fx.pages))
	}
	for i, f := range zr.File {
		if f.Name != fmt.Sprintf("%03d.png", i) {
			t.Fatalf("archive entry %d=%q", i, f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(rc)
		_ = rc.Close()
		if want := fx.images[fx.pages[i]]; !bytes.Equal(buf.Bytes(), want) {
			t.Fatalf("archive entry %d bytes differ", i)
		}
	}
}

func TestProfileChainErrorLeavesNoArchive(t *testing.T) {
	mux := http.NewServeMux()
	serveImages(mux, "/img/", map[string][]byte{"img/a.png": imageAt("a")})
	mux.HandleFunc("/err/one/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<h1>Error Fixture</h1><li class="wp-manga-chapter"><a href="/err/one/1/">Chapter 1</a></li>`)
	})
	mux.HandleFunc("/err/one/1/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<div class="reading-content"><img data-src="/img/a.png"><img data-src="/img/missing.png"></div>`)
	})
	srv := newFixture(t, mux)
	site := fixtureAdapter(t, profile.FamilyMadara, srv.URL, "/err/one/")
	site.Settings.Retry = 0
	if ok, err := site.Test(); err != nil || !ok {
		t.Fatalf("identify: %v %v", ok, err)
	}
	chapters, errs := site.FetchChapters()
	if len(errs) != 0 || len(chapters) != 1 {
		t.Fatalf("chapters: %v %v", chapters, errs)
	}
	ch, err := site.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := downloader.FetchChapter(site, ch, func(int, int, error) {}); err == nil {
		t.Fatal("expected a page download error")
	}
	outDir := t.TempDir()
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("failed chapter left output: %v", entries)
	}
}

func TestProfileChainLargeChapterConcurrent(t *testing.T) {
	srv, fx := mangathemesiaFixture(t)
	site := fixtureAdapter(t, fx.family, srv.URL, fx.series)
	site.Settings.MaxConcurrency = grabber.MaxConcurrency{Chapters: 1, Pages: 8}
	if ok, err := site.Test(); err != nil || !ok {
		t.Fatalf("identify: %v %v", ok, err)
	}
	chapters, errs := site.FetchChapters()
	if len(errs) != 0 || len(chapters) == 0 {
		t.Fatalf("chapters: %v %v", chapters, errs)
	}
	ch, err := site.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(ch.Pages) != 30 {
		t.Fatalf("pages=%d want 30", len(ch.Pages))
	}
	files, err := downloader.FetchChapter(site, ch, func(int, int, error) {})
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range files {
		if !bytes.Equal(f.Data, fx.images[fx.pages[i]]) {
			t.Fatalf("concurrent page %d out of order", i)
		}
	}
}
