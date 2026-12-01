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

	"github.com/gen2brain/avif"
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

// bannerPNG is a non-uniform image of the given size: a gradient with noise,
// i.e. what a watermark banner looks like after decoding. komiku.org splices
// 928x60 KOMIKU.ORG watermarks between pages; because they carry text the
// uniform-colour test cannot see them, so only their shape gives them away.
func bannerPNG(t testing.TB, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{uint8(x * 7), uint8(y * 11), uint8((x ^ y) * 3), 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encoding the banner fixture: %v", err)
	}
	return buf.Bytes()
}

// TestValidateImageClassifiesBannerShapedAdStrip pins the shape rule: a wide
// or tall thin image is a banner (skippable), while an icon and a real page
// are not.
func TestValidateImageClassifiesBannerShapedAdStrip(t *testing.T) {
	cases := []struct {
		name        string
		w, h        int
		wantStrip   bool
		wantFailure bool
	}{
		{"komiku 928x60 watermark", 928, 60, true, true},
		{"vertical 60x928 banner", 60, 928, true, true},
		{"96x96 icon", 96, 96, false, true},
		{"real page 640x960", 640, 960, false, false},
		{"webtoon slice 800x8000", 800, 8000, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := bannerPNG(t, tc.w, tc.h)
			err := ValidateImage(data, "image/png")
			if tc.wantFailure && err == nil {
				t.Fatalf("%dx%d was accepted as a page", tc.w, tc.h)
			}
			if !tc.wantFailure && err != nil {
				t.Fatalf("%dx%d was rejected: %v", tc.w, tc.h, err)
			}
			if got := errors.Is(err, ErrAdStrip); got != tc.wantStrip {
				t.Fatalf("%dx%d: ErrAdStrip = %v, want %v (err = %v)", tc.w, tc.h, got, tc.wantStrip, err)
			}
		})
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

// TestValidateImageClassifiesAVIFBanner: AVIF pages skip the pixel-level
// placeholder check (WASM decode cost), but the banner-shape rule only needs
// the header, so a thin AVIF artwork banner must be skippable rather than a
// fatal dimension error.
func TestValidateImageClassifiesAVIFBanner(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 928, 60))
	for x := 0; x < 928; x++ {
		for y := 0; y < 60; y++ {
			img.Set(x, y, color.RGBA{uint8(x * 5), uint8(y * 13), 0x40, 0xff})
		}
	}
	var buf bytes.Buffer
	if err := avif.Encode(&buf, img, avif.Options{Quality: 60, Speed: 10}); err != nil {
		t.Fatalf("encoding the AVIF banner fixture: %v", err)
	}
	err := ValidateImage(buf.Bytes(), "image/avif")
	if err == nil {
		t.Fatal("a thin AVIF banner was accepted as a page")
	}
	if !errors.Is(err, ErrAdStrip) {
		t.Fatalf("error = %v, want ErrAdStrip", err)
	}
}

// TestFetchChapterRejectsHalfAdStrips: losing half of a chapter is not a
// download. The guard trips at >= 50%, including exactly half.
func TestFetchChapterRejectsHalfAdStrips(t *testing.T) {
	page := testPNG(t)
	strip := adStripPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		if strings.HasSuffix(r.URL.Path, "ad") {
			_, _ = w.Write(strip)
			return
		}
		_, _ = w.Write(page)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/p1", server.URL+"/a-ad", server.URL+"/p3", server.URL+"/b-ad")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatalf("a chapter that lost half its pages must fail, got %d files", len(files))
	}
	if files != nil {
		t.Fatalf("expected no files, got %d", len(files))
	}
	if !strings.Contains(err.Error(), "ad strips") {
		t.Fatalf("error = %v, want the ad-strip classification", err)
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

// TestFetchChapterSkipsBannerShapedAdStrip: a text-carrying banner (komiku.org)
// is skipped exactly like a solid one, and the chapter still succeeds.
func TestFetchChapterSkipsBannerShapedAdStrip(t *testing.T) {
	page := testPNG(t)
	banner := bannerPNG(t, 928, 60)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		if r.URL.Path == "/banner" {
			_, _ = w.Write(banner)
			return
		}
		_, _ = w.Write(page)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/p1", server.URL+"/banner", server.URL+"/p3")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err != nil {
		t.Fatalf("a spliced banner must not fail the chapter: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 real pages, got %d", len(files))
	}
	for _, f := range files {
		if bytes.Equal(f.Data, banner) {
			t.Fatal("the banner was archived as a page")
		}
	}
}
