// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// Package integration exercises the full fusion path (profile adapter ->
// downloader -> packer) against a local fixture server. No external site is
// ever contacted.
package integration

import (
	"archive/zip"
	"bytes"
	"context"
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

var pngPixel = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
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
