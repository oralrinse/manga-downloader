// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package browser

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestGuardNavigationRefusesPrivateTargets is the S-05 wiring test: every
// navigation entry point funnels through guardNavigation, which uses the same
// egress policy as the plain HTTP path. It is exercised without launching
// Chrome, because the guard must reject the URL before any navigation happens.
func TestGuardNavigationRefusesPrivateTargets(t *testing.T) {
	prev := urlGuard
	t.Cleanup(func() { urlGuard = prev })

	cases := []string{
		"http://127.0.0.1:8080/admin",
		"http://localhost/challenge",
		"http://10.0.0.5/",
		"http://192.168.1.1/",
		"http://169.254.169.254/latest/meta-data/",
		"http://172.20.0.1/",
	}
	for _, target := range cases {
		if err := guardNavigation(target); err == nil {
			t.Errorf("%s: navigation was allowed", target)
		} else if !strings.Contains(err.Error(), "refusing to open") {
			t.Errorf("%s: error = %v, want the refusal wording", target, err)
		}
	}

	// A disabled guard must not block a fixture, and a guard error must not be
	// swallowed: both directions matter for the fallback to stay usable.
	urlGuard = nil
	if err := guardNavigation("http://127.0.0.1:8080/"); err != nil {
		t.Errorf("nil guard refused a URL: %v", err)
	}
	urlGuard = func(string) error { return errors.New("blocked by test guard") }
	if err := guardNavigation("https://example.com/"); err == nil {
		t.Error("guard error was swallowed")
	}
}

// TestPrivateURLPatternsAreValid guards the CDP constraint discovered while
// probing Chrome: a bracketed IPv6 literal is not a valid URLPattern and one
// rejected pattern fails the whole setBlockedURLs call, which would break every
// browser render.
func TestPrivateURLPatternsAreValid(t *testing.T) {
	patterns := privateURLPatterns()
	if len(patterns) == 0 {
		t.Fatal("no private-address patterns generated")
	}
	for _, p := range patterns {
		if strings.Contains(p, "[") || strings.Contains(p, "]") {
			t.Errorf("pattern %q contains a bracketed IPv6 literal, which CDP rejects", p)
		}
		if !strings.Contains(p, "://") {
			t.Errorf("pattern %q is not absolute", p)
		}
	}
	// file:// must stay covered: a rendered page has no business reading disk.
	found := false
	for _, p := range patterns {
		if p == "file://*" {
			found = true
		}
	}
	if !found {
		t.Error("file://* is no longer blocked")
	}
	if got := len(privateURLBlockPatterns()); got != len(patterns) {
		t.Errorf("BlockPattern wrapper dropped entries: %d != %d", got, len(patterns))
	}
}

// TestPrivateHostAuthorizationIsScopedToOneHost covers the concurrency defect an
// independent audit found in the first version of this guard: a package-wide
// "private allowed" flag let one authorized render switch the guard off for any
// other render running at the same time. The grant is now per host, so an
// authorized fixture can be reached while a redirect to a different private
// address stays refused.
func TestPrivateHostAuthorizationIsScopedToOneHost(t *testing.T) {
	const fixture = "http://127.0.0.1:8080/series"
	release, err := AuthorizePrivateHost(fixture)
	if err != nil {
		t.Fatalf("AuthorizePrivateHost: %v", err)
	}

	if err := guardNavigation("http://127.0.0.1:8080/chapter/1"); err != nil {
		t.Errorf("authorized host was refused: %v", err)
	}
	if err := guardNavigation("http://169.254.169.254/latest/meta-data/"); err == nil {
		t.Error("a different private host was allowed while another host was authorized")
	}
	if err := guardNavigation("http://10.1.2.3/"); err == nil {
		t.Error("RFC1918 host was allowed while another host was authorized")
	}
	// The port is part of the authority: a grant for :8080 must not open :22.
	if err := guardNavigation("http://127.0.0.1:9090/series"); err == nil {
		t.Error("a different port on the authorized host was allowed")
	}
	if err := guardNavigation("http://127.0.0.1/series"); err == nil {
		t.Error("an implicit-port URL was allowed by a port-specific grant")
	}
	if !privateHostAuthorized("http://127.0.0.1:8080/chapter/1") {
		t.Error("authorized authority was not reported as authorized")
	}
	if privateHostAuthorized("http://127.0.0.1:9090/chapter/1") {
		t.Error("a different authority was reported as authorized")
	}

	release()
	release() // idempotent: callers may defer it twice by accident

	if err := guardNavigation("http://127.0.0.1:8080/chapter/1"); err == nil {
		t.Error("grant survived its release")
	}
	if _, err := AuthorizePrivateHost("not-a-url"); err == nil {
		t.Error("AuthorizePrivateHost accepted a URL without a host")
	}
}

// TestVisibleEscalationPolicy pins the unattended-run behaviour: with the
// budget set to zero a challenge must fail immediately (and say why) instead of
// opening a window and blocking for minutes.
func TestVisibleEscalationPolicy(t *testing.T) {
	challenge := &challengeError{url: "https://example.com/series", selector: "#chapters"}
	wrapped := fmt.Errorf("opening chapter list: %w", challenge)

	mu.Lock()
	previous := visibleTimeout
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		visibleTimeout = previous
		mu.Unlock()
	})

	SetVisibleTimeout(5 * time.Minute)
	mu.Lock()
	escalates := shouldEscalate(wrapped)
	mu.Unlock()
	if !escalates {
		t.Fatal("a challenge with a positive budget should escalate to a visible window")
	}
	if err := challengeFailure(wrapped); !strings.Contains(err.Error(), "may not have been solved in time") {
		t.Fatalf("unexpected failure text with escalation available: %v", err)
	}

	SetVisibleTimeout(0)
	mu.Lock()
	escalates = shouldEscalate(wrapped)
	mu.Unlock()
	if escalates {
		t.Fatal("a zero budget must not escalate to a visible window")
	}
	err := challengeFailure(wrapped)
	if !strings.Contains(err.Error(), "--browser-visible-timeout 0") {
		t.Fatalf("headless-only failure should name the flag: %v", err)
	}
	if !errors.Is(err, error(challenge)) {
		t.Fatalf("the challenge error must stay wrapped for errors.As: %v", err)
	}

	// a plain (non-challenge) error is never annotated or escalated
	plain := errors.New("connection refused")
	mu.Lock()
	escalates = shouldEscalate(plain)
	mu.Unlock()
	if escalates {
		t.Fatal("a non-challenge error must not open a browser window")
	}
	if got := challengeFailure(plain); got != plain {
		t.Fatalf("challengeFailure wrapped a plain error: %v", got)
	}

	// negative budgets clamp to zero rather than meaning "unlimited"
	SetVisibleTimeout(-time.Minute)
	mu.Lock()
	got := visibleTimeout
	mu.Unlock()
	if got != 0 {
		t.Fatalf("negative budget = %v, want 0", got)
	}
}
