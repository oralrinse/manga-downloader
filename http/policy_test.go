// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// stubResolver replaces the package resolver for one test and counts lookups,
// so a test can prove the policy resolved a hostname (or refused it without
// resolving it at all).
type stubResolver struct {
	answers map[string][]string
	calls   atomic.Int32
}

func newStubResolver(t *testing.T, answers map[string][]string) *stubResolver {
	t.Helper()
	s := &stubResolver{answers: map[string][]string{}}
	for host, ips := range answers {
		s.answers[strings.ToLower(host)] = ips
	}
	restore := setLookupIPForTest(func(_ context.Context, host string) ([]net.IPAddr, error) {
		s.calls.Add(1)
		raw, ok := s.answers[strings.ToLower(host)]
		if !ok {
			return nil, fmt.Errorf("stub resolver: no answer for %q", host)
		}
		out := make([]net.IPAddr, 0, len(raw))
		for _, r := range raw {
			ip := net.ParseIP(r)
			if ip == nil {
				return nil, fmt.Errorf("stub resolver: bad IP %q for %q", r, host)
			}
			out = append(out, net.IPAddr{IP: ip})
		}
		return out, nil
	})
	t.Cleanup(restore)
	return s
}

func (s *stubResolver) Calls() int { return int(s.calls.Load()) }

func TestPolicyCheckHostIPLiterals(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "127.10.0.1", "::1",
		"10.0.0.1", "172.16.0.1", "172.31.255.255", "192.168.0.1",
		"169.254.1.1", "fe80::1", "fc00::1",
		"::ffff:127.0.0.1", "0.0.0.0", "::",
	}
	public := []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111", "100.128.0.1"}

	for _, host := range blocked {
		stub := newStubResolver(t, nil)
		if err := checkHost(host, false); err == nil {
			t.Errorf("checkHost(%q, false) = nil, want blocked", host)
		}
		if stub.Calls() != 0 {
			t.Errorf("checkHost(%q) resolved a literal IP", host)
		}
		if err := checkHost(host, true); err != nil {
			t.Errorf("checkHost(%q, true) = %v, want nil (authorized override)", host, err)
		}
	}
	for _, host := range public {
		if err := checkHost(host, false); err != nil {
			t.Errorf("checkHost(%q, false) = %v, want nil", host, err)
		}
	}
}

// TestCheckHostForbiddenHostnames covers the names that must never be resolved
// through a system resolver: they are either the local machine or mDNS/private
// DNS suffixes.
func TestPolicyCheckHostForbiddenHostnames(t *testing.T) {
	stub := newStubResolver(t, map[string][]string{
		"localhost":     {"127.0.0.1"},
		"foo.localhost": {"127.0.0.1"},
		"x.internal":    {"10.0.0.1"},
		"printer.local": {"192.168.0.5"},
		"nas.home.arpa": {"192.168.0.6"},
		"public.test":   {"93.184.216.34"},
	})
	for _, host := range []string{"localhost", "foo.localhost", "x.internal", "printer.local", "nas.home.arpa"} {
		if err := checkHost(host, false); err == nil {
			t.Errorf("checkHost(%q) = nil, want blocked", host)
		} else if !strings.Contains(err.Error(), "blocked") {
			t.Errorf("checkHost(%q) error %v does not mention blocked", host, err)
		}
	}
	if got := stub.Calls(); got != 0 {
		t.Errorf("forbidden hostnames were resolved %d times, want 0", got)
	}
	if err := checkHost("localhost", true); err != nil {
		t.Errorf("checkHost(localhost, true) = %v, want nil (authorized override)", err)
	}
	if err := checkHost("public.test", false); err != nil {
		t.Errorf("checkHost(public.test) = %v, want nil", err)
	}
}

// A hostname is only acceptable when EVERY answer is public: a rebinding server
// that mixes a public and a private address must be refused as a whole.
func TestPolicyCheckHostRejectsAnyPrivateAnswer(t *testing.T) {
	newStubResolver(t, map[string][]string{"mixed.test": {"93.184.216.34", "10.0.0.7"}})
	err := checkHost("mixed.test", false)
	if err == nil {
		t.Fatal("hostname with one private answer must be blocked")
	}
	if !errors.Is(err, errBlockedAddress) {
		t.Fatalf("want errBlockedAddress, got %v", err)
	}
	if !strings.Contains(err.Error(), "10.0.0.7") {
		t.Fatalf("error should name the offending address, got %v", err)
	}
	// One unparseable answer also fails closed.
	newStubResolver(t, map[string][]string{"mixed.test": {"93.184.216.34", "not-an-ip"}})
	if err := checkHost("mixed.test", false); err == nil {
		t.Fatal("unparseable answer must fail closed")
	}
}

func TestPolicyCheckHostAllowsPrivateWithOverride(t *testing.T) {
	newStubResolver(t, map[string][]string{"lan.test": {"10.0.0.7", "192.168.0.9"}})
	if err := checkHost("lan.test", false); err == nil {
		t.Fatal("private answers must be blocked by default")
	}
	if err := checkHost("lan.test", true); err != nil {
		t.Fatalf("AllowPrivateHosts must permit the same answers, got %v", err)
	}
}

func TestPolicyCheckURL(t *testing.T) {
	stub := newStubResolver(t, map[string][]string{"cdn.test": {"93.184.216.34"}})
	parse := func(raw string) *url.URL {
		t.Helper()
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatalf("bad test URL %q: %v", raw, err)
		}
		return u
	}
	cases := []struct {
		name    string
		url     string
		wantErr string
	}{
		{"public https", "https://cdn.test/page", ""},
		{"public http", "http://8.8.8.8/x", ""},
		{"ftp", "ftp://cdn.test/x", "scheme"},
		{"file", "file:///etc/passwd", "scheme"},
		{"javascript", "javascript:alert(1)", "scheme"},
		{"credentials", "https://user:pass@cdn.test/x", "credentials"},
		{"loopback", "http://127.0.0.1:8080/x", "blocked"},
		{"ipv6 loopback", "http://[::1]:8080/x", "blocked"},
		{"private literal", "http://10.1.2.3/x", "blocked"},
		{"local name", "http://printer.local/x", "blocked"},
		{"empty host", "http:///x", "blocked"},
	}
	for _, c := range cases {
		err := checkURL(context.Background(), parse(c.url), false)
		if c.wantErr == "" {
			if err != nil {
				t.Errorf("%s: checkURL(%s) = %v, want nil", c.name, c.url, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s: checkURL(%s) = nil, want error containing %q", c.name, c.url, c.wantErr)
			continue
		}
		if !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: checkURL(%s) = %v, want error containing %q", c.name, c.url, err, c.wantErr)
		}
	}
	if stub.Calls() == 0 {
		t.Error("the public hostname case should have resolved cdn.test through the injected resolver")
	}
}
