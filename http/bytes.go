// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"fmt"
	"io"
)

// GetBytes performs a GET and returns the body, refusing to buffer more than
// maxBytes. It reuses the shared session (cookies, user agent, proxy) through
// request(), so callers get the same network behaviour as the downloader while
// still being able to bound time, redirects and memory.
func GetBytes(params RequestParams, maxBytes int64) ([]byte, error) {
	return readBounded("GET", params, maxBytes)
}

// PostBytes is the POST counterpart of GetBytes.
func PostBytes(params RequestParams, maxBytes int64) ([]byte, error) {
	return readBounded("POST", params, maxBytes)
}

// readBounded is the shared implementation of GetBytes/PostBytes: one request,
// one bounded read, and an error that names the URL when the read fails. A
// read error must never be dropped: the caller would parse a truncated body as
// a complete response (P14 P0-2).
func readBounded(method string, params RequestParams, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = 1 << 20
	}
	body, err := request(method, params)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	data, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("reading response body for %s: %w", shortURL(params.URL), err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%w for %s (%d bytes, limit %d)", ErrBodyTooLarge, shortURL(params.URL), len(data), maxBytes)
	}
	return data, nil
}
