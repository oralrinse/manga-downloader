// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"fmt"
	"net/url"
)

// ValidatePublicRedirect is the default hop policy for adapters that do not
// implement their own ValidateRedirect/ MaxRedirects pair (all native sites).
//
// It applies exactly the same host policy as the first request and the dialer
// (checkURL): only http/https, no embedded credentials, and no target that is
// - or resolves to - loopback, RFC1918, link-local, ULA or other non-public
// addresses. Hostnames are resolved here as well as at dial time, so a name
// that answers with a LAN address is rejected at the redirect hop instead of
// only at connect time.
//
// The origin argument is kept for API compatibility with callers that pass it
// (downloader/fetch.go); it no longer grants a loopback exemption, because a
// public page could otherwise bounce a download into 127.0.0.1 (D-01). Tests
// and the authorized self-hosted path opt in through SetAllowPrivateHosts.
//
// Do not pass this as RequestParams.ValidateRedirect unless you also need it:
// request() already applies the full hop policy to every redirect hop using
// that request's effective allowPrivate decision, and only then calls the
// ValidateRedirect callback. This function can see just the process-wide
// SetAllowPrivateHosts switch, never a per-request RequestParams.AllowPrivateHosts
// opt-in, so in that position it would re-block a hop the request itself was
// authorized to follow. Prefer leaving ValidateRedirect nil (the default
// policy) or supplying a site's own additional host allowlist.
func ValidatePublicRedirect(origin string, target *url.URL) error {
	_ = origin
	return ValidateRedirectURL(target, allowPrivateHostsEnabled())
}

// ValidateRedirectURL validates one redirect target with an explicit
// private-host decision. Prefer ValidatePublicRedirect in request paths.
func ValidateRedirectURL(target *url.URL, allowPrivate bool) error {
	if target == nil {
		return fmt.Errorf("redirect to blocked target: nil URL")
	}
	if err := checkURL(context.Background(), target, allowPrivate); err != nil {
		return fmt.Errorf("redirect to %s blocked: %w", target.Redacted(), err)
	}
	return nil
}
