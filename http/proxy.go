// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"

	"golang.org/x/net/proxy"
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

// transport returns the *http.Transport used by request(), routing through the
// session proxy when one was set (a plain direct transport otherwise).
func transport() *http.Transport {
	session.RLock()
	pu := session.proxyURL
	session.RUnlock()

	tr := &http.Transport{
		DisableCompression: true,
	}
	if pu == nil {
		return tr
	}

	switch pu.Scheme {
	case "http", "https":
		tr.Proxy = http.ProxyURL(pu)
	case "socks5", "socks5h":
		// golang.org/x/net's SOCKS5 dialer passes the target hostname through to
		// the proxy un-resolved, i.e. remote DNS for both socks5 and socks5h.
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
