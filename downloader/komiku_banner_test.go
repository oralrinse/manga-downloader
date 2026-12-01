// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"bytes"
	"context"
	"errors"
	"image"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

// The fixtures in testdata/komiku are real komiku.org bytes, not synthetic
// images (see testdata/komiku/MANIFEST.md for URLs and hashes):
//
//   - banner-928x60.webp is the "KOMIKU.ORG" watermark that chapter 350 of
//     Overgeared New splices between pages. It carries text, so the
//     uniform-colour test cannot see it; only its 928x60 shape gives it away.
//   - page-445x640.jpg is an ordinary interior page from the same site.
const (
	komikuBannerFile = "testdata/komiku/banner-928x60.webp"
	komikuPageFile   = "testdata/komiku/page-445x640.jpg"
)

func readKomikuFixture(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("reading the komiku fixture %s: %v", name, err)
	}
	return data
}

// TestKomikuBannerFixtureIsARealNonUniformBanner pins the facts the rest of the
// tests rely on: the fixture decodes as WebP, is 928x60, and is NOT a
// uniform-colour placeholder. If someone replaces it with a synthetic solid
// bar the banner test below would pass for the wrong reason, so this test
// fails instead.
func TestKomikuBannerFixtureIsARealNonUniformBanner(t *testing.T) {
	data := readKomikuFixture(t, komikuBannerFile)
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("the banner fixture does not decode: %v", err)
	}
	if format != "webp" {
		t.Fatalf("banner fixture format = %q, want webp", format)
	}
	if cfg.Width != 928 || cfg.Height != 60 {
		t.Fatalf("banner fixture is %dx%d, want 928x60", cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decoding the banner fixture pixels: %v", err)
	}
	if problem := uniformImageProblem(img); problem != "" {
		t.Fatalf("banner fixture is uniform (%s); it must carry artwork/text so the shape rule is what catches it", problem)
	}
	if !bannerShaped(cfg.Width, cfg.Height) {
		t.Fatalf("bannerShaped(%d, %d) = false, the fixture no longer exercises the rule", cfg.Width, cfg.Height)
	}
}

// TestValidateImageClassifiesRealKomikuBanner is the positive regression: the
// real komiku.org watermark must be reported as a skippable ad strip (so the
// chapter continues) rather than as a fatal placeholder-size error (which used
// to abort the whole chapter with "placeholder-sized image (928x60, minimum
// edge 64 px)").
func TestValidateImageClassifiesRealKomikuBanner(t *testing.T) {
	data := readKomikuFixture(t, komikuBannerFile)
	err := ValidateImage(data, "image/webp")
	if err == nil {
		t.Fatal("the real komiku banner was accepted as a page")
	}
	if !errors.Is(err, ErrAdStrip) {
		t.Fatalf("error = %v, want ErrAdStrip", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "banner-shaped image (928x60") {
		t.Fatalf("error = %q, want the banner-shape classification", msg)
	}
	// The old, fatal classification must not come back: a thin banner has to be
	// skipped, not treated as a broken page.
	if strings.Contains(msg, "minimum edge") || strings.Contains(msg, "too small to be a page") {
		t.Fatalf("error = %q, still uses the fatal placeholder-size class", msg)
	}
}

// TestValidateImageAcceptsRealKomikuPage is the negative regression: an
// ordinary page from the same site must keep passing, i.e. the banner rule
// must not start rejecting portrait manga pages.
func TestValidateImageAcceptsRealKomikuPage(t *testing.T) {
	data := readKomikuFixture(t, komikuPageFile)
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("the page fixture does not decode: %v", err)
	}
	if format != "jpeg" {
		t.Fatalf("page fixture format = %q, want jpeg", format)
	}
	if cfg.Width != 445 || cfg.Height != 640 {
		t.Fatalf("page fixture is %dx%d, want 445x640", cfg.Width, cfg.Height)
	}
	if bannerShaped(cfg.Width, cfg.Height) {
		t.Fatalf("bannerShaped(%d, %d) = true for a normal page", cfg.Width, cfg.Height)
	}
	if err := ValidateImage(data, "image/jpeg"); err != nil {
		t.Fatalf("a real page was rejected: %v", err)
	}
}

// TestFetchChapterSkipsRealKomikuBanner drives the real bytes through the
// download path: the banner is dropped, both real pages are kept and
// numbered, the banner never reaches the page list, and progress does not
// count it.
func TestFetchChapterSkipsRealKomikuBanner(t *testing.T) {
	banner := readKomikuFixture(t, komikuBannerFile)
	page := readKomikuFixture(t, komikuPageFile)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/banner" {
			w.Header().Set("Content-Type", "image/webp")
			_, _ = w.Write(banner)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(page)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/p1", server.URL+"/banner", server.URL+"/p3")

	var downloaded atomic.Int32
	files, err := FetchChapterContext(context.Background(), site, ch, func(inc, _ int, err error) {
		if err == nil {
			downloaded.Add(int32(inc))
		}
	})
	if err != nil {
		t.Fatalf("a spliced komiku banner must not fail the chapter: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 real pages, got %d", len(files))
	}
	if files[0].Page != 1 || files[1].Page != 3 {
		t.Fatalf("unexpected page numbers: %d, %d", files[0].Page, files[1].Page)
	}
	for _, f := range files {
		if bytes.Equal(f.Data, banner) {
			t.Fatal("the komiku banner was archived as a page")
		}
	}
	if got := downloaded.Load(); got != 2 {
		t.Fatalf("progress counted %d pages, want 2 (the banner is not a page)", got)
	}
}

// TestKomikuBannerRuleBoundaries covers the cases next to the real one, so the
// shape rule and the solid-colour rule stay distinguishable: a solid strip is
// still skippable, while a non-banner-shaped non-solid page is accepted.
func TestKomikuBannerRuleBoundaries(t *testing.T) {
	realPage := readKomikuFixture(t, komikuPageFile)

	solidStrip := encodePNG(t, solidImage(t, 928, 60))
	if err := ValidateImage(solidStrip, "image/png"); !errors.Is(err, ErrAdStrip) {
		t.Fatalf("solid strip: error = %v, want ErrAdStrip", err)
	}

	// A non-solid image that is only mildly wide is a page, not a banner.
	widePage := bannerPNG(t, 640, 300)
	if err := ValidateImage(widePage, "image/png"); err != nil {
		t.Fatalf("640x300 artwork was rejected: %v", err)
	}

	// The real page stays accepted when it is the only thing in a chapter.
	if err := ValidateImage(realPage, "image/jpeg"); err != nil {
		t.Fatalf("real page rejected: %v", err)
	}
}
