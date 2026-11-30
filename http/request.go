// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Params is an interface for request parameters
type Params interface {
	GetURL() string
	GetReferer() string
}

// contextParams is the optional capability that lets a caller cancel an
// in-flight request (Ctrl+C during a download, a bounded search timeout).
// RequestParams implements it; older Params implementations simply don't.
type contextParams interface {
	GetContext() context.Context
}

// RequestParams is a struct for base request parameters
type RequestParams struct {
	URL     string
	Referer string
	Origin  string
	// Headers are extra headers sent with the request (e.g. a CSRF token
	// read off a previously fetched page)
	Headers map[string]string
	// SkipDefaultAccept, when set, omits the default long Accept header
	// request() otherwise adds (Accept-Language is still sent). Measured on
	// mycomic.com: its Cloudflare front passes requests that carry
	// Accept-Language but no Accept header (or a plainer one) far more often
	// than the image/avif Accept list - 17/20 vs 5-8/20 from the same IP - so
	// a site can opt into that profile where it buys a lower challenge rate.
	SkipDefaultAccept bool
	// Form, if set, is sent as an application/x-www-form-urlencoded POST
	// body instead of an empty one
	Form url.Values
	// Body is an optional url-encoded form body; when set, it's sent as
	// application/x-www-form-urlencoded (used by wp-admin/admin-ajax.php
	// style endpoints, i.e. utoon.us)
	Body string
	// Timeout bounds one request; zero keeps the client default.
	Timeout time.Duration
	// MaxRedirects caps the redirect chain; zero means the default (10).
	MaxRedirects int
	// ValidateRedirect, when set, is called for every redirect target after
	// the built-in host policy has accepted it, so a caller can add its own
	// restrictions (or, for a site that disables the built-in checks, opt out).
	ValidateRedirect func(*url.URL) error
	// AllowPrivateHosts authorizes loopback/RFC1918/link-local targets for
	// THIS request. It is a test/fixture override and the escape hatch for
	// explicitly-authorized profiles (a self-hosted reader on the LAN); it is
	// NOT a user-facing flag and production code must never set it from
	// untrusted input. Default false: a public page cannot aim a download at
	// 127.0.0.1 (D-01). The process-wide SetAllowPrivateHosts override is
	// OR-ed with it.
	AllowPrivateHosts bool
	// Context, when set, cancels the request (and its body read) as soon as it
	// is done. Nil means "inherit the process run context" (see
	// SetRunContext): a request issued without its own context still honours
	// Ctrl+C and the overall --timeout.
	Context context.Context
	// MaxBodyBytes, when > 0, overrides the default cap GetText applies to a
	// buffered HTML/JSON body (16 MiB).
	MaxBodyBytes int64
}

// defaultTimeout bounds a single HTTP exchange (headers + body) when neither
// the caller nor the run context asked for one. A server that accepts the
// connection and then trickles bytes forever would otherwise wedge a worker
// until the process is killed (P14 P0-1).
const defaultTimeout = 120 * time.Second

// runContext is the process-wide cancellation context installed by the CLI for
// the duration of a run. Every request that does not carry its own Context
// inherits it, which is what makes the pre-download phases (site identification,
// title, chapter list) cancellable without threading a context through all 50
// adapters (P14 P0-1).
var (
	runCtxMu sync.RWMutex
	runCtx   context.Context
)

// SetRunContext installs (or clears, with nil) the context inherited by
// requests that carry no Context of their own.
func SetRunContext(ctx context.Context) {
	runCtxMu.Lock()
	runCtx = ctx
	runCtxMu.Unlock()
}

// RunContext returns the installed run context, or context.Background().
func RunContext() context.Context {
	runCtxMu.RLock()
	defer runCtxMu.RUnlock()
	if runCtx == nil {
		return context.Background()
	}
	return runCtx
}

// GetURL returns the request URL
func (r RequestParams) GetURL() string {
	return r.URL
}

// GetReferer returns the request referer
func (r RequestParams) GetReferer() string {
	return r.Referer
}

// GetContext returns the cancellation context (always non-nil).
func (r RequestParams) GetContext() context.Context {
	if r.Context == nil {
		return context.Background()
	}
	return r.Context
}

// userAgent is sent with every request: some sites block Go's default
// "Go-http-client" user agent with a 403/500
const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"

// defaultMaxRedirects caps a redirect chain even when the caller did not ask
// for a limit: without a cap a malicious page can keep a worker bouncing
// forever.
const defaultMaxRedirects = 10

// request sends a request to the given URL
func request(t string, params Params) (body io.ReadCloser, err error) {
	rp, _ := params.(RequestParams)

	ctx := context.Background()
	if cp, ok := params.(contextParams); ok {
		ctx = cp.GetContext()
	}
	// An explicit Context always wins (page downloads derive theirs from the
	// run context); a nil one inherits the run context so that identification,
	// title and chapter-list fetches are cancelled by Ctrl+C too.
	if rp.Context == nil {
		ctx = RunContext()
	}

	// The first hop is validated exactly like a redirect target. page.URL and
	// image URLs come from site HTML/JSON, i.e. from a public page, so before
	// this check a public page could hand the downloader http://127.0.0.1/...
	// and have the bytes written into the CBZ (D-01).
	firstHop, err := url.Parse(params.GetURL())
	if err != nil {
		return nil, fmt.Errorf("invalid request URL %q: %w", params.GetURL(), err)
	}
	allowPrivate := effectiveAllowPrivate(rp.AllowPrivateHosts)
	if err := checkURL(ctx, firstHop, allowPrivate); err != nil {
		return nil, err
	}

	client := &http.Client{Transport: transportFor(allowPrivate)}
	if rp.Timeout > 0 {
		client.Timeout = rp.Timeout
	} else {
		// No caller timeout: bound the exchange anyway so a stalled server
		// cannot hold a worker forever (P14 P0-1).
		client.Timeout = defaultTimeout
	}

	maxRedirects := rp.MaxRedirects
	if maxRedirects <= 0 {
		maxRedirects = defaultMaxRedirects
	}
	validate := rp.ValidateRedirect
	// Always install the redirect hook: the host policy has to run for every
	// hop of the chain, not only when the caller opted into a validation
	// callback or a redirect cap.
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > maxRedirects {
			return fmt.Errorf("stopped after %d redirects", maxRedirects)
		}
		if err := checkURL(req.Context(), req.URL, allowPrivate); err != nil {
			return err
		}
		if validate != nil {
			return validate(req.URL)
		}
		return nil
	}

	var reqBody io.Reader
	if rp.Form != nil {
		reqBody = strings.NewReader(rp.Form.Encode())
	} else if rp.Body != "" {
		reqBody = strings.NewReader(rp.Body)
	}

	req, err := http.NewRequestWithContext(ctx, t, params.GetURL(), reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", sessionUserAgent(userAgent))
	if cookies := sessionCookies(req.URL.Hostname()); cookies != "" {
		req.Header.Set("Cookie", cookies)
	}
	// some WAFs (e.g. ddos-guard) reject requests missing these browser headers
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	if !rp.SkipDefaultAccept {
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	}
	if ref := params.GetReferer(); ref != "" {
		// browsers always send at least the root path in the referer; some
		// image cdns reject referers without it
		if u, err := url.Parse(ref); err == nil && u.Path == "" {
			ref += "/"
		}
		req.Header.Add("Referer", ref)
	}
	if rp.Origin != "" {
		req.Header.Set("Origin", rp.Origin)
	}
	if rp.Form != nil || rp.Body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range rp.Headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	// From here on the body belongs to this function until it is handed to the
	// caller: close it on every error path so the connection can be reused.
	defer func() {
		if err != nil {
			resp.Body.Close()
		}
	}()

	// harvest any session cookies the server sets (e.g. a PHPSESSID tied to
	// a CSRF token read off the page), so subsequent requests to the same
	// site stay authenticated without a manual cookie jar. Cookies are checked
	// against the host of the response itself (the final hop after redirects),
	// never against the original request: a Domain the final host does not own
	// is dropped (D-10).
	finalURL := req.URL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL
	}
	storeResponseCookies(finalURL.Hostname(), resp.Cookies())

	if resp.StatusCode != http.StatusOK {
		err = &HTTPStatusError{
			Code:        resp.StatusCode,
			URL:         finalURL.String(),
			ContentType: resp.Header.Get("Content-Type"),
		}
		return nil, err
	}

	body = newResponseBody(resp)
	return body, nil
}
