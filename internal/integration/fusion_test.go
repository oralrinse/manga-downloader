// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// Package integration exercises the full fusion path (profile adapter ->
// downloader -> packer) against a local fixture server. No external site is
// ever contacted.
package integration

import (
	"archive/zip"
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/elboletaire/manga-downloader/downloader"
	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/packer"
	"github.com/elboletaire/manga-downloader/profile"
)

// pngPixel is a page-sized PNG (400×600). The downloader rejects anything
// smaller than minImageEdge/minImagePixels as a placeholder (P14 P0-3), so a
// 1×1 fixture would now be refused before it ever reaches the packer.
var pngPixel = pagePNGBytes()

// pagePNGBytes builds a non-uniform page image: a gradient, because a single
// flat colour is itself classified as a placeholder.
func pagePNGBytes() []byte {
	const w, h = 400, 600
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 0x80, A: 0xff})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic("encoding fixture page: " + err.Error())
	}

	return buf.Bytes()
}

func TestFixtureFullChain(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/one/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><h1>Fixture Manga</h1>
<li class="wp-manga-chapter"><a href="/manga/one/1/">Chapter 1</a></li></body></html>`))
	})
	mux.HandleFunc("/manga/one/1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<div class="reading-content">
<img data-src="/img/a.png"><img data-src="/img/b.png"></div>`))
	})
	mux.HandleFunc("/img/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngPixel)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	p := profile.Profile{
		SchemaVersion:       1,
		ID:                  "fixture-chain",
		Family:              profile.FamilyMadara,
		Domains:             []string{"127.0.0.1"},
		BaseURL:             srv.URL,
		Metadata:            profile.Metadata{Name: "Fixture Manga", Language: "en"},
		License:             "test-fixture",
		AuthorizationStatus: profile.AuthTestFixture,
		VerificationStatus:  profile.VerifyFixture,
		Enabled:             true,
	}
	p = p.Normalized()
	p.Limits.AllowPrivateHosts = true
	set := &profile.Set{SchemaVersion: 1, Profiles: []profile.Profile{p}}

	g := &grabber.Grabber{
		URL: srv.URL + "/manga/one/",
		Settings: &grabber.Settings{
			Format:           packer.FormatCBZ,
			FilenameTemplate: packer.FilenameTemplateDefault,
			MaxConcurrency:   grabber.MaxConcurrency{Chapters: 1, Pages: 2},
			Retry:            1,
		},
	}
	site := grabber.NewProfileAdapterFromSet(g, profile.FamilyMadara, set)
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
	files, err := downloader.FetchChapter(site, ch, func(int, int, error) {})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out, err := packer.PackSingle(context.Background(), dir, site, &packer.DownloadedChapter{Chapter: ch, Files: files}, func(int, int) {})
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(filepath.Join(dir, filepath.Base(out)))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	if len(zr.File) != 2 {
		t.Fatalf("archive entries = %d, want 2", len(zr.File))
	}
	for _, f := range zr.File {
		if filepath.Ext(f.Name) != ".png" {
			t.Fatalf("unexpected entry %q", f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(rc)
		_ = rc.Close()
		if !bytes.Equal(buf.Bytes(), pngPixel) {
			t.Fatalf("entry %q bytes differ", f.Name)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.Base(out))); err != nil {
		t.Fatal(err)
	}
}
