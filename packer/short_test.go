// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/downloader"
	"github.com/elboletaire/manga-downloader/grabber"
)

// realPageBytes returns a small but genuinely decodable PNG, so a page passes
// both the packer's extension sniff and downloader's image rules.
func realPageBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: uint8(x ^ y), A: 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encoding test page: %v", err)
	}
	return buf.Bytes()
}

// shortChapter builds a DownloadedChapter with a site-declared page count, the
// same number of listed page URLs and the same number of real image files.
func shortChapter(t *testing.T, declared int64) *DownloadedChapter {
	t.Helper()
	pages := make([]grabber.Page, declared)
	files := make([]*downloader.File, declared)
	for i := range pages {
		pages[i] = grabber.Page{Number: int64(i + 1), URL: "https://example.com/page"}
		files[i] = &downloader.File{Data: realPageBytes(t, 80, 120), Page: uint(i + 1)}
	}
	return &DownloadedChapter{
		Chapter: &grabber.Chapter{Number: 1, Title: "One", PagesCount: declared, Pages: pages},
		Files:   files,
	}
}

func TestShortChapterCommentRequiresAgreeingCounts(t *testing.T) {
	complete := shortChapter(t, 2)
	if got, want := shortChapterComment(complete), ShortChapterPrefix+" pages=2 declared=2"; got != want {
		t.Fatalf("comment = %q, want %q", got, want)
	}

	t.Run("missing file", func(t *testing.T) {
		ch := shortChapter(t, 2)
		ch.Files = ch.Files[:1]
		if got := shortChapterComment(ch); got != "" {
			t.Fatalf("comment = %q, want none when a page file is missing", got)
		}
	})
	t.Run("missing page URL", func(t *testing.T) {
		ch := shortChapter(t, 2)
		ch.Pages = ch.Pages[:1]
		if got := shortChapterComment(ch); got != "" {
			t.Fatalf("comment = %q, want none when a page URL is missing", got)
		}
	})
	t.Run("empty page data", func(t *testing.T) {
		ch := shortChapter(t, 2)
		ch.Files[1].Data = nil
		if got := shortChapterComment(ch); got != "" {
			t.Fatalf("comment = %q, want none for an empty page", got)
		}
	})
	t.Run("unknown declared count", func(t *testing.T) {
		ch := shortChapter(t, 2)
		ch.PagesCount = 0
		if got := shortChapterComment(ch); got != "" {
			t.Fatalf("comment = %q, want none when the site declared nothing", got)
		}
	})
	t.Run("nil chapter", func(t *testing.T) {
		if got := shortChapterComment(nil); got != "" {
			t.Fatalf("comment = %q, want none for a nil chapter", got)
		}
	})
}

func TestParseShortChapterComment(t *testing.T) {
	tests := []struct {
		comment  string
		pages    int64
		declared int64
		ok       bool
	}{
		{ShortChapterPrefix + " pages=2 declared=2", 2, 2, true},
		{ShortChapterPrefix + " pages=7 declared=7", 7, 7, true},
		{"", 0, 0, false},
		{"some other tool", 0, 0, false},
		{ShortChapterPrefix, 0, 0, false},
		{ShortChapterPrefix + " pages=2", 0, 0, false},
		{ShortChapterPrefix + " pages=0 declared=0", 0, 0, false},
		{ShortChapterPrefix + " pages=x declared=x", 0, 0, false},
		{ShortChapterPrefix + " pages=2 declared=3 extra", 0, 0, false},
	}
	for _, tt := range tests {
		pages, declared, ok := ParseShortChapterComment(tt.comment)
		if pages != tt.pages || declared != tt.declared || ok != tt.ok {
			t.Errorf("ParseShortChapterComment(%q) = (%d, %d, %v), want (%d, %d, %v)",
				tt.comment, pages, declared, ok, tt.pages, tt.declared, tt.ok)
		}
	}
}

func TestPackSingleWritesShortChapterEvidence(t *testing.T) {
	ch := shortChapter(t, 2)
	site := &fakeSite{title: "Test Series", template: FilenameTemplateDefault}

	dir := t.TempDir()
	name, err := PackSingle(context.Background(), dir, site, ch, func(int, int) {})
	if err != nil {
		t.Fatalf("PackSingle: %v", err)
	}

	r, err := zip.OpenReader(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("opening %s: %v", name, err)
	}
	defer r.Close()
	if want := ShortChapterPrefix + " pages=2 declared=2"; r.Comment != want {
		t.Fatalf("archive comment = %q, want %q", r.Comment, want)
	}
	if len(r.File) != 2 {
		t.Fatalf("archive holds %d entries, want 2", len(r.File))
	}
	if pages, declared, ok := ParseShortChapterComment(r.Comment); !ok || pages != 2 || declared != 2 {
		t.Fatalf("comment does not round-trip: (%d, %d, %v)", pages, declared, ok)
	}
}

func TestPackSingleOmitsEvidenceWhenAPageIsMissing(t *testing.T) {
	ch := shortChapter(t, 3)
	ch.Files = ch.Files[:2] // the site declared 3, only 2 arrived
	site := &fakeSite{title: "Test Series", template: FilenameTemplateDefault}

	dir := t.TempDir()
	name, err := PackSingle(context.Background(), dir, site, ch, func(int, int) {})
	if err != nil {
		t.Fatalf("PackSingle: %v", err)
	}
	r, err := zip.OpenReader(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("opening %s: %v", name, err)
	}
	defer r.Close()
	if r.Comment != "" {
		t.Fatalf("archive comment = %q, want none for a chapter missing a page", r.Comment)
	}
}

func TestPackBundleCarriesNoShortChapterEvidence(t *testing.T) {
	ch := shortChapter(t, 2)
	site := &fakeSite{title: "Test Series", template: FilenameTemplateDefault}

	dir := t.TempDir()
	name, err := PackBundle(context.Background(), dir, site, []*DownloadedChapter{ch}, "1-1", func(int, int) {})
	if err != nil {
		t.Fatalf("PackBundle: %v", err)
	}
	r, err := zip.OpenReader(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("opening %s: %v", name, err)
	}
	defer r.Close()
	if r.Comment != "" {
		t.Fatalf("bundle archive comment = %q, want none", r.Comment)
	}
}

func TestArchiveCBZRejectsEmptyPageData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "short.cbz")
	err := ArchiveCBZ(context.Background(), path, []File{{Name: "000.jpg", Data: nil}}, func(int, int) {})
	if err == nil {
		t.Fatal("ArchiveCBZ packed an empty entry")
	}
	if !strings.Contains(err.Error(), "no data") {
		t.Fatalf("error = %q, want it to name the empty entry", err.Error())
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("refused archive still exists at %s (stat error: %v)", path, statErr)
	}
}

// TestArchiveCBZVerifiesItsComment proves the comment is part of the
// pre-publish verification: archiveCBZ must reopen the temp file and compare.
func TestArchiveCBZVerifiesItsComment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "short.cbz")
	files := []File{{Name: "000.png", Data: realPageBytes(t, 80, 120)}}
	comment := ShortChapterPrefix + " pages=1 declared=1"
	if err := archiveCBZ(context.Background(), path, files, comment, func(int, int) {}); err != nil {
		t.Fatalf("archiveCBZ: %v", err)
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if r.Comment != comment {
		t.Fatalf("comment = %q, want %q", r.Comment, comment)
	}

	if err := verifyArchiveComment(path, comment); err != nil {
		t.Fatalf("verifyArchiveComment rejected the written comment: %v", err)
	}
	if err := verifyArchiveComment(path, ShortChapterPrefix+" pages=9 declared=9"); err == nil {
		t.Fatal("verifyArchiveComment accepted a wrong comment")
	}
}
