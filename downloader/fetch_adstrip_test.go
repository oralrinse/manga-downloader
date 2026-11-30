// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// adStripPNG is a solid-colour banner shaped like the 720x83 strip renrensm.com
// splices between pages.
func adStripPNG(t testing.TB) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 720, 83))
	for x := 0; x < 720; x++ {
		for y := 0; y < 83; y++ {
			img.Set(x, y, color.RGBA{0x10, 0x10, 0x10, 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encoding the ad strip fixture: %v", err)
	}
	return buf.Bytes()
}

// TestValidateImageClassifiesAdStrip: a thin solid banner must carry the
// ErrAdStrip marker, while a page-shaped solid image must not (it is a
// placeholder, which stays fatal).
func TestValidateImageClassifiesAdStrip(t *testing.T) {
	strip := adStripPNG(t)
	err := ValidateImage(strip, "image/png")
	if err == nil {
		t.Fatal("a solid banner was accepted as a page")
	}
	if !errors.Is(err, ErrAdStrip) {
		t.Fatalf("error = %v, want ErrAdStrip", err)
	}

	pageShaped := encodePNG(t, solidImage(t, 640, 960))
	err = ValidateImage(pageShaped, "image/png")
	if err == nil {
		t.Fatal("a solid page-sized image was accepted as a page")
	}
	if errors.Is(err, ErrAdStrip) {
		t.Fatalf("a page-sized placeholder was classified as an ad strip: %v", err)
	}
}

// solidImage is a single-colour image of the given size.
func solidImage(t testing.TB, w, h int) image.Image {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{0x20, 0x30, 0x40, 0xff})
		}
	}
	return img
}

// TestFetchChapterSkipsInlineAdStrips: the strip is dropped, the real pages are
// kept, and the chapter still succeeds.
func TestFetchChapterSkipsInlineAdStrips(t *testing.T) {
	page := testPNG(t)
	strip := adStripPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ad" {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(strip)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(page)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/p1", server.URL+"/ad", server.URL+"/p3")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err != nil {
		t.Fatalf("an inline ad strip must not fail the chapter: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 real pages, got %d", len(files))
	}
	if files[0].Page != 1 || files[1].Page != 3 {
		t.Fatalf("unexpected page numbers: %d, %d", files[0].Page, files[1].Page)
	}
	for _, f := range files {
		if bytes.Equal(f.Data, strip) {
			t.Fatal("the ad strip was archived as a page")
		}
	}
}

// TestFetchChapterRejectsChapterOfOnlyAdStrips: a chapter made of banners is a
// placeholder wall, not a download.
func TestFetchChapterRejectsChapterOfOnlyAdStrips(t *testing.T) {
	strip := adStripPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(strip)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/a", server.URL+"/b", server.URL+"/c")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatalf("expected a failure, got %d files", len(files))
	}
	if files != nil {
		t.Fatalf("expected no files, got %d", len(files))
	}
	if !strings.Contains(err.Error(), "ad strips") && !strings.Contains(err.Error(), "no usable pages") {
		t.Fatalf("error = %v, want the ad-strip classification", err)
	}
}

// TestFetchChapterAdStripKeepsProgressHonest: the skipped page must not be
// reported as a downloaded page.
func TestFetchChapterAdStripKeepsProgressHonest(t *testing.T) {
	page := testPNG(t)
	strip := adStripPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ad" {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(strip)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(page)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/p1", server.URL+"/ad", server.URL+"/p3")

	// onprogress runs from the page goroutines, so the counter must be atomic.
	var downloaded atomic.Int32
	if _, err := FetchChapterContext(context.Background(), site, ch, func(inc, _ int, err error) {
		if err == nil {
			downloaded.Add(int32(inc))
		}
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := downloaded.Load(); got != 2 {
		t.Fatalf("progress counted %d pages, want 2 (the strip is not a page)", got)
	}
}
