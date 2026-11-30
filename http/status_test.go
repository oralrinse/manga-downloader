// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestStatusRetryable pins the retry decision truth-core relies on to stop
// retrying a 404 three times (D-21).
func TestStatusRetryable(t *testing.T) {
	cases := []struct {
		code int
		want bool
	}{
		{400, false},
		{403, false},
		{404, false},
		{410, false},
		{408, true},
		{429, true},
		{500, true},
		{502, true},
		{503, true},
		{599, true},
		{200, false},
		{301, false},
	}
	for _, c := range cases {
		err := &HTTPStatusError{Code: c.code, URL: "https://example.test/page"}
		if got := err.Retryable(); got != c.want {
			t.Errorf("HTTPStatusError{%d}.Retryable() = %v, want %v", c.code, got, c.want)
		}
		msg := err.Error()
		if !strings.Contains(msg, "https://example.test/page") {
			t.Errorf("Error() = %q, want it to include the URL", msg)
		}
	}
}

// TestStatusErrorIsTyped checks that a non-200 response surfaces as
// *HTTPStatusError (not a bare fmt.Errorf), with the status code, final URL
// and the body already closed.
func TestStatusErrorIsTyped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("fine"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("<html>not found</html>"))
	}))
	defer srv.Close()

	body, err := Get(RequestParams{URL: srv.URL + "/ok", AllowPrivateHosts: true, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("200 must not produce an error, got %v", err)
	}
	if body == nil {
		t.Fatal("200 must produce a body")
	}
	body.Close()

	_, err = Get(RequestParams{URL: srv.URL + "/missing", AllowPrivateHosts: true, Timeout: 2 * time.Second})
	if err == nil {
		t.Fatal("404 must produce an error")
	}
	var statusErr *HTTPStatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("error is %T, want *HTTPStatusError: %v", err, err)
	}
	if statusErr.Code != http.StatusNotFound {
		t.Errorf("Code = %d, want 404", statusErr.Code)
	}
	if statusErr.URL != srv.URL+"/missing" {
		t.Errorf("URL = %q, want %q", statusErr.URL, srv.URL+"/missing")
	}
	if statusErr.Retryable() {
		t.Error("404 must not be retryable")
	}
	if !strings.Contains(statusErr.ContentType, "text/html") {
		t.Errorf("ContentType = %q, want text/html", statusErr.ContentType)
	}
}

// TestStatus429Retryable proves a transient status is reported as retryable
// while the body is still discarded.
func TestStatus429Retryable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	_, err := Get(RequestParams{URL: srv.URL, AllowPrivateHosts: true, Timeout: 2 * time.Second})
	var statusErr *HTTPStatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("want *HTTPStatusError, got %v", err)
	}
	if statusErr.Code != http.StatusTooManyRequests || !statusErr.Retryable() {
		t.Fatalf("429 must be retryable, got code %d retryable %v", statusErr.Code, statusErr.Retryable())
	}
}
