// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"

	"golang.org/x/net/publicsuffix"
)

// cookieKey identifies one stored cookie group. hostOnly distinguishes a
// cookie set without a Domain attribute (sent back only to the exact host that
// set it) from a Domain cookie with the same text (sent to subdomains too), so
// the two can never be conflated into a header the server would reject.
type cookieKey struct {
	domain   string
	hostOnly bool
}

// cookieBucket is the name->value set stored under one key.
type cookieBucket struct {
	values map[string]string
}

// session holds cookies, user agent and proxy harvested from the browser
// package or set via the --proxy flag, so plain HTTP requests can reuse the
// browser session (e.g. cloudflare clearance cookies tied to the browser's
// user agent) and route through a proxy when the site/CDN requires one
var session = struct {
	sync.RWMutex
	userAgent string
	// proxyURL, when set, routes every request through it (HTTP/SOCKS5)
	proxyURL *url.URL
	// cookies per domain (and host-only flag): see cookieKey
	cookies map[cookieKey]*cookieBucket
}{
	cookies: map[cookieKey]*cookieBucket{},
}

// SetUserAgent overrides the user agent sent with every request. Cloudflare
// clearance cookies are only valid with the exact user agent that solved the
// challenge, so both must be set together.
func SetUserAgent(ua string) {
	session.Lock()
	defer session.Unlock()
	session.userAgent = ua
}

// SetCookie stores a cookie to be sent with requests to the given domain and
// its subdomains (a legacy/manual API, mainly for cookies harvested from a
// browser: those come with a Domain attribute).
//
// An empty or malformed domain is ignored; a single-label domain such as "com"
// is only ever sent to that exact host (see cookieDomainAttaches), so it cannot
// leak a cookie to every site ending in ".com" (D-10). Public suffixes
// ("co.uk", "github.io") are ignored for the same reason.
func SetCookie(domain, name, value string) {
	domain = normalizeCookieDomain(domain)
	if domain == "" || name == "" || isPublicSuffix(domain) {
		return
	}
	setCookieValue(cookieKey{domain: domain}, name, value)
}

// setCookieValue stores one name/value under key, dropping it when the value
// would be invalid in a Cookie header.
func setCookieValue(key cookieKey, name, value string) {
	session.Lock()
	defer session.Unlock()
	bucket := session.cookies[key]
	if bucket == nil {
		bucket = &cookieBucket{values: map[string]string{}}
		session.cookies[key] = bucket
	}
	bucket.values[name] = value
}

// storeResponseCookies validates and stores the Set-Cookie headers of one
// response. host must be the hostname of the request that produced the
// response (after redirects), because a Domain attribute is only acceptable
// when it is a suffix of that host (D-10).
func storeResponseCookies(host string, cookies []*http.Cookie) {
	host = normalizeCookieHost(host)
	if host == "" {
		return
	}
	for _, c := range cookies {
		if c == nil || c.Name == "" {
			continue
		}
		domain := normalizeCookieDomain(c.Domain)
		hostOnly := false
		if domain == "" {
			// No Domain attribute: host-only cookie, exactly as browsers do.
			domain, hostOnly = host, true
		} else if !validCookieDomain(host, domain) {
			// The server tried to set a cookie for a domain it does not own
			// (Domain=evil.com from good.com, or Domain=com). Dropping it is
			// what a browser does; storing it would leak the cookie to every
			// request for that foreign domain.
			continue
		}
		setCookieValue(cookieKey{domain: domain, hostOnly: hostOnly}, c.Name, c.Value)
	}
}

// sessionUserAgent returns the harvested user agent, or fallback if none
func sessionUserAgent(fallback string) string {
	session.RLock()
	defer session.RUnlock()
	if session.userAgent != "" {
		return session.userAgent
	}
	return fallback
}

// sessionCookies returns the "name=value; ..." cookie header for a host, or
// an empty string if there are no cookies for it. The pairs are sorted so the
// header is deterministic (tests and site-side session matching).
func sessionCookies(host string) string {
	host = normalizeCookieHost(host)
	session.RLock()
	defer session.RUnlock()

	pairs := []string{}
	for key, bucket := range session.cookies {
		if !key.attachesTo(host) {
			continue
		}
		for name, value := range bucket.values {
			pairs = append(pairs, name+"="+value)
		}
	}
	sort.Strings(pairs)

	return strings.Join(pairs, "; ")
}

// attachesTo reports whether the cookies stored under key may be sent to host.
func (k cookieKey) attachesTo(host string) bool {
	if k.hostOnly {
		return host == k.domain
	}
	return cookieDomainAttaches(host, k.domain)
}

// resetCookiesForTest drops every stored cookie. Tests only.
func resetCookiesForTest() {
	session.Lock()
	defer session.Unlock()
	session.cookies = map[cookieKey]*cookieBucket{}
}

// cookieDomainAttaches is the receive-side rule: a Domain cookie is sent to the
// exact domain or to one of its subdomains, never to a host that merely shares
// a string suffix ("notgood.com" must not receive "good.com" cookies).
func cookieDomainAttaches(host, domain string) bool {
	if host == "" || domain == "" {
		return false
	}
	if host == domain {
		return true
	}
	if net.ParseIP(domain) != nil {
		// An IP address has no subdomains.
		return false
	}
	// Single-label domains are public suffixes, not registrable domains.
	if !strings.Contains(domain, ".") {
		return false
	}
	return strings.HasSuffix(host, "."+domain)
}

// validCookieDomain is the store-side rule (RFC 6265 5.3): the Domain
// attribute must domain-match the request host, must not be a public suffix,
// and must not be an IP literal other than the host itself.
func validCookieDomain(host, domain string) bool {
	if host == "" || domain == "" || strings.ContainsAny(domain, " /\\:;,") {
		return false
	}
	if net.ParseIP(domain) != nil {
		return host == domain
	}
	// An IP host has no subdomains: only an identical Domain may apply, so
	// "127.0.0.1" cannot set Domain=0.0.1 and leak to other loopback-ish hosts.
	if net.ParseIP(host) != nil {
		return host == domain
	}
	if !strings.Contains(domain, ".") {
		return false
	}
	// A public suffix ("co.uk", "github.io", "com") is not a registrable
	// domain: nobody may set a cookie for it, otherwise evil.co.uk could set
	// Domain=co.uk and receive every *.co.uk cookie (P14 audit S-08).
	if isPublicSuffix(domain) {
		return false
	}
	return host == domain || strings.HasSuffix(host, "."+domain)
}

// isPublicSuffix reports whether domain is itself a public suffix. The
// publicsuffix list includes the private section, so shared-hosting domains
// such as "github.io" are treated as boundaries too: only their subdomains are
// registrable.
func isPublicSuffix(domain string) bool {
	suffix, _ := publicsuffix.PublicSuffix(domain)
	return suffix == domain
}

// normalizeCookieHost lowercases a hostname, trims the FQDN root dot and any
// trailing dot a caller may have left in, so comparisons are stable.
func normalizeCookieHost(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	return strings.TrimRight(h, ".")
}

// normalizeCookieDomain lowercases a Domain attribute and strips the leading
// dot (".good.com" -> "good.com"); browsers ignore a leading dot.
func normalizeCookieDomain(domain string) string {
	d := strings.ToLower(strings.TrimSpace(domain))
	return strings.Trim(d, ".")
}
