// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

// paperImage is a solid image of one colour, used to pin which solids count as
// a legitimate blank page and which stay placeholders.
func paperImage(t testing.TB, w, h int, c color.RGBA) image.Image {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, c)
		}
	}
	return img
}

// TestValidateImageKeepsBlankWhitePage pins the readfairytail.com case: a scan
// that contains a plain empty page must not lose the whole chapter. White and
// near-white solids are pages; grey, saturated and transparent solids are not.
func TestValidateImageKeepsBlankWhitePage(t *testing.T) {
	white := encodePNG(t, paperImage(t, 640, 960, color.RGBA{0xff, 0xff, 0xff, 0xff}))
	if err := ValidateImage(white, "image/png"); err != nil {
		t.Fatalf("a pure white page was rejected: %v", err)
	}

	nearWhite := encodePNG(t, paperImage(t, 640, 960, color.RGBA{0xf6, 0xf5, 0xf2, 0xff}))
	if err := ValidateImage(nearWhite, "image/png"); err != nil {
		t.Fatalf("a near-white page was rejected: %v", err)
	}

	// A light grey card is what a site shows when it cannot serve a page.
	grey := encodePNG(t, paperImage(t, 640, 960, color.RGBA{0xd8, 0xd8, 0xd8, 0xff}))
	err := ValidateImage(grey, "image/png")
	if err == nil {
		t.Fatal("a light grey solid was accepted as a page")
	}
	if errors.Is(err, ErrPlaceholder) || errors.Is(err, ErrAdStrip) {
		t.Fatalf("a page-shaped grey solid must stay a hard failure, got %v", err)
	}

	// A transparent solid is never paper, even when its colour is white.
	transparent := encodePNG(t, paperImage(t, 640, 960, color.RGBA{0xff, 0xff, 0xff, 0x00}))
	if err := ValidateImage(transparent, "image/png"); err == nil {
		t.Fatal("a fully transparent solid was accepted as a page")
	}
}
