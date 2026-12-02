// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// placeholderPNG is a solid-colour landscape card, i.e. what nyxscans.com
// (800x348) and the Baozimh family on twmanga.com (970x126) interleave with
// real pages. It is wider than it is tall, which no manga page is.
func placeholderPNG(t testing.TB) []byte {
	t.Helper()
	return encodePNG(t, solidImage(t, 800, 348))
}

// TestValidateImageClassifiesPlaceholderCard pins the classification: a
// landscape solid image is a skippable placeholder card, while a solid
// page-shaped image is still a fatal blank page.
func TestValidateImageClassifiesPlaceholderCard(t *testing.T) {
	err := ValidateImage(placeholderPNG(t), "image/png")
	if err == nil {
		t.Fatal("a solid placeholder card was accepted as a page")
	}
	if !errors.Is(err, ErrPlaceholder) {
		t.Fatalf("error = %v, want ErrPlaceholder", err)
	}
	if errors.Is(err, ErrAdStrip) {
		t.Fatalf("a card is not an ad strip: %v", err)
	}
	// A blank page keeps the old, fatal behaviour: it is portrait like every
	// real page, so the shape rule cannot tell it apart from art.
	blankPage := encodePNG(t, solidImage(t, 640, 960))
	err = ValidateImage(blankPage, "image/png")
	if err == nil {
		t.Fatal("a blank page-sized image was accepted as a page")
	}
	if errors.Is(err, ErrPlaceholder) || errors.Is(err, ErrAdStrip) {
		t.Fatalf("a blank page must stay a hard failure, got %v", err)
	}
}

// TestValidateImagePlaceholderBoundary: the rule is "not portrait". A square
// solid image is a card (no page is square), a 1-pixel-taller image is not a
// page either but the shape test only claims non-portrait frames.
func TestValidateImagePlaceholderBoundary(t *testing.T) {
	square := encodePNG(t, solidImage(t, 500, 500))
	if err := ValidateImage(square, "image/png"); !errors.Is(err, ErrPlaceholder) {
		t.Fatalf("square solid image: error = %v, want ErrPlaceholder", err)
	}
	portrait := encodePNG(t, solidImage(t, 500, 501))
	err := ValidateImage(portrait, "image/png")
	if err == nil {
		t.Fatal("a solid portrait image was accepted as a page")
	}
	if errors.Is(err, ErrPlaceholder) || errors.Is(err, ErrAdStrip) {
		t.Fatalf("portrait solid image must stay fatal, got %v", err)
	}
}

// TestFetchChapterSkipsPlaceholderCard: one card in a chapter is dropped, the
// real pages are kept and the chapter succeeds.
func TestFetchChapterSkipsPlaceholderCard(t *testing.T) {
	page := testPNG(t)
	card := placeholderPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		if r.URL.Path == "/card" {
			_, _ = w.Write(card)
			return
		}
		_, _ = w.Write(page)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/p1", server.URL+"/card", server.URL+"/p3")

	var downloaded int
	files, err := FetchChapterContext(context.Background(), site, ch, func(inc, _ int, err error) {
		if err == nil {
			downloaded += inc
		}
	})
	if err != nil {
		t.Fatalf("a single placeholder card must not fail the chapter: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 real pages, got %d", len(files))
	}
	if downloaded != 2 {
		t.Fatalf("progress counted %d pages, want 2 (the card is not a page)", downloaded)
	}
	for _, f := range files {
		if bytes.Equal(f.Data, card) {
			t.Fatal("the placeholder card was archived as a page")
		}
	}
}

// TestFetchChapterRejectsMostlyPlaceholderCards: a chapter that lost half of
// its pages to cards is not a download, so the guard trips at >= 50%.
func TestFetchChapterRejectsMostlyPlaceholderCards(t *testing.T) {
	page := testPNG(t)
	card := placeholderPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		if strings.HasSuffix(r.URL.Path, "card") {
			_, _ = w.Write(card)
			return
		}
		_, _ = w.Write(page)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/p1", server.URL+"/a-card", server.URL+"/p3", server.URL+"/b-card")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatalf("a chapter that lost half its pages must fail, got %d files", len(files))
	}
	if files != nil {
		t.Fatalf("expected no files, got %d", len(files))
	}
	if !strings.Contains(err.Error(), "placeholder cards") {
		t.Fatalf("error = %v, want the placeholder classification", err)
	}
}

// TestFetchChapterCountsCardsAndStripsTogether: the guard is about lost pages,
// not about which classification caused the loss, so one card plus one strip in
// a four-page chapter trips it.
func TestFetchChapterCountsCardsAndStripsTogether(t *testing.T) {
	page := testPNG(t)
	card := placeholderPNG(t)
	strip := adStripPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		switch {
		case r.URL.Path == "/card":
			_, _ = w.Write(card)
		case r.URL.Path == "/strip":
			_, _ = w.Write(strip)
		default:
			_, _ = w.Write(page)
		}
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/p1", server.URL+"/card", server.URL+"/p3", server.URL+"/strip")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatalf("a chapter that lost half its pages must fail, got %d files", len(files))
	}
	if files != nil {
		t.Fatalf("expected no files, got %d", len(files))
	}
	msg := err.Error()
	if !strings.Contains(msg, "placeholder cards") && !strings.Contains(msg, "ad strips") {
		t.Fatalf("error = %v, want a skip classification", err)
	}
}

// TestFetchChapterRejectsChapterOfOnlyCards: a chapter made only of cards is a
// placeholder wall, not a download.
func TestFetchChapterRejectsChapterOfOnlyCards(t *testing.T) {
	card := placeholderPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(card)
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
	if !strings.Contains(err.Error(), "placeholder cards") && !strings.Contains(err.Error(), "no usable pages") {
		t.Fatalf("error = %v, want the placeholder classification", err)
	}
}

// TestPlaceholderDiagnosticsStayUseful: the error still names the URL, size and
// class, so a skipped page can be investigated from the log alone.
func TestPlaceholderDiagnosticsStayUseful(t *testing.T) {
	err := ValidateImage(placeholderPNG(t), "image/png")
	var verr *ImageValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("error = %v, want *ImageValidationError", err)
	}
	if verr.Length != len(placeholderPNG(t)) {
		t.Fatalf("Length = %d, want %d", verr.Length, len(placeholderPNG(t)))
	}
	if !strings.Contains(verr.Class, "800x348") {
		t.Fatalf("Class = %q, want the decoded dimensions", verr.Class)
	}
	if !strings.Contains(verr.Class, "placeholder card") {
		t.Fatalf("Class = %q, want the placeholder classification", verr.Class)
	}
}
