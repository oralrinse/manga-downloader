// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

// hostnameRe is intentionally strict: a registry domain with a scheme, a path
// or an upper-case letter never matches a real request host, so it silently
// disables the adapter it belongs to.
var hostnameRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// TestAdapterDomainMatrix is the static half of the P11H regression matrix: it
// checks every declared adapter domain for shape and for shadowing. A domain
// claimed by two adapters means the later one can never be reached, which is a
// silent capability regression rather than a cosmetic issue.
func TestAdapterDomainMatrix(t *testing.T) {
	owners := map[string]string{}
	native := 0
	for _, a := range Adapters() {
		if a.Ecosystem != "native" {
			continue
		}
		native++
		if len(a.Domains) == 0 {
			// Domain-agnostic adapters (plain HTML, TCB) are allowed, but only
			// the known ones: a typo that drops Domains must not pass silently.
			switch a.ID {
			case "plain-html", "tcb":
			default:
				t.Errorf("adapter %s declares no domains but is not a documented domain-agnostic adapter", a.ID)
			}
			continue
		}
		for _, d := range a.Domains {
			if d != strings.ToLower(d) || !hostnameRe.MatchString(d) {
				t.Errorf("adapter %s has invalid domain %q", a.ID, d)
				continue
			}
			if prev, ok := owners[d]; ok {
				t.Errorf("domain %q is claimed by both %s and %s; the later adapter is unreachable", d, prev, a.ID)
				continue
			}
			owners[d] = a.ID
		}
	}
	if native != 58 {
		t.Errorf("native adapter count = %d, want 58 (update this test deliberately when adding one)", native)
	}
	// Most native adapters match their host with a regex in Test() instead of
	// declaring Domains; the declared set is what `sites --json` can advertise,
	// so it must not collapse.
	if len(owners) < 80 {
		t.Errorf("only %d unique declared native domains; the registry looks truncated", len(owners))
	}
}

// TestAdapterConstructors checks every registry entry can build a Site and that
// its reported metadata is usable by the CLI (sites --json and IdentifySite).
func TestAdapterConstructors(t *testing.T) {
	g := &Grabber{URL: "https://example.com/", Settings: &Settings{}}
	ids := map[string]bool{}
	for _, a := range Adapters() {
		if ids[a.ID] {
			t.Errorf("duplicate adapter id %q", a.ID)
		}
		ids[a.ID] = true
		if a.New == nil {
			t.Errorf("adapter %s has no constructor", a.ID)
			continue
		}
		s := a.New(g)
		if s == nil {
			t.Errorf("adapter %s returned a nil Site", a.ID)
			continue
		}
		if a.Name == "" || a.Mode == "" || a.Ecosystem == "" {
			t.Errorf("adapter %s has incomplete metadata: %+v", a.ID, a)
		}
		if _, err := s.Test(); err != nil {
			// Test() returning an error for an unrelated host is acceptable
			// (network-dependent adapters), but it must not panic.
			_ = err
		}
	}
}

// TestDomainOwnershipSorted gives a stable failure message listing (useful when
// a new adapter is added without checking the existing claims).
func TestDomainOwnershipSorted(t *testing.T) {
	var domains []string
	for _, a := range Adapters() {
		domains = append(domains, a.Domains...)
	}
	sorted := append([]string(nil), domains...)
	sort.Strings(sorted)
	for i := 1; i < len(sorted); i++ {
		if sorted[i] == sorted[i-1] {
			t.Errorf("duplicate domain in registry: %s", sorted[i])
		}
	}
}
