// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package profile

import (
	"strings"
	"testing"
)

// TestEmbeddedBundleCarriesCuratedOverrides: the komiku.org selectors found
// during live verification must ship inside the binary, not only in one
// machine's overlay - a clean checkout has to parse that site.
func TestEmbeddedBundleCarriesCuratedOverrides(t *testing.T) {
	set, err := Embedded()
	if err != nil {
		t.Fatalf("Embedded(): %v", err)
	}
	var got *Profile
	for i := range set.Profiles {
		if set.Profiles[i].ID == "auto-mangareader-komiku.org" {
			got = &set.Profiles[i]
			break
		}
	}
	if got == nil {
		t.Fatal("auto-mangareader-komiku.org is missing from the embedded bundle")
	}
	if !strings.Contains(got.Selectors.ChapterList, "Daftar_Chapter") {
		t.Fatalf("chapter_list selector = %q, want the komiku table selector", got.Selectors.ChapterList)
	}
	if got.Selectors.ChapterLink != "a[href]" {
		t.Fatalf("chapter_link selector = %q, want a[href]", got.Selectors.ChapterLink)
	}
	if !strings.Contains(got.Selectors.PageImage, "Baca_Komik") {
		t.Fatalf("page_image selector = %q, want the komiku reader selector", got.Selectors.PageImage)
	}
	if got.Limits.MaxChapters != 2000 {
		t.Fatalf("max_chapters = %d, want 2000 (one-piece has 1219 rows)", got.Limits.MaxChapters)
	}
}

// TestEmbeddedOverridesAreStrict: the shipped override file must decode with
// unknown fields rejected, so a typo fails the build instead of the download.
func TestEmbeddedOverridesAreStrict(t *testing.T) {
	set, err := Embedded()
	if err != nil {
		t.Fatalf("Embedded(): %v", err)
	}
	if err := ApplyOverrides(set, embeddedOverrides); err != nil {
		t.Fatalf("the shipped overrides do not re-apply cleanly: %v", err)
	}
}

func TestApplyOverridesMergesFieldByField(t *testing.T) {
	set := &Set{Profiles: []Profile{{
		ID:        "auto-test-site",
		Selectors: Selectors{ChapterList: "old", SearchPath: "search/"},
		Limits:    Limits{MaxImages: 300, TimeoutSeconds: 15},
	}}}
	data := []byte(`{"schema_version":1,"profiles":[{"profile_id":"auto-test-site","selectors":{"chapter_list":"new","page_image":"img"},"limits":{"max_chapters":42}}]}`)
	if err := ApplyOverrides(set, data); err != nil {
		t.Fatalf("ApplyOverrides(): %v", err)
	}
	if got := set.Profiles[0].Selectors.ChapterList; got != "new" {
		t.Fatalf("chapter_list = %q, want new", got)
	}
	if got := set.Profiles[0].Selectors.PageImage; got != "img" {
		t.Fatalf("page_image = %q, want img", got)
	}
	// Fields the override does not mention must survive: replacing the whole
	// struct would zero them, and a zero MaxImages makes the `profiles activate`
	// path reject every image URL (grabber/generic.go).
	if got := set.Profiles[0].Selectors.SearchPath; got != "search/" {
		t.Fatalf("search_path = %q, want the bundled value to survive", got)
	}
	if got := set.Profiles[0].Limits.MaxChapters; got != 42 {
		t.Fatalf("max_chapters = %d, want 42", got)
	}
	if got := set.Profiles[0].Limits.MaxImages; got != 300 {
		t.Fatalf("max_images = %d, want the bundled 300 to survive", got)
	}
	if got := set.Profiles[0].Limits.TimeoutSeconds; got != 15 {
		t.Fatalf("timeout_seconds = %d, want the bundled 15 to survive", got)
	}
}

// TestEmbeddedKomikuOverrideKeepsBundledLimits: the shipped komiku override
// sets max_chapters only; every other limit must keep the value the generator
// produced, because `profiles activate` does not normalize zero limits.
func TestEmbeddedKomikuOverrideKeepsBundledLimits(t *testing.T) {
	set, err := Embedded()
	if err != nil {
		t.Fatalf("Embedded(): %v", err)
	}
	for i := range set.Profiles {
		p := &set.Profiles[i]
		if p.ID != "auto-mangareader-komiku.org" {
			continue
		}
		if p.Limits.MaxChapters != 2000 {
			t.Fatalf("max_chapters = %d, want 2000", p.Limits.MaxChapters)
		}
		if p.Limits.MaxImages == 0 {
			t.Fatal("max_images is 0: `profiles activate` would reject every image URL")
		}
		if p.Limits.MaxPages == 0 || p.Limits.MaxBodyBytes == 0 || p.Limits.TimeoutSeconds == 0 {
			t.Fatalf("limits were zeroed: %+v", p.Limits)
		}
		return
	}
	t.Fatal("auto-mangareader-komiku.org is missing from the embedded bundle")
}

// TestApplyOverridesRejectsUnknownProfile: a stale override must fail loudly.
func TestApplyOverridesRejectsUnknownProfile(t *testing.T) {
	set := &Set{Profiles: []Profile{{ID: "auto-test-site"}}}
	data := []byte(`{"schema_version":1,"profiles":[{"profile_id":"auto-gone-site","selectors":{"chapter_list":"x"}}]}`)
	err := ApplyOverrides(set, data)
	if err == nil {
		t.Fatal("an override for an unknown profile was accepted")
	}
	if !strings.Contains(err.Error(), "auto-gone-site") {
		t.Fatalf("error = %v, want it to name the profile", err)
	}
}

func TestApplyOverridesIgnoresEmptyInput(t *testing.T) {
	set := &Set{Profiles: []Profile{{ID: "auto-test-site", Selectors: Selectors{ChapterList: "keep"}}}}
	for _, data := range [][]byte{nil, []byte(""), []byte("  \n")} {
		if err := ApplyOverrides(set, data); err != nil {
			t.Fatalf("ApplyOverrides(%q): %v", data, err)
		}
	}
	if got := set.Profiles[0].Selectors.ChapterList; got != "keep" {
		t.Fatalf("an empty override changed the selectors: %q", got)
	}
}

func TestApplyOverridesRejectsUnknownFields(t *testing.T) {
	set := &Set{Profiles: []Profile{{ID: "auto-test-site"}}}
	data := []byte(`{"schema_version":1,"profiles":[{"profile_id":"auto-test-site","selector":"typo"}]}`)
	if err := ApplyOverrides(set, data); err == nil {
		t.Fatal("an unknown field in an override was accepted")
	}
}
