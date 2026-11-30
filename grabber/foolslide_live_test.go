// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/profile"
)

// TestFoolSlideLiveStructure is an opt-in, structure-only check against a real
// FoolSlide site. It verifies the selectors the generic family encodes (title,
// chapter list, chapter URLs) and deliberately does not download any page
// image: the archived FoolSlide sources do not carry a content license we can
// assert, so this is not a content authorization or download verification.
//
// Run with: P10_LIVE_FOOLSLIDE=1 go test ./grabber -run TestFoolSlideLiveStructure -v
func TestFoolSlideLiveStructure(t *testing.T) {
	if os.Getenv("P10_LIVE_FOOLSLIDE") == "" {
		t.Skip("set P10_LIVE_FOOLSLIDE=1 to run the live structure-only check")
	}
	const base = "https://reader.deathtollscans.net"
	const series = base + "/series/alice_or_alice/"

	p := profile.Profile{
		SchemaVersion:       1,
		ID:                  "live-foolslide-structure",
		Family:              profile.FamilyFoolSlide,
		Domains:             []string{"deathtollscans.net"},
		BaseURL:             base,
		Metadata:            profile.Metadata{Name: "Death Toll Scans", Language: "en"},
		License:             "unverified-structure-check",
		AuthorizationStatus: profile.AuthUnknown,
		VerificationStatus:  profile.VerifyUnverified,
	}
	p = p.Normalized()
	g := &Grabber{URL: series, Settings: &Settings{}}
	a := newProfileAdapter(g, profile.FamilyFoolSlide, nil, nil)
	// Test() consults a profile set when one is bound; the direct-profile path
	// is what verification uses, so bind the unverified profile explicitly.
	a.prof = p

	ok, err := a.Test()
	if err != nil || !ok {
		t.Fatalf("live structure Test() = %v, %v", ok, err)
	}
	title, err := a.FetchTitle()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(title), "alice") {
		t.Fatalf("unexpected title %q", title)
	}
	chapters, errs := a.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("chapter errors: %v", errs)
	}
	if len(chapters) < 10 {
		t.Fatalf("chapters = %d, expected the live listing", len(chapters))
	}
	if !strings.Contains(chapters[0].(*ProfileChapter).URL, "/read/alice_or_alice/") {
		t.Fatalf("unexpected chapter URL %q", chapters[0].(*ProfileChapter).URL)
	}
	t.Logf("live structure ok: title=%q chapters=%d first=%q", title, len(chapters), chapters[0].GetTitle())
}
