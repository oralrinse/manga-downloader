// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package profile

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"strings"
	"testing"
)

func sample() Profile {
	return Profile{
		SchemaVersion:       1,
		ID:                  "example-madara",
		Family:              FamilyMadara,
		Domains:             []string{"Example.COM"},
		BaseURL:             "https://example.com",
		Metadata:            Metadata{Name: "Example", Language: "en"},
		License:             "Apache-2.0",
		AuthorizationStatus: AuthTestFixture,
		VerificationStatus:  VerifyFixture,
	}
}

func bundleJSON(t *testing.T, p Profile) []byte {
	t.Helper()
	b, err := json.Marshal(Bundle{SchemaVersion: 1, Profiles: []Profile{p}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseValid(t *testing.T) {
	raw := bundleJSON(t, sample())
	s, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Profiles) != 1 || s.Profiles[0].Domains[0] != "example.com" {
		t.Fatalf("unexpected set: %+v", s.Profiles)
	}
	if s.Profiles[0].Limits.MaxChapters != 1000 || s.Profiles[0].Limits.MaxRedirects != 3 {
		t.Fatalf("defaults not applied: %+v", s.Profiles[0].Limits)
	}
	if s.Digest == "" {
		t.Fatal("missing digest")
	}

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write(raw)
	_ = zw.Close()
	if _, err := Parse(buf.Bytes()); err != nil {
		t.Fatalf("gzip parse failed: %v", err)
	}
}

func TestParseRejectsUnknownField(t *testing.T) {
	raw := strings.Replace(string(bundleJSON(t, sample())), `"profiles"`, `"script":"rm -rf /","profiles"`, 1)
	if _, err := Parse([]byte(raw)); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestParseRejectsTrailingData(t *testing.T) {
	raw := append(bundleJSON(t, sample()), []byte(`{"schema_version":1}`)...)
	if _, err := Parse(raw); err == nil {
		t.Fatal("trailing data accepted")
	}
}

func TestEnabledNeedsAuthorizationAndVerification(t *testing.T) {
	p := sample()
	p.Enabled = true
	p.AuthorizationStatus = AuthUnknown
	if err := p.Validate(); err == nil {
		t.Fatal("enabled profile with unknown authorization accepted")
	}
	p = sample()
	p.Enabled = true
	p.VerificationStatus = VerifyUnverified
	if err := p.Validate(); err == nil {
		t.Fatal("enabled unverified profile accepted")
	}
	p = sample()
	p.Enabled = true
	if err := p.Validate(); err != nil {
		t.Fatalf("valid enabled profile rejected: %v", err)
	}
}

func TestRejectsUnsafeFields(t *testing.T) {
	p := sample()
	p.BaseURL = "https://user:pass@example.com"
	if err := p.Validate(); err == nil {
		t.Fatal("userinfo URL accepted")
	}
	p = sample()
	p.Selectors.Title = "h1\n<script>"
	if err := p.Validate(); err == nil {
		t.Fatal("control characters in selector accepted")
	}
	p = sample()
	p.Limits.MaxBodyBytes = 1 << 30
	if err := p.Validate(); err == nil {
		t.Fatal("oversized body limit accepted")
	}
	p = sample()
	p.Family = "generic-script"
	if err := p.Validate(); err == nil {
		t.Fatal("unknown family accepted")
	}
}

func TestMatchesHostBoundary(t *testing.T) {
	p := sample()
	p.Domains = []string{"example.com"}
	cases := map[string]bool{
		"example.com":      true,
		"m.example.com":    true,
		"notexample.com":   false,
		"example.com.evil": false,
		"evil-example.com": false,
	}
	for host, want := range cases {
		if got := p.MatchesHost(host); got != want {
			t.Errorf("MatchesHost(%q)=%v want %v", host, got, want)
		}
	}
}

func TestBundleRejectsDuplicateDomains(t *testing.T) {
	a := sample()
	b := sample()
	b.ID = "other-madara"
	err := ValidateBundle(&Bundle{SchemaVersion: 1, Profiles: []Profile{a, b}})
	if err == nil || !strings.Contains(err.Error(), "claimed") {
		t.Fatalf("want domain conflict, got %v", err)
	}
}

func TestEmbeddedLoads(t *testing.T) {
	s, err := Embedded()
	if err != nil {
		t.Fatalf("embedded profiles unreadable: %v", err)
	}
	if s.SchemaVersion != 1 {
		t.Fatalf("unexpected schema %d", s.SchemaVersion)
	}
}
