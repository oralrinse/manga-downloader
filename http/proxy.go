// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"golang.org/x/net/proxy"
)

// Transport timeouts. ResponseHeaderTimeout bounds the wait between sending a
// request and receiving the response headers: without it a site (or a stuck
// proxy) that accepts the connection and never answers hangs a worker forever
// (D-18). The request Timeout still bounds the whole body read.
const (
	responseHeaderTimeout = 30 * time.Second
	tlsHandshakeTimeout   = 15 * time.Second
	idleConnTimeout       = 90 * time.Second
	maxIdleConns          = 32
	maxIdleConnsPerHost   = 16
)

// The transport cache is keyed by the private-host policy and the proxy URL.
// One Transport per policy keeps its connection pool warm across requests
// (the old code built a new http.Client + Transport per request, so every
// page/image paid a fresh TCP+TLS handshake), while still giving the strict
// and the test/self-hosted paths separate, non-interchangeable pools.
var (
	transportMu    sync.Mutex
	transportCache = map[bool]*http.Transport{}
	transportProxy string
)

// SetProxy configures a proxy for every subsequent request: an HTTP(S) proxy,
// or a SOCKS5 proxy. A socks5h:// URL resolves hostnames through the proxy too
// (no local DNS), which matters when the target domain is only resolvable from
// outside the local network. Any request issued before SetProxy is direct.
func SetProxy(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid proxy %q: %w", raw, err)
	}
	switch u.Scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return fmt.Errorf("unsupported proxy scheme %q (use http, https, socks5 or socks5h)", u.Scheme)
	}

	session.Lock()
	session.proxyURL = u
	session.Unlock()
	return nil
}

// ResetProxy drops the session proxy and returns every subsequent request to a
// direct connection. It exists for callers that mutate the global session (and
// for tests that must not leak a proxy into the next case); command-line code
// configures the proxy once from the flags.
func ResetProxy() {
	session.Lock()
	session.proxyURL = nil
	session.Unlock()
}

// transportFor returns the shared *http.Transport for the given private-host
// policy, routing through the session proxy when one was set.
func transportFor(allowPrivate bool) *http.Transport {
	session.RLock()
	pu := session.proxyURL
	session.RUnlock()

	proxyKey := ""
	if pu != nil {
		proxyKey = pu.String()
	}

	transportMu.Lock()
	defer transportMu.Unlock()
	if proxyKey != transportProxy {
		// The proxy changed: the pooled connections point at the old route,
		// so drop them instead of reusing them.
		for _, tr := range transportCache {
			tr.CloseIdleConnections()
		}
		transportCache = map[bool]*http.Transport{}
		transportProxy = proxyKey
	}
	if tr, ok := transportCache[allowPrivate]; ok {
		return tr
	}
	tr := newTransport(pu, allowPrivate)
	transportCache[allowPrivate] = tr
	return tr
}

// newTransport builds the transport for one policy/proxy combination.
func newTransport(pu *url.URL, allowPrivate bool) *http.Transport {
	tr := &http.Transport{
		DisableCompression:     true,
		ResponseHeaderTimeout:  responseHeaderTimeout,
		TLSHandshakeTimeout:    tlsHandshakeTimeout,
		IdleConnTimeout:        idleConnTimeout,
		MaxIdleConns:           maxIdleConns,
		MaxIdleConnsPerHost:    maxIdleConnsPerHost,
		MaxResponseHeaderBytes: 1 << 20,
		// Every branch below installs a custom DialContext (host policy,
		// proxy, SOCKS5). net/http treats that as "this transport does its own
		// dialing" and silently disables HTTP/2 unless this flag is set, which
		// left every request speaking HTTP/1.1 - unlike any browser. Some CDNs
		// rate-limit the HTTP/1.1 profile hard: WordPress.com (files.wordpress.com,
		// behind manhuaplus.com) answered 429 to 5 of 6 HTTP/1.1 image requests
		// from the same proxy and 6/6 over HTTP/2. The custom dialers still run
		// for the TCP connection, so the first-hop/redirect host policy and the
		// DNS-rebinding pinning are unchanged.
		ForceAttemptHTTP2: true,
	}

	if pu == nil {
		// Direct mode: the dialer applies the host policy to the resolved
		// address and connects to exactly that IP, closing the DNS-rebinding
		// window (A24). No loopback exemption: see SetAllowPrivateHosts.
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return safeDialContextPolicy(ctx, network, addr, allowPrivate)
		}
		return tr
	}

	switch pu.Scheme {
	case "http", "https":
		// An HTTP proxy resolves the target itself; this process only dials the
		// operator-configured proxy address, which may legitimately be on the
		// LAN or loopback. The target URL is still validated by the URL-level
		// policy (first hop, every redirect hop) before the proxy is asked for
		// it, so a page cannot point the proxy at 127.0.0.1.
		tr.Proxy = http.ProxyURL(pu)
		tr.DialContext = (&net.Dialer{Timeout: dialTimeout}).DialContext
	case "socks5", "socks5h":
		// golang.org/x/net's SOCKS5 dialer passes the target hostname through to
		// the proxy un-resolved, i.e. remote DNS for both socks5 and socks5h.
		// That means the local resolver never sees the target, so the URL-level
		// policy is the only check that can run; it rejects private literals and
		// private names, but a remote-only hostname cannot be resolved locally
		// (documented residual risk: a SOCKS5 proxy the operator chose can still
		// reach private addresses, exactly like any proxy).
		dialer, err := proxy.SOCKS5("tcp", pu.Host, nil, proxy.Direct)
		if err != nil {
			return tr // never expected: SetProxy already validated the URL
		}
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.Dial(network, addr)
		}
	}

	return tr
}
