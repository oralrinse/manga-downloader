// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fixtureRedirectValidator models a site whose own hosts are the loopback test
// fixture ("a public page on site A"): every other target goes through the
// production ValidatePublicRedirect. This is what lets a loopback httptest
// fixture exercise a multi-hop chain without weakening the real policy.
func fixtureRedirectValidator(fixtureHosts ...string) func(*url.URL) error {
	allowed := map[string]bool{}
	for _, h := range fixtureHosts {
		allowed[h] = true
	}
	return func(u *url.URL) error {
		if allowed[u.Hostname()] {
			return nil
		}
		return ValidatePublicRedirect("", u)
	}
}

// TestRedirectPolicyUnit pins the redirect-target policy itself: every target
// is checked, hostnames are resolved (not only literal IPs) and allowPrivate
// only relaxes the address rules, never the scheme or credentials rules.
func TestRedirectPolicyUnit(t *testing.T) {
	newStubResolver(t, map[string][]string{
		"cdn.test":      {"93.184.216.34"},
		"lan.test":      {"10.0.0.5"},
		"localhost":     {"127.0.0.1"},
		"printer.local": {"192.168.0.9"},
	})
	cases := []struct {
		name    string
		target  string
		wantErr string
	}{
		{"publichttps", "https://cdn.test/x.jpg", ""},
		{"publicliteral", "http://8.8.8.8/x.jpg", ""},
		{"loopback", "http://127.0.0.1/x", "blocked"},
		{"loopbackv6", "http://[::1]/x", "blocked"},
		{"privateliteral", "http://192.168.0.2/x", "blocked"},
		{"lanhostname", "http://lan.test/x", "blocked"},
		{"localhost", "http://localhost/x", "blocked"},
		{"localsuffix", "http://printer.local/x", "blocked"},
		{"filedcheme", "file:///etc/passwd", "scheme"},
		{"ftpscheme", "ftp://cdn.test/x", "scheme"},
		{"credentials", "https://user:pass@cdn.test/x", "credentials"},
		{"nil", "", "nil"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var u *url.URL
			if c.target != "" {
				parsed, err := url.Parse(c.target)
				if err != nil {
					t.Fatalf("bad test URL: %v", err)
				}
				u = parsed
			}
			err := ValidatePublicRedirect("", u)
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidatePublicRedirect(%q) = %v, want nil", c.target, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("ValidatePublicRedirect(%q) = %v, want error containing %q", c.target, err, c.wantErr)
			}
			if err := ValidateRedirectURL(u, true); err != nil {
				switch c.wantErr {
				case "scheme", "credentials", "nil":
					// still rejected even with the private-host override
				default:
					t.Fatalf("ValidateRedirectURL(%q, allowPrivate) = %v, want nil", c.target, err)
				}
			}
		})
	}
}

// TestRedirectToLoopbackBlocked: a fixture page that redirects to a loopback
// address must be refused before the hop is dialed (A5/D-01).
func TestRedirectToLoopbackBlocked(t *testing.T) {
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte("leaked"))
	}))
	defer target.Close()

	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/secret", http.StatusFound)
	}))
	defer front.Close()

	_, err := Get(RequestParams{
		URL:               front.URL,
		AllowPrivateHosts: true, // the fixture origin itself is loopback
		ValidateRedirect:  fixtureRedirectValidator(),
		Timeout:           2 * time.Second,
	})
	if err == nil {
		t.Fatal("a redirect to a loopback address must be rejected")
	}
	if !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("want a blocked-redirect error, got %v", err)
	}
	if got := hits.Load(); got != 0 {
		t.Fatalf("the blocked redirect target was requested %d time(s)", got)
	}
}

// TestRedirectChainToPrivateBlocked follows two fixture "public" hops and stops
// at the third one, a hostname that resolves into the LAN: the chain is
// validated hop by hop, not only at its first target.
func TestRedirectChainToPrivateBlocked(t *testing.T) {
	var fixturePort, fixtureHost string
	var served atomic.Int32

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/start":
			http.Redirect(w, r, "http://hop-b.test:"+fixturePort+"/mid", http.StatusFound)
		case "/mid":
			http.Redirect(w, r, "http://lan-host.test:"+fixturePort+"/private", http.StatusFound)
		default:
			served.Add(1)
			_, _ = w.Write([]byte("leaked"))
		}
	}))
	defer srv.Close()

	var err error
	fixtureHost, fixturePort, err = net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}

	newStubResolver(t, map[string][]string{
		"hop-a.test":    {fixtureHost},
		"hop-b.test":    {fixtureHost},
		"lan-host.test": {"10.0.0.5"},
	})

	_, err = Get(RequestParams{
		URL:               "http://hop-a.test:" + fixturePort + "/start",
		AllowPrivateHosts: true, // the two fixture hops
		ValidateRedirect:  fixtureRedirectValidator("hop-a.test", "hop-b.test"),
		Timeout:           3 * time.Second,
	})
	if err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("want the third hop blocked, got %v", err)
	}
	if !strings.Contains(err.Error(), "10.0.0.5") {
		t.Fatalf("the error should name the LAN address, got %v", err)
	}
	if got := served.Load(); got != 0 {
		t.Fatalf("the private target was requested %d time(s)", got)
	}
}

// TestRedirectHostnameResolvingPrivateBlocked: the redirect host is a name, not
// a literal IP, and it resolves into the LAN. The redirect check itself must
// resolve it - a literal-IP-only check would let this through until dial time.
func TestRedirectHostnameResolvingPrivateBlocked(t *testing.T) {
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://lan-host.test:8080/img.jpg", http.StatusFound)
	}))
	defer front.Close()

	newStubResolver(t, map[string][]string{"lan-host.test": {"10.1.2.3"}})

	_, err := Get(RequestParams{
		URL:               front.URL,
		AllowPrivateHosts: true,
		ValidateRedirect:  fixtureRedirectValidator(),
		Timeout:           2 * time.Second,
	})
	if err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("want the private-resolving hostname blocked, got %v", err)
	}
	if !strings.Contains(err.Error(), "10.1.2.3") {
		t.Fatalf("the error should name the LAN address, got %v", err)
	}
}

// TestRedirectPerRequestOptInFollowed proves the per-request
// RequestParams.AllowPrivateHosts decision reaches the redirect hop check: the
// process-wide switch stays off, the request opts in, and a redirect to another
// loopback URL is followed. This is the shape httptest fixtures rely on, and it
// also pins that no ValidateRedirect callback is needed for the built-in policy
// (a callback reading ValidatePublicRedirect would re-block the hop).
func TestRedirectPerRequestOptInFollowed(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/final.jpg" {
			t.Errorf("unexpected backend path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte("after-redirect"))
	}))
	defer backend.Close()

	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, backend.URL+"/final.jpg", http.StatusFound)
	}))
	defer front.Close()

	// Only the request opts in; the process-wide switch must stay off so a
	// regression that reads it instead of the request flag fails here.
	SetAllowPrivateHosts(false)
	t.Cleanup(func() { SetAllowPrivateHosts(false) })

	body, err := Get(RequestParams{
		URL:               front.URL + "/img.jpg",
		AllowPrivateHosts: true,
		Timeout:           2 * time.Second,
	})
	if err != nil {
		t.Fatalf("a per-request private opt-in must be allowed to follow the redirect, got %v", err)
	}
	defer body.Close()

	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "after-redirect" {
		t.Fatalf("want the redirect target body, got %q", got)
	}
	if final := body.(*ResponseBody).FinalURL(); !strings.HasPrefix(final, backend.URL) {
		t.Fatalf("final URL should be the redirect target, got %q", final)
	}
}

// TestRedirectNonHTTPSchemeRejected: a redirect to file:// (or any non-http(s)
// scheme) must be rejected, not fetched.
func TestRedirectNonHTTPSchemeRejected(t *testing.T) {
	for _, loc := range []string{"file:///etc/passwd", "ftp://cdn.test/x.jpg"} {
		t.Run(loc, func(t *testing.T) {
			front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, loc, http.StatusFound)
			}))
			defer front.Close()

			_, err := Get(RequestParams{
				URL:               front.URL,
				AllowPrivateHosts: true,
				Timeout:           2 * time.Second,
			})
			if err == nil {
				t.Fatalf("a redirect to %q must be rejected", loc)
			}
			if !strings.Contains(err.Error(), "scheme") && !strings.Contains(err.Error(), "blocked") {
				t.Fatalf("want a scheme rejection, got %v", err)
			}
		})
	}
}
