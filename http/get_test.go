// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestGetTextRejectsOversizedBody is the P0-2 cap: an endless HTML stream must
// fail instead of being buffered until the process runs out of memory.
func TestGetTextRejectsOversizedBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		// Write more than the limit without lying about the length, so only the
		// byte counter can stop it.
		chunk := strings.Repeat("a", 64<<10)
		for i := 0; i < 40; i++ {
			if _, err := w.Write([]byte(chunk)); err != nil {
				return
			}
		}
	}))
	defer server.Close()

	_, err := GetText(RequestParams{
		URL:               server.URL,
		AllowPrivateHosts: true,
		MaxBodyBytes:      128 << 10,
		Timeout:           5 * time.Second,
	})
	if !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("error = %v, want ErrBodyTooLarge", err)
	}
}

// TestGetTextDetectsTruncatedBody is the silent-truncation regression: the
// server announces 64 KiB, writes a few bytes and drops the connection. The
// read error must surface instead of a shorter document that parses fine.
func TestGetTextDetectsTruncatedBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Length", "65536")
		_, _ = w.Write([]byte("<html><body>chapter list cut in half"))
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("fixture server does not support hijacking")
			return
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			t.Errorf("hijack: %v", err)
			return
		}
		_ = conn.Close()
	}))
	defer server.Close()

	_, err := GetText(RequestParams{
		URL:               server.URL + "/series?token=secret",
		AllowPrivateHosts: true,
		Timeout:           5 * time.Second,
	})
	if err == nil {
		t.Fatal("a truncated body was returned as a complete response")
	}
	if errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("error = %v, want a read error, not a size error", err)
	}
	if !strings.Contains(err.Error(), "reading response body") {
		t.Fatalf("error = %v, want it to name the read stage", err)
	}
	// The message must not leak a query string into a log.
	if strings.Contains(err.Error(), "secret") {
		t.Fatalf("error leaks the query string: %v", err)
	}
}

// TestGetTextHonoursRunContext makes the process-wide run context (set by
// cmd/root.go so Ctrl+C reaches every request) authoritative when a caller does
// not pass its own context.
func TestGetTextHonoursRunContext(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	defer close(release)

	ctx, cancel := context.WithCancel(context.Background())
	SetRunContext(ctx)
	t.Cleanup(func() { SetRunContext(nil) })

	errCh := make(chan error, 1)
	go func() {
		_, err := GetText(RequestParams{
			URL:               server.URL,
			AllowPrivateHosts: true,
			Timeout:           10 * time.Second,
		})
		errCh <- err
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("cancellation produced a successful response")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("GetText ignored the run context cancellation")
	}
}
