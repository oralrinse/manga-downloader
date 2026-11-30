// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// waitForNoRequests polls the in-flight counter: the client-side goroutines are
// joined by FetchChapterContext, but the fixture server notices the closed
// connection asynchronously, so a short grace period is expected and a request
// that survives the whole 5s/10s handler timer is the actual leak.
func waitForNoRequests(t *testing.T, counter *int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if got := atomic.LoadInt32(counter); got == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d page request(s) still running after FetchChapterContext returned", atomic.LoadInt32(counter))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestFetchChapterCancelsSiblingsOnPageError is the P14 P1-5 regression: when
// one page fails, the page requests already in flight must be cancelled and
// FetchChapterContext must not return until every page goroutine has exited.
// Before the fix the first error closed the concurrency guard and returned while
// up to Pages-1 requests were still running, so -c stopped bounding the load and
// a cancelled run kept hitting the site.
func TestFetchChapterCancelsSiblingsOnPageError(t *testing.T) {
	pngData := testPNG(t)
	var inFlight, cancelled int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		atomic.AddInt32(&inFlight, 1)
		defer atomic.AddInt32(&inFlight, -1)
		select {
		case <-r.Context().Done():
			atomic.AddInt32(&cancelled, 1)
		case <-time.After(10 * time.Second):
			// A sibling that was not cancelled would answer late and keep the
			// test honest about the leak.
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngData)
		}
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	// Pages concurrency is 2 (newFakeSite): /bad fails immediately while the
	// rest of the pages are queued or hanging.
	ch := pageChapter(server.URL+"/bad", server.URL+"/slow1", server.URL+"/slow2", server.URL+"/slow3")

	start := time.Now()
	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatal("expected the failing page to fail the chapter")
	}
	if files != nil {
		t.Fatalf("expected no partial result, got %d files", len(files))
	}
	if elapsed := time.Since(start); elapsed > 4*time.Second {
		t.Fatalf("chapter took %s to fail; sibling requests were not cancelled", elapsed)
	}
	waitForNoRequests(t, &inFlight)
	if got := atomic.LoadInt32(&cancelled); got == 0 {
		t.Fatal("no in-flight page request observed the cancellation")
	}
}

// TestFetchChapterWaitsForAllPageGoroutines pins the second half of P1-5: the
// function must only return once its page goroutines are gone, because the
// caller frees the chapter concurrency slot as soon as it returns.
func TestFetchChapterWaitsForAllPageGoroutines(t *testing.T) {
	var running int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&running, 1)
		defer atomic.AddInt32(&running, -1)
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/p1", server.URL+"/p2")

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(150 * time.Millisecond)
		cancel()
	}()

	files, err := FetchChapterContext(ctx, site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatalf("cancellation produced %d files", len(files))
	}
	waitForNoRequests(t, &running)
}
