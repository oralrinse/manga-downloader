// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/browser"
	"github.com/elboletaire/manga-downloader/http"
)

// browserGetHTML is the seam used by fetchHTML so tests can stub the browser
// instead of launching a real Chrome. It is a variable, not a build tag,
// because the fallback has to be exercised by the same code path production
// uses (a test-only switch would let a broken wiring ship unnoticed).
var browserGetHTML = browser.GetHTML

// maxFallbackHTMLBytes bounds the plain-HTTP read that decides whether a
// fallback is needed. Without it, a challenge response that never ends (or a
// served file) would be read into memory without limit — the same defect P0-2
// fixed for the shared http.GetText path.
const maxFallbackHTMLBytes = 16 << 20

// challengeMarkers are snippets Cloudflare (and similar WAFs) put in the body
// of an interstitial served with HTTP 200, so a "successful" request can still
// be a challenge page. Only checked on small bodies: a real series page is
// hundreds of kilobytes, while these interstitials are a few kilobytes.
var challengeMarkers = []string{
	"Just a moment...",
	"Attention Required!",
	"Enable JavaScript and cookies to continue",
	"cf-browser-verification",
	"cf_chl_opt",
	"challenge-platform",
}

// maxChallengeBodyBytes bounds the challenge sniffing: pages larger than this
// are treated as real content even if a marker string appears somewhere in a
// script tag.
const maxChallengeBodyBytes = 64 << 10

// browserFallbackTimeout bounds a single rendered fetch. Rendering a Cloudflare
// protected page takes 15-25s on this machine (headless attempt, then the
// visible retry), so the cap has to be generous; it is only paid on pages the
// plain HTTP path could not read.
const browserFallbackTimeout = 90 * time.Second

// looksLikeChallengePage reports whether an HTTP 200 body is actually a WAF
// interstitial. Without this, a challenge page would be parsed as a series page
// with zero chapters and the site would look "empty" instead of blocked (the
// exact failure class P12 found in fanfox and kewnscans).
func looksLikeChallengePage(body []byte) bool {
	if len(body) == 0 || len(body) > maxChallengeBodyBytes {
		return false
	}
	text := string(body)
	for _, marker := range challengeMarkers {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

// fetchHTML returns the HTML of params.URL, using the shared browser as a
// fallback when plain HTTP cannot read the page.
//
// The fallback triggers on the failures that mean "blocked, not missing":
// 401/403/429/503 responses and 2xx bodies that are a WAF interstitial. A 404
// or a 500 is a real answer and is returned as-is, so callers keep their
// diagnosable errors instead of a 20s browser detour.
//
// Cookies and the browser user agent are harvested into the http package by
// browser.GetHTML, so the plain HTTP image downloads that follow reuse the same
// session (Keyoapp images live on a separate CDN that does not need them, but
// the same helper is meant for readers whose CDN is cookie-gated).
func fetchHTML(params http.RequestParams, waitSelector string, timeout time.Duration) (string, error) {
	body, err := http.Get(params)
	if err == nil {
		data, readErr := io.ReadAll(io.LimitReader(body, maxFallbackHTMLBytes+1))
		body.Close()
		if readErr != nil {
			return "", readErr
		}
		if len(data) > maxFallbackHTMLBytes {
			return "", fmt.Errorf("%s returned more than %d bytes of HTML", params.URL, maxFallbackHTMLBytes)
		}
		if !looksLikeChallengePage(data) {
			return string(data), nil
		}
		err = fmt.Errorf("%s returned a challenge page instead of content", params.URL)
	} else if !isBlockedStatus(err) {
		return "", err
	}

	if timeout <= 0 {
		timeout = browserFallbackTimeout
	}
	// The browser is not exempt from the checks the plain path applies: the
	// plain request above validated this URL on its first hop, but a fallback
	// is exactly the place where an unchecked navigation could be smuggled in,
	// so re-check the target and carry the run context (Ctrl+C, --timeout) into
	// the render. The one exception is the same explicit opt-in the plain path
	// honours (an authorized self-hosted profile or a test fixture).
	if params.AllowPrivateHosts {
		release, authErr := browser.AuthorizePrivateHost(params.URL)
		if authErr != nil {
			return "", fmt.Errorf("%w (browser fallback refused: %v)", err, authErr)
		}
		defer release()
	} else if guardErr := http.CheckPublicURL(params.URL); guardErr != nil {
		return "", fmt.Errorf("%w (browser fallback refused: %v)", err, guardErr)
	}
	browser.SetParentContext(http.RunContext())
	defer browser.SetParentContext(nil)

	html, browserErr := browserGetHTML(params.URL, waitSelector, timeout)
	if browserErr != nil {
		return "", fmt.Errorf("%w (browser fallback also failed: %v)", err, browserErr)
	}
	return html, nil
}

// isBlockedStatus reports whether err is a status that means "the server
// refuses to serve this client" (as opposed to "this resource does not exist").
func isBlockedStatus(err error) bool {
	var statusErr *http.HTTPStatusError
	if !errors.As(err, &statusErr) {
		return false
	}
	switch statusErr.Code {
	case 401, 403, 429, 503:
		return true
	default:
		return false
	}
}
