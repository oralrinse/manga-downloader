// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// omegascansFixture reads a page captured verbatim from omegascans.org during
// P22 (sha256s are recorded in docs/p22/fixtures/MANIFEST.md).
func omegascansFixture(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join("testdata", "omegascans", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return string(data)
}

// TestOmegascansFlightImages pins the reader shape: the page URLs are not in
// the DOM at all, they sit behind the `"images":"$2b"` indirection in the RSC
// flight payload, and their order is the page order.
func TestOmegascansFlightImages(t *testing.T) {
	stream, err := nextFlightStream(omegascansFixture(t, "chapter-1.direct.html"))
	if err != nil {
		t.Fatalf("flight stream: %v", err)
	}

	urls, err := FlightImages(stream)
	if err != nil {
		t.Fatalf("FlightImages: %v", err)
	}
	if len(urls) != 14 {
		t.Fatalf("images = %d, want 14", len(urls))
	}
	seen := map[string]bool{}
	for i, u := range urls {
		if !strings.HasPrefix(u, "https://media.omegascans.org/file/zFSsXt/uploads/series/get-out/") {
			t.Errorf("page %d: unexpected URL %s", i+1, u)
		}
		if !strings.Contains(u, "/1786465945658-an6ldr/") {
			t.Errorf("page %d: unexpected chapter dir in %s", i+1, u)
		}
		if seen[u] {
			t.Errorf("page %d: duplicate URL %s", i+1, u)
		}
		seen[u] = true
	}
	if want := "/01-"; !strings.Contains(urls[0], want) {
		t.Errorf("first page = %s, want a %q page", urls[0], want)
	}
	if want := "/14-"; !strings.Contains(urls[13], want) {
		t.Errorf("last page = %s, want a %q page", urls[13], want)
	}
}

// TestOmegascansPaywalledChapterIsAnError: the paid newest chapter still
// renders a reader, but its payload lists no images. That must be an error, not
// an empty or short chapter archive.
func TestOmegascansPaywalledChapterIsAnError(t *testing.T) {
	stream, err := nextFlightStream(omegascansFixture(t, "chapter-21.direct.html"))
	if err != nil {
		t.Fatalf("flight stream: %v", err)
	}
	if _, err := FlightImages(stream); err == nil {
		t.Fatal("FlightImages accepted a paywalled chapter with no images")
	}
}

// TestFlightImagesInlineArray covers the other shape the same platform uses
// when the array is not hoisted into its own stream row.
func TestFlightImagesInlineArray(t *testing.T) {
	stream := "\n1:{\"chapter\":{\"images\":[\"https://cdn.example/a.jpg\",\"https://cdn.example/b.jpg\"]}}"
	urls, err := FlightImages(stream)
	if err != nil {
		t.Fatalf("FlightImages: %v", err)
	}
	if len(urls) != 2 || urls[1] != "https://cdn.example/b.jpg" {
		t.Fatalf("urls = %v", urls)
	}
	if _, err := FlightImages("\n1:{\"images\":[]}"); err == nil {
		t.Fatal("FlightImages accepted an empty image list")
	}
}

// TestOmegascansSeriesPage covers the two values the adapter takes from the
// series page: the numeric id the chapter API needs and the visible title.
func TestOmegascansSeriesPage(t *testing.T) {
	body := omegascansFixture(t, "series-get-out.direct.html")
	if got := omegascansSeriesID(body); got != "789" {
		t.Fatalf("series id = %q, want 789", got)
	}
	tm := omegascansTitleRe.FindStringSubmatch(body)
	if tm == nil {
		t.Fatal("series title not found")
	}
	if got := strings.TrimSpace(stripTags(tm[1])); got != "Get Out!" {
		t.Fatalf("title = %q, want %q", got, "Get Out!")
	}
}

// TestOmegascansChaptersFromAPI pins the chapter list and the paywall rule on a
// captured API response: the newest chapter (price 12, free_at 2026-12-05) is
// skipped, the other 20 are listed newest first with their reader URLs.
func TestOmegascansChaptersFromAPI(t *testing.T) {
	body := omegascansFixture(t, "api-chapter-query-789.json")
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

	chapters, paid, err := omegascansChaptersFromAPI(body, "https://omegascans.org/series/get-out", now)
	if err != nil {
		t.Fatalf("chapters: %v", err)
	}
	if paid != 1 {
		t.Errorf("paid = %d, want 1", paid)
	}
	if len(chapters) != 20 {
		t.Fatalf("chapters = %d, want 20", len(chapters))
	}
	first := chapters[0].(*OmegascansChapter)
	if first.Number != 20 || first.URL != "https://omegascans.org/series/get-out/chapter-20" {
		t.Errorf("first chapter = %+v", first)
	}
	last := chapters[19].(*OmegascansChapter)
	if last.Number != 1 {
		t.Errorf("last chapter number = %v, want 1", last.Number)
	}

	// once free_at has passed the same chapter is listed
	later := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	chapters, paid, err = omegascansChaptersFromAPI(body, "https://omegascans.org/series/get-out", later)
	if err != nil {
		t.Fatalf("chapters after free_at: %v", err)
	}
	if paid != 0 || len(chapters) != 21 {
		t.Errorf("after free_at: paid=%d chapters=%d, want 0/21", paid, len(chapters))
	}
}
