// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package profile

import (
	"encoding/json"
	"regexp"
	"testing"
)

// TestEmbeddedBundleInvariants pins the properties the P11 acceptance report
// relies on: the bundle is not silently truncated, nothing is enabled without a
// verification record, and no two profiles claim the same domain. These are data
// invariants, not parsing tests: a bundle that parses but violates them would
// make the published counts dishonest.
//
// Two payloads are pinned separately. The generated upstream bundle keeps the
// P11 numbers (682 profiles, none enabled). The curated file (data/sites-v1.json)
// holds sites this project verified itself; those may be enabled, but only with
// a verification status and inside the same unique-domain rule.
func TestEmbeddedBundleInvariants(t *testing.T) {
	generated, err := embeddedFS.ReadFile("data/profiles-v1.json.gz")
	if err != nil {
		t.Fatalf("read generated bundle: %v", err)
	}
	set, err := Parse(generated)
	if err != nil {
		t.Fatalf("embedded bundle: %v", err)
	}
	if set.Digest == "" {
		t.Error("embedded bundle has no digest")
	}
	if got := len(set.Profiles); got != 682 {
		t.Errorf("embedded profiles = %d, want 682 (update deliberately when the generator changes)", got)
	}

	hostRe := regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	owners := map[string]string{}
	families := map[string]int{}
	enabled := 0
	for _, p := range set.Profiles {
		if p.Enabled {
			enabled++
		}
		families[p.Family]++
		if p.License == "" {
			t.Errorf("profile %s has no license", p.ID)
		}
		if p.VerificationStatus == "" || p.AuthorizationStatus == "" {
			t.Errorf("profile %s has no authorization/verification status", p.ID)
		}
		if len(p.Domains) == 0 {
			t.Errorf("profile %s has no domains", p.ID)
		}
		for _, d := range p.Domains {
			if !hostRe.MatchString(d) {
				t.Errorf("profile %s has invalid domain %q", p.ID, d)
			}
			if prev, ok := owners[d]; ok {
				t.Errorf("domain %q claimed by %s and %s", d, prev, p.ID)
				continue
			}
			owners[d] = p.ID
		}
	}
	if enabled != 0 {
		t.Errorf("%d generated profiles are enabled; P11 did not enable any candidate without live content verification", enabled)
	}
	want := map[string]int{
		FamilyMadara:        431,
		FamilyMangaThemesia: 71,
		FamilyMangaReader:   170,
		FamilyFoolSlide:     10,
	}
	for fam, n := range want {
		if families[fam] != n {
			t.Errorf("family %s = %d, want %d", fam, families[fam], n)
		}
	}
}

// TestCuratedSitesMerge checks that the curated file is actually merged into the
// runtime set: a record replaces the same-id unverified candidate, an enabled
// curated site always carries a verification status, and replacing an already
// enabled profile is refused instead of silently changing operator behaviour.
func TestCuratedSitesMerge(t *testing.T) {
	generated, err := embeddedFS.ReadFile("data/profiles-v1.json.gz")
	if err != nil {
		t.Fatalf("read generated bundle: %v", err)
	}
	gen, err := Parse(generated)
	if err != nil {
		t.Fatalf("parse generated bundle: %v", err)
	}
	merged, err := Embedded()
	if err != nil {
		t.Fatalf("embedded: %v", err)
	}
	var cs CuratedSites
	if err := json.Unmarshal(embeddedSites, &cs); err != nil {
		t.Fatalf("parse curated sites: %v", err)
	}
	if len(cs.Profiles) == 0 {
		t.Fatal("curated sites file is empty; it must at least carry the verified sites")
	}
	expected := len(gen.Profiles)
	for _, rec := range cs.Profiles {
		if _, ok := gen.Find(rec.ID); !ok {
			expected++
		}
		got, ok := merged.Find(rec.ID)
		if !ok {
			t.Errorf("curated profile %q missing from merged set", rec.ID)
			continue
		}
		if got.VerificationStatus != rec.VerificationStatus || got.Enabled != rec.Enabled {
			t.Errorf("curated %q not applied: status=%q enabled=%v, want %q/%v", rec.ID, got.VerificationStatus, got.Enabled, rec.VerificationStatus, rec.Enabled)
		}
		if got.Enabled && got.VerificationStatus == VerifyUnverified {
			t.Errorf("curated profile %q is enabled without verification", got.ID)
		}
	}
	if got := len(merged.Profiles); got != expected {
		t.Errorf("merged profiles = %d, want %d", got, expected)
	}

	base := &Set{SchemaVersion: SchemaVersion, Profiles: []Profile{{SchemaVersion: SchemaVersion, ID: "taken.example", Family: FamilyMadara, Domains: []string{"taken.example"}, BaseURL: "https://taken.example", Metadata: Metadata{Name: "taken"}, License: "unknown", AuthorizationStatus: AuthUnknown, VerificationStatus: VerifyUnverified}}}
	repl := []byte(`{"schema_version":1,"profiles":[{"schema_version":1,"profile_id":"taken.example","family":"madara","domains":["taken.example"],"base_url":"https://taken.example","metadata":{"name":"taken"},"license":"unknown","authorization_status":"not-required","verification_status":"live-verified","enabled":true}]}`)
	if err := mergeCuratedSites(base, repl); err != nil {
		t.Fatalf("replacing a disabled candidate failed: %v", err)
	}
	if !base.Profiles[0].Enabled {
		t.Fatal("replacement record was not applied")
	}
	if err := mergeCuratedSites(base, repl); err == nil {
		t.Error("replacing an already enabled profile succeeded, want error")
	}
}
