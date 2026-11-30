// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package profile

import (
	"regexp"
	"testing"
)

// TestEmbeddedBundleInvariants pins the properties the P11 acceptance report
// relies on: the bundle is not silently truncated, nothing is enabled without a
// verification record, and no two profiles claim the same domain. These are data
// invariants, not parsing tests: a bundle that parses but violates them would
// make the published counts dishonest.
func TestEmbeddedBundleInvariants(t *testing.T) {
	set, err := Embedded()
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
		t.Errorf("%d profiles are enabled; P11 did not enable any candidate without live content verification", enabled)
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
