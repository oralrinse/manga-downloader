// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"errors"
	"io"
)

// ErrBodyTooLarge is returned by GetBytes when the response exceeds the
// caller-provided byte limit.
var ErrBodyTooLarge = errors.New("response body exceeds limit")

// GetBytes performs a GET and returns the body, refusing to buffer more than
// maxBytes. It reuses the shared session (cookies, user agent, proxy) through
// request(), so callers get the same network behaviour as the downloader while
// still being able to bound time, redirects and memory.
func GetBytes(params RequestParams, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = 1 << 20
	}
	body, err := request("GET", params)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	data, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrBodyTooLarge
	}
	return data, nil
}

// PostBytes is the POST counterpart of GetBytes.
func PostBytes(params RequestParams, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = 1 << 20
	}
	body, err := request("POST", params)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	data, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrBodyTooLarge
	}
	return data, nil
}
