// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// countingServer answers every request with body and counts hits.
func countingServer(t *testing.T, body string, hits *int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(hits, 1)
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestGetTextUsesRendererForMatchingPrefix is the whole point of the hook: a
// listed URL never touches the plain HTTP client.
func TestGetTextUsesRendererForMatchingPrefix(t *testing.T) {
	var hits int32
	srv := countingServer(t, "<html>plain</html>", &hits)

	var rendered atomic.Int32
	SetRenderer(func(ctx context.Context, rawURL string) (string, error) {
		rendered.Add(1)
		return "<html><body>rendered " + rawURL + "</body></html>", nil
	}, []string{srv.URL + "/series/"})
	t.Cleanup(ClearRenderer)

	text, err := GetText(RequestParams{
		URL:               srv.URL + "/series/1",
		AllowPrivateHosts: true,
		Timeout:           5 * time.Second,
	})
	if err != nil {
		t.Fatalf("GetText: %v", err)
	}
	if !strings.Contains(text, "rendered") {
		t.Fatalf("text = %q, want the rendered document", text)
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("plain HTTP client was used %d times, want 0", got)
	}
	if rendered.Load() != 1 {
		t.Fatalf("renderer called %d times, want 1", rendered.Load())
	}
}

// TestGetTextKeepsPlainHTTPForOtherURLs protects JSON APIs that share a host
// with a rendered page.
func TestGetTextKeepsPlainHTTPForOtherURLs(t *testing.T) {
	var hits int32
	srv := countingServer(t, `{"ok":true}`, &hits)

	var rendered atomic.Int32
	SetRenderer(func(ctx context.Context, rawURL string) (string, error) {
		rendered.Add(1)
		return "<html></html>", nil
	}, []string{"https://elsewhere.example/series/"})
	t.Cleanup(ClearRenderer)

	text, err := GetText(RequestParams{
		URL:               srv.URL + "/api/chapters",
		AllowPrivateHosts: true,
		Timeout:           5 * time.Second,
	})
	if err != nil {
		t.Fatalf("GetText: %v", err)
	}
	if text != `{"ok":true}` {
		t.Fatalf("text = %q, want the plain body", text)
	}
	if rendered.Load() != 0 {
		t.Fatalf("renderer was called %d times, want 0", rendered.Load())
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("plain hits = %d, want 1", hits)
	}
}

// TestGetTextPropagatesRendererErrors keeps a dead daemon loud instead of
// silently falling back to the client that is being filtered.
func TestGetTextPropagatesRendererErrors(t *testing.T) {
	srv := countingServer(t, "<html>plain</html>", new(int32))

	SetRenderer(func(ctx context.Context, rawURL string) (string, error) {
		return "", errors.New("BAC is not reachable")
	}, []string{srv.URL + "/"})
	t.Cleanup(ClearRenderer)

	_, err := GetText(RequestParams{
		URL:               srv.URL + "/series/1",
		AllowPrivateHosts: true,
		Timeout:           5 * time.Second,
	})
	if err == nil || !strings.Contains(err.Error(), "rendering") || !strings.Contains(err.Error(), "BAC is not reachable") {
		t.Fatalf("error = %v, want a rendering error naming the cause", err)
	}
}

// TestGetTextRefusesPrivateRenderTarget: the renderer is a second network
// stack, so it must not become a way around the egress policy.
func TestGetTextRefusesPrivateRenderTarget(t *testing.T) {
	SetAllowPrivateHosts(false)
	t.Cleanup(func() { SetAllowPrivateHosts(false) })

	var rendered atomic.Int32
	SetRenderer(func(ctx context.Context, rawURL string) (string, error) {
		rendered.Add(1)
		return "<html></html>", nil
	}, []string{"http://127.0.0.1:9/"})
	t.Cleanup(ClearRenderer)

	_, err := GetText(RequestParams{URL: "http://127.0.0.1:9/series/1", Timeout: 5 * time.Second})
	if err == nil {
		t.Fatal("expected the private target to be refused")
	}
	if rendered.Load() != 0 {
		t.Fatalf("renderer was called for a refused target")
	}
}

// TestRendererConfiguredReflectsState covers the helper the CLI uses to report
// whether rendering is armed.
func TestRendererConfiguredReflectsState(t *testing.T) {
	ClearRenderer()
	if RendererConfigured() {
		t.Fatal("renderer should start unconfigured")
	}
	SetRenderer(func(ctx context.Context, rawURL string) (string, error) { return "<html></html>", nil }, []string{"https://example.com/"})
	if !RendererConfigured() {
		t.Fatal("renderer should be configured")
	}
	SetRenderer(func(ctx context.Context, rawURL string) (string, error) { return "<html></html>", nil }, nil)
	if RendererConfigured() {
		t.Fatal("a renderer without prefixes must not intercept anything")
	}
	ClearRenderer()
	if RendererConfigured() {
		t.Fatal("ClearRenderer left it configured")
	}
}

// TestGetBytesUsesRendererForMatchingPrefix extends the hook to the byte
// helpers: the declarative profile families fetch HTML through GetBytes, so a
// renderer that only covered GetText left every profile page on the filtered
// client.
func TestGetBytesUsesRendererForMatchingPrefix(t *testing.T) {
	var hits int32
	srv := countingServer(t, "<html>challenge</html>", &hits)

	SetRenderer(func(ctx context.Context, rawURL string) (string, error) {
		return "<html><body>rendered " + rawURL + "</body></html>", nil
	}, []string{srv.URL + "/manga/"})
	t.Cleanup(ClearRenderer)

	data, err := GetBytes(RequestParams{
		URL:               srv.URL + "/manga/kingdom/",
		AllowPrivateHosts: true,
		Timeout:           5 * time.Second,
	}, 1<<20)
	if err != nil {
		t.Fatalf("GetBytes: %v", err)
	}
	if !strings.Contains(string(data), "rendered") {
		t.Fatalf("data = %q, want the rendered document", data)
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("plain HTTP client was used %d times, want 0", got)
	}
}

// TestPostBytesKeepsTheWire: a rendered POST would not be a POST, so POSTs must
// always go out through the client even when the prefix matches.
func TestPostBytesKeepsTheWire(t *testing.T) {
	var hits int32
	srv := countingServer(t, `{"ok":true}`, &hits)

	var rendered atomic.Int32
	SetRenderer(func(ctx context.Context, rawURL string) (string, error) {
		rendered.Add(1)
		return "<html></html>", nil
	}, []string{srv.URL + "/ajax/"})
	t.Cleanup(ClearRenderer)

	data, err := PostBytes(RequestParams{
		URL:               srv.URL + "/ajax/chapters",
		AllowPrivateHosts: true,
		Timeout:           5 * time.Second,
	}, 1<<20)
	if err != nil {
		t.Fatalf("PostBytes: %v", err)
	}
	if string(data) != `{"ok":true}` {
		t.Fatalf("data = %q, want the plain body", data)
	}
	if rendered.Load() != 0 {
		t.Fatalf("renderer was called %d times for a POST, want 0", rendered.Load())
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("plain POST hits = %d, want 1", got)
	}
}
