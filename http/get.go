// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
)

const (
	// maxTextBytes bounds a buffered HTML/JSON response. Real series and
	// reader pages are tens to a few hundred kilobytes; 16 MiB leaves room for
	// a large reader page (a webtoon chapter list embedded in the HTML) while
	// still refusing an endless stream.
	maxTextBytes = 16 << 20

	// textErrorHead is how much of the URL an error message keeps.
	textErrorHead = 200
)

// ErrBodyTooLarge is returned when a body exceeds the configured limit.
var ErrBodyTooLarge = errors.New("response body exceeds limit")

// Get is a helper method for obtaining online files via GET call
func Get(params Params) (body io.ReadCloser, err error) {
	return request("GET", params)
}

// GetText is a helper method for obtaining online files as string via GET call.
//
// The body is read with a hard size cap and every read error is returned: a
// response cut short by a reset connection used to be parsed as a complete
// (shorter) HTML document, which silently truncated chapter lists (P14 P0-2).
func GetText(params Params) (text string, err error) {
	// A renderer, when one is installed for this URL, replaces the plain HTTP
	// fetch entirely: that is the whole point of it (a fingerprint-filtered or
	// JavaScript-only page never answers this client usefully).
	if _, ok := rendererFor(params.GetURL()); ok {
		allowPrivate := false
		if rp, isRP := params.(RequestParams); isRP {
			allowPrivate = rp.AllowPrivateHosts
		}
		html, renderErr := render(params.GetURL(), allowPrivate)
		if renderErr != nil {
			return "", fmt.Errorf("rendering %s: %w", shortURL(params.GetURL()), renderErr)
		}
		return html, nil
	}

	body, err := Get(params)
	if err != nil {
		return "", err
	}
	defer body.Close()

	limit := int64(maxTextBytes)
	if rp, ok := params.(RequestParams); ok && rp.MaxBodyBytes > 0 {
		limit = rp.MaxBodyBytes
	}

	buff := new(bytes.Buffer)
	n, copyErr := io.Copy(buff, io.LimitReader(body, limit+1))
	if copyErr != nil {
		return "", fmt.Errorf("reading response body for %s: %w", shortURL(params.GetURL()), copyErr)
	}
	if n > limit {
		return "", fmt.Errorf("%w for %s (%d bytes, limit %d)", ErrBodyTooLarge, shortURL(params.GetURL()), n, limit)
	}

	return buff.String(), nil
}

// shortURL reduces a URL to scheme://host/path for error messages, so query
// strings carrying tokens never reach a log. Long paths are truncated.
func shortURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		if len(raw) > textErrorHead {
			return raw[:textErrorHead] + "..."
		}
		return raw
	}
	s := u.Scheme + "://" + u.Host + u.Path
	if len(s) > textErrorHead {
		s = s[:textErrorHead] + "..."
	}
	return s
}
