// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import "testing"

func TestVortexscansTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://vortexscans.org/series/archmage-curriculum", true},
		{"https://example.com/series/archmage-curriculum", false},
	}

	for _, c := range cases {
		v := NewVortexscans(&Grabber{URL: c.url})
		got, err := v.Test()
		if err != nil {
			t.Errorf("Test(%q) error = %v", c.url, err)
			continue
		}
		if got != c.want {
			t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
		}
	}
}
