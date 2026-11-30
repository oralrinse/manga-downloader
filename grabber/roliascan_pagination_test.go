package grabber

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

// roliascanPager serves a chapters feed driven by a callback: it receives the
// request offset and returns the raw JSON body. The callback keeps each test's
// pagination shape explicit instead of hiding it behind fixtures.
func roliascanPager(t *testing.T, body func(offset int) string) (*httptest.Server, *int32) {
	t.Helper()

	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if r.URL.Path != "/auth/manga-chapters" {
			http.NotFound(w, r)
			return
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body(offset)))
	}))
	t.Cleanup(server.Close)

	return server, &requests
}

func newPagerRoliascan(server *httptest.Server) *Roliascan {
	site := &Roliascan{Grabber: &Grabber{URL: server.URL + "/manga/some-title/", Settings: &Settings{}}}
	site.mangaId = "10724"

	return site
}

// TestRoliascanFetchChaptersRejectsEmptyPageThatClaimsMore covers the
// contract-violation branch: an empty page that still sets has_more.
func TestRoliascanFetchChaptersRejectsEmptyPageThatClaimsMore(t *testing.T) {
	server, requests := roliascanPager(t, func(offset int) string {
		return `{"success":true,"has_more":true,"total":0,"chapters":[]}`
	})

	chapters, errs := newPagerRoliascan(server).FetchChapters()
	if len(errs) == 0 {
		t.Fatalf("FetchChapters() returned %d chapters and no error, want an error", len(chapters))
	}
	if chapters != nil {
		t.Errorf("FetchChapters() returned chapters alongside the error, want none")
	}
	msg := errs[0].Error()
	for _, want := range []string{"0 chapters", "has_more"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error = %q, want it to mention %q", msg, want)
		}
	}
	if got := atomic.LoadInt32(requests); got != 1 {
		t.Errorf("made %d requests, want 1 (the empty page is already a violation)", got)
	}
}

// TestRoliascanFetchChaptersStopsWhenDeclaredTotalIsReached covers a stale
// has_more flag: once the advertised total has been returned, stop paging.
func TestRoliascanFetchChaptersStopsWhenDeclaredTotalIsReached(t *testing.T) {
	server, requests := roliascanPager(t, func(offset int) string {
		switch offset {
		case 0:
			return `{"success":true,"has_more":true,"total":3,"chapters":[
				{"id":"c3","chapter":"3","title":"Three","chapter_type":"media","language":"en","url":"p3"},
				{"id":"c2","chapter":"2","title":"Two","chapter_type":"media","language":"en","url":"p2"}]}`
		default:
			return `{"success":true,"has_more":true,"total":3,"chapters":[
				{"id":"c1","chapter":"1","title":"N/A","chapter_type":"media","language":"en","url":"p1"}]}`
		}
	})

	chapters, errs := newPagerRoliascan(server).FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters() returned errors: %v", errs)
	}
	if len(chapters) != 3 {
		t.Fatalf("got %d chapters, want 3", len(chapters))
	}
	if got := atomic.LoadInt32(requests); got != 2 {
		t.Errorf("made %d requests, want 2 (total reached on the second page)", got)
	}
}

// TestRoliascanFetchChaptersHitsHardPageCap covers the last-resort bound: a
// server whose pages keep changing (so the replay detector cannot fire) and
// never clears has_more, with no declared total.
func TestRoliascanFetchChaptersHitsHardPageCap(t *testing.T) {
	server, requests := roliascanPager(t, func(offset int) string {
		// Unique body per page so the identical-page detector stays quiet.
		return fmt.Sprintf(`{"success":true,"has_more":true,"total":0,"chapters":[
			{"id":"c-%d","chapter":"%d","title":"Changing","chapter_type":"media","language":"en","url":"p%d"}]}`, offset, offset, offset)
	})

	_, errs := newPagerRoliascan(server).FetchChapters()
	if len(errs) == 0 {
		t.Fatal("FetchChapters() with an endless changing feed returned no error")
	}
	if msg := errs[0].Error(); !strings.Contains(msg, "exceeded") {
		t.Errorf("error = %q, want it to mention the page bound", msg)
	}
	if got := atomic.LoadInt32(requests); got != maxRoliascanPages {
		t.Errorf("made %d requests, want exactly the bound %d", got, maxRoliascanPages)
	}
}
