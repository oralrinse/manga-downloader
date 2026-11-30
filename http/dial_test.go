// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"errors"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIsBlockedIP(t *testing.T) {
	cases := []struct {
		ip      string
		blocked bool
	}{
		{"127.0.0.1", true},
		{"127.10.20.30", true},
		{"::1", true},
		{"::ffff:127.0.0.1", true}, // IPv4-mapped IPv6 loopback
		{"::ffff:10.0.0.5", true},  // IPv4-mapped RFC1918
		{"10.0.0.5", true},
		{"172.16.3.4", true},
		{"172.31.255.255", true},
		{"192.168.1.1", true},
		{"169.254.169.254", true}, // cloud metadata
		{"100.64.0.1", true},      // carrier-grade NAT
		{"100.127.255.254", true},
		{"0.0.0.0", true},
		{"::", true},
		{"224.0.0.1", true},
		{"ff02::1", true},
		{"fc00::1", true},
		{"fe80::1", true},
		{"8.8.8.8", false},
		{"1.1.1.1", false},
		{"2606:4700:4700::1111", false},
		{"100.128.0.1", false}, // just outside 100.64/10
	}
	for _, c := range cases {
		ip := net.ParseIP(c.ip)
		if ip == nil {
			t.Fatalf("bad test ip %q", c.ip)
		}
		if got := IsBlockedIP(ip); got != c.blocked {
			t.Errorf("IsBlockedIP(%s) = %v, want %v", c.ip, got, c.blocked)
		}
	}
	if !IsBlockedIP(nil) {
		t.Error("nil IP should be blocked")
	}
}

// TestSafeDialContextRejectsPrivateLiteral proves the dialer refuses an
// internal target even when the URL layer was bypassed (A24).
func TestSafeDialContextRejectsPrivateLiteral(t *testing.T) {
	_, err := safeDialContext(context.Background(), "tcp", "10.0.0.1:80")
	if err == nil {
		t.Fatal("expected the private literal to be rejected")
	}
	if !errors.Is(err, errBlockedAddress) {
		t.Fatalf("expected errBlockedAddress, got %v", err)
	}
}

func TestSafeDialContextRejectsLoopbackLiteral(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:80", "[::1]:80", "0.0.0.0:80"} {
		if _, err := safeDialContext(context.Background(), "tcp", addr); err == nil {
			t.Errorf("safeDialContext(%s) = nil error, want blocked", addr)
		}
	}
}

func TestSafeDialContextRejectsLocalhostName(t *testing.T) {
	_, err := safeDialContext(context.Background(), "tcp", "localhost:80")
	if err == nil {
		t.Fatal("expected localhost to be rejected")
	}
	if !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("expected a blocked-host error, got %v", err)
	}
}

// TestSafeDialContextAllowsLoopbackFixture keeps httptest usable, but only
// through the explicit authorized-private path: the production default must
// not dial loopback (that exemption was D-01).
func TestSafeDialContextAllowsLoopbackFixture(t *testing.T) {
	server := httptest.NewServer(nil)
	defer server.Close()

	addr := strings.TrimPrefix(server.URL, "http://")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := safeDialContextPolicy(ctx, "tcp", addr, true)
	if err != nil {
		t.Fatalf("loopback fixture should be dialable with the override, got %v", err)
	}
	conn.Close()
}

// TestSafeDialContextDialsValidatedIP proves the dialer resolves once, checks
// the answer and then dials that exact IP: the fixture hostname never reaches
// the real resolver, it is mapped to the test server by the injected one.
func TestSafeDialContextDialsValidatedIP(t *testing.T) {
	server := httptest.NewServer(nil)
	defer server.Close()

	host, port, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	stub := newStubResolver(t, map[string][]string{"fixture.test": {host}})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := safeDialContextPolicy(ctx, "tcp", net.JoinHostPort("fixture.test", port), true)
	if err != nil {
		t.Fatalf("dial through the validated resolver answer failed: %v", err)
	}
	conn.Close()
	if stub.Calls() != 1 {
		t.Errorf("dialer resolved %d times, want exactly 1", stub.Calls())
	}
}

// TestSafeDialContextRejectsAnyPrivateAnswer is the dial-layer half of the
// rebinding defence: a hostname whose answer set contains a private address is
// refused outright instead of trying the public one.
func TestSafeDialContextRejectsAnyPrivateAnswer(t *testing.T) {
	newStubResolver(t, map[string][]string{"mixed.test": {"93.184.216.34", "10.0.0.7"}})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := safeDialContextPolicy(ctx, "tcp", "mixed.test:80", false)
	if err == nil {
		t.Fatal("expected the mixed answer set to be rejected")
	}
	if !errors.Is(err, errBlockedAddress) {
		t.Fatalf("want errBlockedAddress, got %v", err)
	}
	if !strings.Contains(err.Error(), "10.0.0.7") {
		t.Fatalf("error should name the rejected address, got %v", err)
	}
}

func TestSetAllowPrivateHostsTogglesProcessPolicy(t *testing.T) {
	server := httptest.NewServer(nil)
	defer server.Close()

	if allowPrivateHostsEnabled() {
		t.Fatal("process policy must default to false")
	}
	if _, err := safeDialContext(context.Background(), "tcp", strings.TrimPrefix(server.URL, "http://")); err == nil {
		t.Fatal("default process policy must refuse a loopback fixture")
	}
	SetAllowPrivateHosts(true)
	t.Cleanup(func() { SetAllowPrivateHosts(false) })
	if !allowPrivateHostsEnabled() {
		t.Fatal("SetAllowPrivateHosts(true) did not take effect")
	}
	if !effectiveAllowPrivate(false) {
		t.Fatal("the process override must be OR-ed with the per-request flag")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := safeDialContext(ctx, "tcp", strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatalf("with the process override a loopback target must be dialable, got %v", err)
	}
	conn.Close()
}
