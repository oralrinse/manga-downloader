// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// TestFetchChapterRespectsPageConcurrencyCap pins -C: the page semaphore must
// bound how many image requests are in flight at once. The regression it guards
// is P14 P1-5, where a failing page released the chapter slot while other page
// requests were still running, so the effective cap could reach 2x.
func TestFetchChapterRespectsPageConcurrencyCap(t *testing.T) {
	pngData := testPNG(t)
	const want = 3
	var inFlight, peak int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := atomic.AddInt32(&inFlight, 1)
		defer atomic.AddInt32(&inFlight, -1)
		for {
			old := atomic.LoadInt32(&peak)
			if cur <= old || atomic.CompareAndSwapInt32(&peak, old, cur) {
				break
			}
		}
		time.Sleep(40 * time.Millisecond)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	site.Settings.MaxConcurrency.Pages = want

	urls := make([]string, 9)
	for i := range urls {
		urls[i] = fmt.Sprintf("%s/page-%d", server.URL, i)
	}
	ch := pageChapter(urls...)

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err != nil {
		t.Fatalf("chapter failed: %v", err)
	}
	if len(files) != len(urls) {
		t.Fatalf("downloaded %d of %d pages", len(files), len(urls))
	}
	if got := atomic.LoadInt32(&peak); got > want {
		t.Fatalf("peak concurrent page requests = %d, want <= %d", got, want)
	}
	if got := atomic.LoadInt32(&peak); got < 2 {
		t.Fatalf("peak concurrency = %d; the test never exercised parallelism", got)
	}
}
