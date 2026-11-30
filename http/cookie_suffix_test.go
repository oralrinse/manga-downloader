// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"net/http"
	"strings"
	"testing"
)

// TestPublicSuffixCookiesAreRejected is the P14 audit S-08 regression: without
// a public suffix list a site on evil.co.uk could set Domain=co.uk and receive
// the cookies of every other *.co.uk site.
func TestPublicSuffixCookiesAreRejected(t *testing.T) {
	tests := []struct {
		host, domain string
		want         bool
	}{
		{"evil.co.uk", "co.uk", false},
		{"shop.example.github.io", "github.io", false},
		{"a.example.com", "com", false},
		// a registrable domain below a private suffix is still fine
		{"shop.example.github.io", "example.github.io", true},
		{"www.example.com", "example.com", true},
		{"example.com", "example.com", true},
		// classic substring traps
		{"notexample.com", "example.com", false},
		{"example.com.evil.test", "example.com", false},
		// IP literals only match themselves
		{"127.0.0.1", "0.0.1", false},
		{"127.0.0.1", "127.0.0.1", true},
	}

	for _, tc := range tests {
		if got := validCookieDomain(tc.host, tc.domain); got != tc.want {
			t.Errorf("validCookieDomain(%q, %q) = %v, want %v", tc.host, tc.domain, got, tc.want)
		}
	}
}

// TestSetCookieIgnoresPublicSuffix covers the manual/browser-harvested path:
// it must not widen the send scope either.
func TestSetCookieIgnoresPublicSuffix(t *testing.T) {
	resetCookiesForTest()
	t.Cleanup(resetCookiesForTest)

	SetCookie("co.uk", "tracked", "1")
	SetCookie("github.io", "tracked", "1")
	SetCookie("example.com", "kept", "1")

	// The rejected domains must not receive the cookie...
	for _, host := range []string{"evil.co.uk", "shop.github.io"} {
		if got := sessionCookies(host); got != "" {
			t.Fatalf("sessionCookies(%q) = %q, want none", host, got)
		}
	}
	// ...while the legitimate one still works for its subdomains.
	if got := sessionCookies("www.example.com"); !strings.Contains(got, "kept=1") {
		t.Fatalf("sessionCookies(www.example.com) = %q, want the kept cookie", got)
	}
}

// TestResponseCookieWithPublicSuffixIsDropped exercises the Set-Cookie path,
// which is what a hostile site controls.
func TestResponseCookieWithPublicSuffixIsDropped(t *testing.T) {
	resetCookiesForTest()
	t.Cleanup(resetCookiesForTest)

	storeResponseCookies("evil.co.uk", []*http.Cookie{
		{Name: "a", Value: "1", Domain: "co.uk"},
		{Name: "b", Value: "1", Domain: "evil.co.uk"},
	})

	if got := sessionCookies("victim.co.uk"); got != "" {
		t.Fatalf("sessionCookies(victim.co.uk) = %q, want none: the public suffix cookie leaked", got)
	}
	if got := sessionCookies("evil.co.uk"); !strings.Contains(got, "b=1") {
		t.Fatalf("sessionCookies(evil.co.uk) = %q, want the host-scoped cookie", got)
	}
}
