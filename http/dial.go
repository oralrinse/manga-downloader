// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"time"
)

const dialTimeout = 10 * time.Second

// allowPrivateHosts is the process-wide override behind SetAllowPrivateHosts.
// It is false for every normal download: only tests that serve fixtures from
// httptest (127.0.0.1) and cmd's explicitly-authorized "self-hosted reader"
// path may turn it on.
var allowPrivateHosts atomic.Bool

// SetAllowPrivateHosts overrides the private/loopback/link-local target policy
// for the whole process. It exists for two callers only: tests that serve
// fixtures from httptest (127.0.0.1), and cmd when the URL the USER passed is
// itself a loopback/private address (a self-hosted reader). A public seed URL
// must never turn it on, or D-01 reopens.
//
// The per-request RequestParams.AllowPrivateHosts field can also opt in; the
// two are OR-ed together for the duration of a request.
func SetAllowPrivateHosts(allow bool) {
	allowPrivateHosts.Store(allow)
}

// allowPrivateHostsEnabled reports the process-wide override.
func allowPrivateHostsEnabled() bool {
	return allowPrivateHosts.Load()
}

// effectiveAllowPrivate is the flag every hop of one request must use: the
// per-request opt-in OR the process-wide test/self-hosted override.
func effectiveAllowPrivate(rpAllowPrivate bool) bool {
	return rpAllowPrivate || allowPrivateHostsEnabled()
}

// safeDialContext is the dialer used for every direct request. It resolves the
// hostname exactly once, rejects non-public answers and then dials the
// validated IP literal. Because the connection goes to the address that was
// checked, a second DNS answer cannot redirect it into the LAN (the A24
// DNS-rebinding TOCTOU): there is no window between validation and connect.
//
// There is no loopback exemption: a public page that somehow reaches this
// dialer with 127.0.0.1 is refused like any other internal target. Tests and
// the authorized self-hosted path opt in through SetAllowPrivateHosts or
// RequestParams.AllowPrivateHosts.
func safeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	return safeDialContextPolicy(ctx, network, addr, allowPrivateHostsEnabled())
}

// safeDialContextPolicy is safeDialContext with an explicit private-host
// decision, used by the per-request transports.
func safeDialContextPolicy(ctx context.Context, network, addr string, allowPrivate bool) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: dialTimeout}

	if ip := net.ParseIP(host); ip != nil {
		if !allowPrivate && blockedIP(ip) {
			return nil, fmt.Errorf("%w: %s", errBlockedAddress, ip)
		}
		return dialer.DialContext(ctx, network, addr)
	}

	ips, err := resolveHost(ctx, host, allowPrivate)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, ip := range ips {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("%w: %s has no usable address", errBlockedAddress, host)
}

// IsBlockedIP reports whether ip must not be dialed for a public site. It is
// exported so URL-level checks share the dialer's definition of "internal".
func IsBlockedIP(ip net.IP) bool {
	return blockedIP(ip)
}

// blockedIP covers the ranges that are never a legitimate public manga host:
// loopback, RFC1918, link-local, multicast, the unspecified address,
// IPv6 ULA and carrier-grade NAT (100.64.0.0/10, used by some container/VPN
// setups). IPv4-mapped IPv6 addresses are normalised first so ::ffff:127.0.0.1
// cannot slip past the IPv4 rules.
func blockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	ip = normalizeIP(ip)
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		// 100.64.0.0/10 (RFC 6598 shared address space)
		if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
			return true
		}
	}
	return false
}
