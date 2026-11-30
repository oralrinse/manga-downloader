// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestCookieDomainSuffixPolicy is the D-10 regression table: a Set-Cookie
// Domain attribute is only stored when it domain-matches the request host, and
// the attach side never sends a cookie to a host that merely shares a string
// suffix or to a subdomain when the cookie was host-only.
func TestCookieDomainSuffixPolicy(t *testing.T) {
	cases := []struct {
		name        string
		host        string
		domain      string // "" means no Domain attribute
		wantHeaders map[string]string
	}{
		{
			name: "foreign domain rejected", host: "good.com", domain: "evil.com",
			wantHeaders: map[string]string{"good.com": "", "evil.com": ""},
		},
		{
			name: "leading dot suffix accepted", host: "sub.good.com", domain: ".good.com",
			wantHeaders: map[string]string{
				"sub.good.com":   "sid=1",
				"good.com":       "sid=1",
				"other.good.com": "sid=1",
				"notgood.com":    "",
			},
		},
		{
			name: "string suffix rejected", host: "notgood.com", domain: "good.com",
			wantHeaders: map[string]string{"notgood.com": "", "good.com": ""},
		},
		{
			name: "no domain is host only", host: "good.com", domain: "",
			wantHeaders: map[string]string{"good.com": "sid=1", "sub.good.com": "", "notgood.com": ""},
		},
		{
			name: "public suffix rejected", host: "good.com", domain: "com",
			wantHeaders: map[string]string{"good.com": "", "example.com": ""},
		},
		{
			name: "exact host accepted", host: "good.com", domain: "good.com",
			wantHeaders: map[string]string{"good.com": "sid=1", "sub.good.com": "sid=1"},
		},
		{
			name: "ip host only matches itself", host: "127.0.0.1", domain: "10.0.0.1",
			wantHeaders: map[string]string{"127.0.0.1": "", "10.0.0.1": ""},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetCookiesForTest()
			t.Cleanup(resetCookiesForTest)

			storeResponseCookies(tc.host, []*http.Cookie{{Name: "sid", Value: "1", Domain: tc.domain}})
			for probe, want := range tc.wantHeaders {
				if got := sessionCookies(probe); got != want {
					t.Errorf("sessionCookies(%q) = %q, want %q", probe, got, want)
				}
			}
		})
	}
}

// TestSessionSetCookieNoPublicSuffixLeak covers the jar/session side: a cookie
// set for "com" or for an empty domain must never be attached to a real site.
func TestSessionSetCookieNoPublicSuffixLeak(t *testing.T) {
	resetCookiesForTest()
	t.Cleanup(resetCookiesForTest)

	SetCookie("com", "leak", "1")
	SetCookie("good.com", "a", "1")
	SetCookie("", "empty", "1")

	if got := sessionCookies("good.com"); strings.Contains(got, "leak=") || strings.Contains(got, "empty=") {
		t.Fatalf("public-suffix/empty cookie leaked into good.com header: %q", got)
	}
	if got := sessionCookies("sub.good.com"); got != "a=1" {
		t.Fatalf("sessionCookies(sub.good.com) = %q, want a=1", got)
	}
	if got := sessionCookies("notgood.com"); got != "" {
		t.Fatalf("sessionCookies(notgood.com) = %q, want empty (string suffix must not match)", got)
	}
}

// TestCookieHarvestE2E exercises the real request path: the server tries to set
// a host-only cookie, a cookie for its own IP and two hostile Domain cookies.
func TestCookieHarvestE2E(t *testing.T) {
	resetCookiesForTest()
	t.Cleanup(resetCookiesForTest)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "hostonly", Value: "1"})
		http.SetCookie(w, &http.Cookie{Name: "pinned", Value: "2", Domain: "127.0.0.1"})
		http.SetCookie(w, &http.Cookie{Name: "bad", Value: "3", Domain: "com"})
		http.SetCookie(w, &http.Cookie{Name: "evil", Value: "4", Domain: "evil.com"})
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	body, err := Get(RequestParams{URL: srv.URL, AllowPrivateHosts: true, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, body)
	body.Close()

	host, _, err := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	got := sessionCookies(host)
	if !strings.Contains(got, "hostonly=1") {
		t.Errorf("host-only cookie not stored: %q", got)
	}
	if !strings.Contains(got, "pinned=2") {
		t.Errorf("cookie for the request host not stored: %q", got)
	}
	if strings.Contains(got, "bad=3") || strings.Contains(got, "evil=4") {
		t.Errorf("hostile Domain cookie was stored: %q", got)
	}
}
