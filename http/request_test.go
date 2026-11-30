// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"errors"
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

// TestFirstHopDialPolicy is the D-01 regression: the very first request URL is
// untrusted (it comes from a public page's HTML/JSON), so it must go through
// the same policy as a redirect. Before the fix the loopback exemption let a
// page fetch http://127.0.0.1/... and write the bytes into the CBZ.
func TestFirstHopDialPolicy(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte("payload"))
	}))
	defer srv.Close()

	_, err := Get(RequestParams{URL: srv.URL + "/page", Timeout: 2 * time.Second})
	if err == nil {
		t.Fatal("the default policy must reject a loopback first hop")
	}
	if !strings.Contains(err.Error(), "blocked") || !strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("error must mention the blocked loopback target, got %v", err)
	}
	if got := hits.Load(); got != 0 {
		t.Fatalf("a blocked first hop still reached the server %d time(s)", got)
	}

	body, err := Get(RequestParams{URL: srv.URL + "/page", AllowPrivateHosts: true, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("AllowPrivateHosts must permit the fixture first hop, got %v", err)
	}
	defer body.Close()
	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "payload" {
		t.Fatalf("body = %q, want payload", got)
	}
	if hits.Load() != 1 {
		t.Fatalf("allowed first hop reached the server %d times, want 1", hits.Load())
	}
}

// TestRebindDialRevalidatesEveryLookup is the DNS-rebinding regression. The
// injected resolver answers a public IP on the first lookup (so the URL policy
// accepts the name) and 127.0.0.1 on every later lookup. The dialer resolves
// again, so the second answer is validated too and the connection is refused.
// Removing the dial-layer check makes this test hang up the fixture instead and
// fail, which is the point.
func TestRebindDialRevalidatesEveryLookup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("rebind ok"))
	}))
	defer srv.Close()

	host, port, err := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}

	var calls atomic.Int32
	restore := setLookupIPForTest(func(_ context.Context, name string) ([]net.IPAddr, error) {
		n := calls.Add(1)
		ip := "93.184.216.34" // first answer: a public IP
		if n > 1 {
			ip = host // later answers: the loopback fixture
		}
		return []net.IPAddr{{IP: net.ParseIP(ip)}}, nil
	})
	defer restore()

	target := "http://rebind.test:" + port + "/x"

	_, err = Get(RequestParams{URL: target, Timeout: 2 * time.Second})
	if err == nil {
		t.Fatal("the second (loopback) answer must be blocked at dial time")
	}
	if !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("want a blocked-address error, got %v", err)
	}
	if got := calls.Load(); got < 2 {
		t.Fatalf("expected one policy lookup and one dial lookup, got %d", got)
	}

	// With the authorized override the same two lookups happen and the dial
	// reaches the fixture through the validated second answer.
	body, err := Get(RequestParams{URL: target, AllowPrivateHosts: true, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("with AllowPrivateHosts the rebinding fixture must be reachable, got %v", err)
	}
	defer body.Close()
	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "rebind ok" {
		t.Fatalf("body = %q, want %q", got, "rebind ok")
	}
}

func TestResponseBodyMetadata(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/go" {
			http.Redirect(w, r, "/page", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "text/HTML; charset=utf-8")
		_, _ = w.Write([]byte("hi"))
	}))
	defer srv.Close()

	body, err := Get(RequestParams{URL: srv.URL + "/go", AllowPrivateHosts: true, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()

	rb, ok := body.(*ResponseBody)
	if !ok {
		t.Fatalf("Get returned %T, want *ResponseBody", body)
	}
	if rb.StatusCode() != 200 {
		t.Errorf("StatusCode = %d, want 200", rb.StatusCode())
	}
	if rb.ContentType() != "text/html" {
		t.Errorf("ContentType = %q, want text/html", rb.ContentType())
	}
	if rb.FinalURL() != srv.URL+"/page" {
		t.Errorf("FinalURL = %q, want %q", rb.FinalURL(), srv.URL+"/page")
	}
	got, err := io.ReadAll(rb)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hi" {
		t.Errorf("body = %q, want hi", got)
	}
}

// TestTransportReuseAndTimeouts pins the connection-pool fix (one transport per
// policy instead of one per request) and the D-18 timeouts.
func TestTransportReuseAndTimeouts(t *testing.T) {
	strictA := transportFor(false)
	strictB := transportFor(false)
	if strictA != strictB {
		t.Fatal("transportFor(false) must return the same cached transport for connection reuse")
	}
	permissive := transportFor(true)
	if permissive == strictA {
		t.Fatal("the permissive policy must not share a connection pool with the strict one")
	}
	for name, tr := range map[string]*http.Transport{"strict": strictA, "permissive": permissive} {
		if tr.ResponseHeaderTimeout != 30*time.Second {
			t.Errorf("%s: ResponseHeaderTimeout = %s, want 30s", name, tr.ResponseHeaderTimeout)
		}
		if tr.TLSHandshakeTimeout != 15*time.Second {
			t.Errorf("%s: TLSHandshakeTimeout = %s, want 15s", name, tr.TLSHandshakeTimeout)
		}
		if tr.DialContext == nil {
			t.Errorf("%s: DialContext is nil, the host policy would be bypassed", name)
		}
	}
}

// TestRedirectCapDefault proves a caller that forgets MaxRedirects still gets a
// bounded chain instead of an endless bounce.
func TestRedirectCapDefault(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srv.URL+"/next", http.StatusFound)
	}))
	defer srv.Close()

	_, err := Get(RequestParams{URL: srv.URL, AllowPrivateHosts: true, Timeout: 3 * time.Second})
	if err == nil || !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("want a redirect-cap error, got %v", err)
	}
}

// TestRedirectValidationStillRuns keeps the caller-supplied ValidateRedirect
// hook working after the built-in policy accepted the hop.
func TestRedirectValidationStillRuns(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("private payload"))
	}))
	defer target.Close()
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/secret", http.StatusFound)
	}))
	defer front.Close()

	_, err := Get(RequestParams{
		URL:               front.URL,
		AllowPrivateHosts: true,
		ValidateRedirect: func(u *url.URL) error {
			if strings.HasSuffix(u.Path, "/secret") {
				return errors.New("blocked by caller policy")
			}
			return nil
		},
		Timeout: 2 * time.Second,
	})
	if err == nil || !strings.Contains(err.Error(), "blocked by caller policy") {
		t.Fatalf("want the caller validation error, got %v", err)
	}
}
