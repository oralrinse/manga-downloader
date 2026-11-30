// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import "fmt"

// HTTPStatusError is returned when a response has a status other than 200.
// It is a typed error so callers can decide whether retrying makes sense
// instead of retrying every failure blindly (D-21: a 404 used to be
// downloaded three times).
type HTTPStatusError struct {
	Code int
	URL  string
	// ContentType is the response Content-Type, kept for diagnostics (some
	// sites answer a Soft 404 HTML page with 200, or an error page with 403).
	ContentType string
}

// Error implements error.
func (e *HTTPStatusError) Error() string {
	if e.ContentType != "" {
		return fmt.Sprintf("received %d response code from %s (content-type %q)", e.Code, e.URL, e.ContentType)
	}
	return fmt.Sprintf("received %d response code from %s", e.Code, e.URL)
}

// Retryable reports whether the same request may be retried. Client errors are
// permanent (the page is gone, the site said 403) except 408 Request Timeout and
// 429 Too Many Requests, which are transient by definition; every 5xx and any
// other non-2xx (e.g. a 3xx that was not followed) is worth one more attempt.
func (e *HTTPStatusError) Retryable() bool {
	switch {
	case e.Code == 408 || e.Code == 429:
		return true
	case e.Code >= 500:
		return true
	case e.Code >= 400 && e.Code < 500:
		return false
	default:
		// 1xx/2xx-other/3xx: not a server-side transient condition; don't spin.
		return false
	}
}
