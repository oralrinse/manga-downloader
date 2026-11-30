// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import "testing"

// TestMangittoTestHosts pins the two spellings the site is known under: the
// mangitto.com hostname always redirects to mangtto.com, so a URL of either
// shape must be identified by the adapter.
func TestMangittoTestHosts(t *testing.T) {
	cases := map[string]bool{
		"https://mangtto.com/":                      true,
		"https://www.mangtto.com/manga/some-series": true,
		"https://mangitto.com/":                     true,
		"https://mangitto.com/manga/some-series/":   true,
		"https://mangapark1.com/manga/blue-lock":    false,
		"https://mangtto.org/":                      false,
		"https://mangapark.to/":                     false,
	}
	for uri, want := range cases {
		m := NewMangitto(&Grabber{URL: uri})
		got, err := m.Test()
		if err != nil {
			t.Fatalf("Test(%q): %v", uri, err)
		}
		if got != want {
			t.Errorf("Test(%q) = %v, want %v", uri, got, want)
		}
	}
}
