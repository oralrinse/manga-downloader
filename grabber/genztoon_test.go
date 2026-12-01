// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import "testing"

// TestGenzToonRecognisesBothDomains pins the catalogue move: genzupdates.com
// still redirects old links, but the site now calls itself genztoons.org and
// serves the same markup there. Missing the .org name made the adapter skip
// its own parser and fall through to the generic HTML path.
func TestGenzToonRecognisesBothDomains(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://genzupdates.com/series/a-demons-life-starting-from-birth/", true},
		{"https://www.genzupdates.com/series/x/", true},
		{"https://genztoons.org/series/a-demons-life-starting-from-birth/", true},
		{"https://www.genztoons.org/series/x/", true},
		{"https://genztoons.org", true},
		// Lookalikes must not be claimed: the adapter reads the site's own
		// inline uid script, so a wrong host means wrong images.
		{"https://genztoons.org.evil.test/series/x/", false},
		{"https://notgenztoons.org/series/x/", false},
		{"https://genzupdates.com.evil.test/series/x/", false},
		{"https://example.com/series/x/", false},
	}
	for _, tc := range cases {
		g := &Grabber{URL: tc.url}
		got, err := NewGenzToon(g).Test()
		if err != nil {
			t.Fatalf("%s: Test returned error: %v", tc.url, err)
		}
		if got != tc.want {
			t.Errorf("%s: Test() = %v, want %v", tc.url, got, tc.want)
		}
	}
}

// TestGenzToonRegistryListsBothDomains keeps the registry in step with the
// regex: identification uses the registry's domain table for the fast path.
func TestGenzToonRegistryListsBothDomains(t *testing.T) {
	var found bool
	for _, a := range Adapters() {
		if a.ID != "genztoon" {
			continue
		}
		found = true
		want := map[string]bool{"genzupdates.com": false, "genztoons.org": false}
		for _, d := range a.Domains {
			if _, ok := want[d]; ok {
				want[d] = true
			}
		}
		for domain, seen := range want {
			if !seen {
				t.Errorf("registry entry for genztoon is missing domain %q (has %v)", domain, a.Domains)
			}
		}
	}
	if !found {
		t.Fatal("no genztoon adapter in the registry")
	}
}
