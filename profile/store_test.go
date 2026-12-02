// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testSet(t *testing.T) *Set {
	t.Helper()
	b := Bundle{SchemaVersion: SchemaVersion, GeneratedAt: "2026-01-01T00:00:00Z", Profiles: []Profile{
		{
			SchemaVersion: SchemaVersion, ID: "auto-madara-example.com", Family: FamilyMadara,
			Domains: []string{"example.com"}, BaseURL: "https://example.com", License: "GPL-3.0",
			Metadata:            Metadata{Name: "Example", Language: "en"},
			AuthorizationStatus: AuthUnknown, VerificationStatus: VerifyUnverified,
		},
		{
			SchemaVersion: SchemaVersion, ID: "auto-mangareader-other.net", Family: FamilyMangaReader,
			Domains: []string{"other.net"}, BaseURL: "https://other.net", License: "GPL-3.0",
			Metadata:            Metadata{Name: "Other", Language: "es"},
			AuthorizationStatus: AuthUnknown, VerificationStatus: VerifyUnverified,
		},
	}}
	if err := ValidateBundle(&b); err != nil {
		t.Fatal(err)
	}
	return &Set{SchemaVersion: b.SchemaVersion, GeneratedAt: b.GeneratedAt, Profiles: b.Profiles, Digest: "base"}
}

func boolPtr(v bool) *bool { return &v }

func TestOverlayApplyEnablesVerifiedProfile(t *testing.T) {
	base := testSet(t)
	ov := EmptyOverlay()
	if err := ov.Set("auto-madara-example.com", Decision{
		Authorization: AuthDocumented, Verification: VerifyFixture, Enabled: boolPtr(true),
		Evidence: "doc.md", VerificationEvidence: "evidence.json", Note: "test",
	}); err != nil {
		t.Fatal(err)
	}
	set, err := ov.Apply(base, "/tmp/store.json")
	if err != nil {
		t.Fatal(err)
	}
	p, ok := set.Find("auto-madara-example.com")
	if !ok || !p.Enabled || p.VerificationStatus != VerifyFixture {
		t.Fatalf("decision not applied: %+v", p)
	}
	if len(set.Enabled()) != 1 || set.OverlayProfiles != 1 || set.OverlayDigest == "" {
		t.Fatalf("enabled = %d, overlay = %d/%q", len(set.Enabled()), set.OverlayProfiles, set.OverlayDigest)
	}
	// The embedded baseline must stay untouched.
	if base.Profiles[0].Enabled {
		t.Fatal("Apply mutated the base set")
	}
}

func TestOverlayRejectsUnknownProfile(t *testing.T) {
	ov := EmptyOverlay()
	if err := ov.Set("auto-madara-missing.com", Decision{Enabled: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	if _, err := ov.Apply(testSet(t), "/tmp/store.json"); err == nil || !strings.Contains(err.Error(), "unknown profile") {
		t.Fatalf("err = %v, want unknown profile", err)
	}
}

func TestOverlayRejectsEnableWithoutAuthorization(t *testing.T) {
	ov := EmptyOverlay()
	if err := ov.Set("auto-madara-example.com", Decision{Verification: VerifyFixture, Enabled: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	if _, err := ov.Apply(testSet(t), "/tmp/store.json"); err == nil || !strings.Contains(err.Error(), "cannot be enabled") {
		t.Fatalf("err = %v, want cannot be enabled", err)
	}
}

func TestOverlayRejectsDomainCollision(t *testing.T) {
	ov := EmptyOverlay()
	if err := ov.Set("auto-madara-example.com", Decision{Domains: []string{"other.net"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := ov.Apply(testSet(t), "/tmp/store.json"); err == nil || !strings.Contains(err.Error(), "claimed by both") {
		t.Fatalf("err = %v, want domain collision", err)
	}
}

func TestOverlayAppliesSelectorsAndLimits(t *testing.T) {
	ov := EmptyOverlay()
	limits := Limits{MaxImages: 12, MaxPages: 4}
	if err := ov.Set("auto-madara-example.com", Decision{
		Selectors: &Selectors{PageImage: "img.page"}, Limits: &limits,
	}); err != nil {
		t.Fatal(err)
	}
	set, err := ov.Apply(testSet(t), "")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := set.Find("auto-madara-example.com")
	if p.Selectors.PageImage != "img.page" || p.Limits.MaxImages != 12 || p.Limits.MaxPages != 4 {
		t.Fatalf("overrides not applied: %+v", p)
	}
}

func TestOverlaySurvivesBaseUpdate(t *testing.T) {
	ov := EmptyOverlay()
	if err := ov.Set("auto-madara-example.com", Decision{Authorization: AuthNotRequired, Verification: VerifyLive, Enabled: boolPtr(true), Evidence: "note.txt", VerificationEvidence: "live.json"}); err != nil {
		t.Fatal(err)
	}
	// Simulate a catalog update: the base bundle is regenerated and gains a new
	// profile, while the user's decision must survive.
	updated := testSet(t)
	updated.Profiles = append(updated.Profiles, Profile{
		SchemaVersion: SchemaVersion, ID: "auto-mangathemesia-new.org", Family: FamilyMangaThemesia,
		Domains: []string{"new.org"}, BaseURL: "https://new.org", License: "GPL-3.0",
		Metadata:            Metadata{Name: "New", Language: "zh"},
		AuthorizationStatus: AuthUnknown, VerificationStatus: VerifyUnverified,
	})
	b := Bundle{SchemaVersion: SchemaVersion, Profiles: updated.Profiles}
	if err := ValidateBundle(&b); err != nil {
		t.Fatal(err)
	}
	updated.Profiles = b.Profiles
	set, err := ov.Apply(updated, "")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := set.Find("auto-madara-example.com")
	if !p.Enabled || p.VerificationStatus != VerifyLive {
		t.Fatalf("decision lost after base update: %+v", p)
	}
}

func TestSaveLoadRoundTripAndBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.json")
	ov := EmptyOverlay()
	if err := ov.Save(path); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0600 {
		t.Fatalf("store mode = %v, want 0600", st.Mode().Perm())
	}
	if err := ov.Set("auto-madara-example.com", Decision{Note: "keep me"}); err != nil {
		t.Fatal(err)
	}
	if err := ov.Save(path); err != nil {
		t.Fatal(err)
	}
	// Second save must preserve the previous revision for rollback.
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	loaded, err := LoadOverlay(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Profiles["auto-madara-example.com"].Note != "keep me" {
		t.Fatalf("round trip lost decision: %+v", loaded.Profiles)
	}
	// Rolling back to the backup yields the empty store.
	if err := os.Rename(path+".bak", path); err != nil {
		t.Fatal(err)
	}
	rolled, err := LoadOverlay(path)
	if err != nil || len(rolled.Profiles) != 0 {
		t.Fatalf("rollback = %+v, err = %v", rolled, err)
	}
}

func TestLoadOverlayRejectsCorruptStores(t *testing.T) {
	cases := map[string]string{
		"unknown field": `{"schema_version":1,"profiles":{},"extra":1}`,
		"bad version":   `{"schema_version":2,"profiles":{}}`,
		"null decision": `{"schema_version":1,"profiles":{"auto-madara-example.com":null}}`,
		"bad id":        `{"schema_version":1,"profiles":{"BAD ID":{}}}`,
		"trailing":      `{"schema_version":1,"profiles":{}} {}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "profiles.json")
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadOverlay(path); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestSaveOverlayRespectsLock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.json")
	if err := os.WriteFile(path+".lock", []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := EmptyOverlay().Save(path); err == nil || !strings.Contains(err.Error(), "locked") {
		t.Fatalf("err = %v, want locked", err)
	}
	// A stale lock is taken over.
	old := time.Now().Add(-3 * time.Minute)
	if err := os.Chtimes(path+".lock", old, old); err != nil {
		t.Fatal(err)
	}
	if err := EmptyOverlay().Save(path); err != nil {
		t.Fatalf("stale lock was not taken over: %v", err)
	}
}

func TestActiveUsesStoreOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profiles.json")
	ov := EmptyOverlay()
	if err := ov.Set("auto-madara-1manhwa.com", Decision{Authorization: AuthDocumented, Verification: VerifyFixture, Enabled: boolPtr(true), Evidence: "doc.md", VerificationEvidence: "fixture.json"}); err != nil {
		t.Fatal(err)
	}
	if err := ov.Save(path); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", path)
	set, err := Active()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Find("auto-madara-1manhwa.com"); !ok {
		t.Fatal("embedded profile missing from active set")
	}
	base, err := Embedded()
	if err != nil {
		t.Fatalf("embedded: %v", err)
	}
	if got, want := len(set.Enabled()), len(base.Enabled())+1; got != want {
		t.Fatalf("enabled = %d, want %d (embedded defaults plus the store decision)", got, want)
	}
	// A store pointing at an unknown profile fails closed.
	if err := ov.Set("auto-madara-unknown.example", Decision{Note: "x"}); err != nil {
		t.Fatal(err)
	}
	if err := ov.Save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Active(); err == nil || !strings.Contains(err.Error(), "unknown profile") {
		t.Fatalf("err = %v, want unknown profile", err)
	}
}

func TestParseEvidence(t *testing.T) {
	good := Evidence{ProfileID: "auto-madara-example.com", Kind: "fixture", Result: "pass", Pages: 3, ImagesOK: 3, CheckedAt: time.Now().UTC().Format(time.RFC3339)}
	data, _ := json.Marshal(good)
	if _, err := ParseEvidence(data); err != nil {
		t.Fatalf("good evidence rejected: %v", err)
	}
	for name, mutate := range map[string]func(*Evidence){
		"no profile":    func(e *Evidence) { e.ProfileID = "" },
		"not pass":      func(e *Evidence) { e.Result = "fail" },
		"bad kind":      func(e *Evidence) { e.Kind = "guess" },
		"no pages":      func(e *Evidence) { e.Pages = 0 },
		"no images":     func(e *Evidence) { e.ImagesOK = 0 },
		"bad timestamp": func(e *Evidence) { e.CheckedAt = "yesterday" },
	} {
		t.Run(name, func(t *testing.T) {
			bad := good
			mutate(&bad)
			data, _ := json.Marshal(bad)
			if _, err := ParseEvidence(data); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestLimitsMaxImagesDefaultAndRange(t *testing.T) {
	p, _ := testSet(t).Find("auto-madara-example.com")
	n := p.Normalized()
	if n.Limits.MaxImages != 300 {
		t.Fatalf("max_images = %d, want 300", n.Limits.MaxImages)
	}
	bad := p
	bad.Limits.MaxImages = 2001
	if err := bad.Validate(); err == nil {
		t.Fatal("max_images out of range accepted")
	}
}

// TestOverlayAcceptsBundleEnabledProfileWithoutStoreEvidence pins the fix for a
// real regression: once a curated record is enabled by the shipped bundle, a
// local store that does not mention it must still load. Store evidence is
// required for the decisions the store itself makes, not for the bundle.
func TestOverlayAcceptsBundleEnabledProfileWithoutStoreEvidence(t *testing.T) {
	b := Bundle{SchemaVersion: SchemaVersion, GeneratedAt: "2026-01-01T00:00:00Z", Profiles: []Profile{
		{
			SchemaVersion: SchemaVersion, ID: "auto-madara-curated.com", Family: FamilyMadara,
			Domains: []string{"curated.com"}, BaseURL: "https://curated.com", License: "GPL-3.0",
			Metadata:            Metadata{Name: "Curated", Language: "en"},
			AuthorizationStatus: AuthDocumented, VerificationStatus: VerifyLive, Enabled: true,
			Provenance: Provenance{Repos: []string{"p22"}, Files: []string{"docs/p22/site-reports/curated.md"}},
		},
		{
			SchemaVersion: SchemaVersion, ID: "auto-mangareader-other.net", Family: FamilyMangaReader,
			Domains: []string{"other.net"}, BaseURL: "https://other.net", License: "GPL-3.0",
			Metadata:            Metadata{Name: "Other", Language: "es"},
			AuthorizationStatus: AuthUnknown, VerificationStatus: VerifyUnverified,
		},
	}}
	if err := ValidateBundle(&b); err != nil {
		t.Fatal(err)
	}
	base := &Set{SchemaVersion: b.SchemaVersion, GeneratedAt: b.GeneratedAt, Profiles: b.Profiles, Digest: "base"}

	ov := EmptyOverlay()
	if err := ov.Set("auto-mangareader-other.net", Decision{
		Authorization: AuthDocumented, Verification: VerifyFixture, Enabled: boolPtr(true),
		Evidence: "doc.md", VerificationEvidence: "evidence.json",
	}); err != nil {
		t.Fatal(err)
	}
	set, err := ov.Apply(base, "/tmp/store.json")
	if err != nil {
		t.Fatalf("store rejected because of a bundle-enabled record: %v", err)
	}
	if len(set.Enabled()) != 2 {
		t.Fatalf("enabled = %d, want 2", len(set.Enabled()))
	}
	if p, ok := set.Find("auto-madara-curated.com"); !ok || !p.Enabled {
		t.Fatal("curated profile lost")
	}
}

// TestOverlayStillRequiresEvidenceForStoreEnabled is the other half: turning a
// profile on through the store without an evidence trail must keep failing.
func TestOverlayStillRequiresEvidenceForStoreEnabled(t *testing.T) {
	ov := EmptyOverlay()
	if err := ov.Set("auto-madara-example.com", Decision{
		Authorization: AuthDocumented, Verification: VerifyFixture, Enabled: boolPtr(true),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ov.Apply(testSet(t), "/tmp/store.json"); err == nil || !strings.Contains(err.Error(), "no evidence trail") {
		t.Fatalf("err = %v, want no evidence trail", err)
	}
}
