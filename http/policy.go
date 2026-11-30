// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"
)

// errBlockedHost is returned when a hostname is refused by name (localhost,
// *.local, .internal, .home.arpa) or cannot be resolved to a usable address.
var errBlockedHost = errors.New("refusing to connect to a blocked host")

// errBlockedAddress is returned when a host resolves (or is written) to an
// address the downloader must never dial: loopback, RFC1918, link-local,
// carrier-grade NAT or other non-public ranges.
var errBlockedAddress = errors.New("refusing to connect to a non-public address")

// resolverFn is the process-wide DNS resolver used by both the URL policy and
// the dialer. Tests replace it (see setLookupIPForTest) to simulate DNS
// answers: a hostname that resolves into the LAN, or a rebinding server that
// answers a public IP first and a private one later.
var (
	resolverMu sync.RWMutex
	resolverFn func(context.Context, string) ([]net.IPAddr, error)
)

// lookupHost resolves host with the injected resolver, falling back to the
// system resolver. It is deliberately a single seam: the policy check and the
// dialer must see the same DNS view.
func lookupHost(ctx context.Context, host string) ([]net.IPAddr, error) {
	resolverMu.RLock()
	fn := resolverFn
	resolverMu.RUnlock()
	if fn != nil {
		return fn(ctx, host)
	}
	return net.DefaultResolver.LookupIPAddr(ctx, host)
}

// setLookupIPForTest installs fn as the resolver and returns a restore func.
// It is only used by tests: production always resolves through the system.
func setLookupIPForTest(fn func(context.Context, string) ([]net.IPAddr, error)) func() {
	resolverMu.Lock()
	prev := resolverFn
	resolverFn = fn
	resolverMu.Unlock()
	return func() {
		resolverMu.Lock()
		resolverFn = prev
		resolverMu.Unlock()
	}
}

// checkHost is the single host-policy entry point. It accepts IP literals and
// hostnames; hostnames are resolved and EVERY answer must pass the same
// address rules, so a name that returns one public and one private address is
// rejected as a whole instead of silently dialing the public one.
//
// allowPrivate is the test / explicitly-authorized-profile escape hatch. The
// production default is false and must stay false for untrusted URLs.
func checkHost(host string, allowPrivate bool) error {
	return checkHostContext(context.Background(), host, allowPrivate)
}

// checkHostContext is checkHost with a cancellation context for the DNS
// lookup (request paths pass the caller's context).
func checkHostContext(ctx context.Context, host string, allowPrivate bool) error {
	_, err := resolveHost(ctx, host, allowPrivate)
	return err
}

// resolveHost applies the host policy and returns the validated addresses.
// safeDialContext dials exactly these addresses (no second resolution), which
// is what closes the DNS-rebinding window: the answer that passed the check is
// the answer that gets connected to.
func resolveHost(ctx context.Context, host string, allowPrivate bool) ([]net.IP, error) {
	h := normalizeHost(host)
	if h == "" {
		return nil, fmt.Errorf("blocked host: empty hostname: %w", errBlockedHost)
	}
	if ip := net.ParseIP(h); ip != nil {
		if !allowPrivate && blockedIP(ip) {
			return nil, fmt.Errorf("blocked address %s: %w", ip, errBlockedAddress)
		}
		return []net.IP{normalizeIP(ip)}, nil
	}
	if !allowPrivate && forbiddenHostname(h) {
		return nil, fmt.Errorf("blocked host %q: %w", h, errBlockedHost)
	}

	addrs, err := lookupHost(ctx, h)
	if err != nil {
		return nil, fmt.Errorf("blocked host %q: cannot resolve: %w", h, err)
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("blocked host %q: no addresses: %w", h, errBlockedHost)
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, addr := range addrs {
		ip := normalizeIP(addr.IP)
		if ip == nil {
			return nil, fmt.Errorf("blocked host %q: unparseable address: %w", h, errBlockedHost)
		}
		if !allowPrivate && blockedIP(ip) {
			return nil, fmt.Errorf("blocked host %q resolves to %s: %w", h, ip, errBlockedAddress)
		}
		ips = append(ips, ip)
	}
	return ips, nil
}

// checkURL is the policy for one hop: scheme, embedded credentials and host.
// It is applied to the initial request URL and to every redirect target.
func checkURL(ctx context.Context, u *url.URL, allowPrivate bool) error {
	if u == nil {
		return fmt.Errorf("blocked URL: nil: %w", errBlockedHost)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return fmt.Errorf("blocked URL scheme %q: only http and https are allowed", u.Scheme)
	}
	if u.User != nil {
		return fmt.Errorf("blocked URL %q: embedded credentials are not allowed", u.Redacted())
	}
	return checkHostContext(ctx, u.Hostname(), allowPrivate)
}

// CheckPublicURL applies the egress policy to a raw URL: http/https only, no
// embedded credentials, and the host must resolve to public addresses. It is
// what the browser fallback uses, because Chrome follows redirects and loads
// subresources on its own, outside this package's request path (P14 S-05).
//
// The process-wide SetAllowPrivateHosts override still applies (test fixtures
// and the authorized self-hosted path), exactly as it does for the direct
// dialer; there is no per-URL exemption.
func CheckPublicURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL %q: %w", shortURL(rawURL), err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return checkURL(ctx, u, effectiveAllowPrivate(false))
}

// normalizeHost lowercases a host, drops the FQDN root dot and any IPv6
// brackets so all callers compare the same text.
func normalizeHost(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	h = strings.TrimRight(h, ".")
	if strings.HasPrefix(h, "[") && strings.HasSuffix(h, "]") {
		h = strings.TrimSuffix(strings.TrimPrefix(h, "["), "]")
	}
	return h
}

// normalizeIP converts an IPv4-mapped IPv6 address (::ffff:127.0.0.1) to its
// IPv4 form, so the IPv4 rules below can never be bypassed with a mapped
// literal.
func normalizeIP(ip net.IP) net.IP {
	if ip == nil {
		return nil
	}
	if v4 := ip.To4(); v4 != nil {
		return v4
	}
	return ip
}

// forbiddenHostname covers names that can never be a public site and are
// commonly used to reach the local machine or the LAN through a resolver.
func forbiddenHostname(h string) bool {
	if h == "localhost" {
		return true
	}
	for _, suffix := range []string{".localhost", ".local", ".internal", ".home.arpa"} {
		if strings.HasSuffix(h, suffix) {
			return true
		}
	}
	return false
}
