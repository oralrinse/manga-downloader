// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
)

// fakeSite satisfies grabber.Site with a fixed set of behaviours; only the
// methods FetchChapterContext actually calls are meaningful.
type fakeSite struct {
	*grabber.Grabber
}

func (f *fakeSite) Test() (bool, error)                           { return true, nil }
func (f *fakeSite) FetchChapters() (grabber.Filterables, []error) { return nil, nil }
func (f *fakeSite) FetchChapter(grabber.Filterable) (*grabber.Chapter, error) {
	return nil, nil
}
func (f *fakeSite) FetchTitle() (string, error) { return "fixture", nil }

// AllowPrivateHosts authorizes the loopback httptest fixture servers. It is the
// same opt-in a real self-hosted profile can provide; it is never set for a
// public site.
func (f *fakeSite) AllowPrivateHosts() bool { return true }

// ValidateRedirect is the fixture's own hop policy, like the one a generic
// profile adapter supplies: loopback targets are allowed (the httptest
// servers), every other private address is rejected even though this fixture
// opted into private first hops.
func (f *fakeSite) ValidateRedirect(target *url.URL) error {
	if ip := net.ParseIP(target.Hostname()); ip != nil && !ip.IsLoopback() {
		return fmt.Errorf("blocked address %s: fixture only allows loopback redirects", target.Hostname())
	}
	return nil
}

func (f *fakeSite) MaxRedirects() int { return 5 }

func newFakeSite(t *testing.T, base string) *fakeSite {
	t.Helper()
	return &fakeSite{&grabber.Grabber{
		URL: base,
		Settings: &grabber.Settings{
			MaxConcurrency: grabber.MaxConcurrency{Pages: 2},
		},
	}}
}

func pageChapter(pages ...string) *grabber.Chapter {
	ch := &grabber.Chapter{Title: "Chapter 1", Number: 1}
	for i, u := range pages {
		ch.Pages = append(ch.Pages, grabber.Page{Number: int64(i + 1), URL: u})
	}
	return ch
}

func TestFetchChapterContextDownloadsAllPages(t *testing.T) {
	pngData := testPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/a", server.URL+"/b", server.URL+"/c")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 3 {
		t.Fatalf("expected 3 files, got %d", len(files))
	}
	for i, f := range files {
		if !bytes.Equal(f.Data, pngData) {
			t.Errorf("file %d: data is not the served PNG", i)
		}
		if f.Page != uint(i+1) {
			t.Errorf("file %d: expected page %d, got %d", i, i+1, f.Page)
		}
	}
}

// TestFetchChapterContextRejects200HTMLPage is the T1 gate at the chapter
// level: a challenge page served with 200 OK must fail the chapter instead of
// producing files that the packer would archive.
func TestFetchChapterContextRejects200HTMLPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(htmlChallengePage))
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/page-1", server.URL+"/page-2")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatalf("expected the HTML pages to be rejected, got %d files", len(files))
	}
	if files != nil {
		t.Fatalf("expected no files, got %d", len(files))
	}
	if !strings.Contains(err.Error(), "html page instead of image") {
		t.Fatalf("error = %v, want the html classification", err)
	}
}

// TestFetchChapterContextCancelsMidFlight is the A27 regression at the
// download layer: a cancellation must return an error instead of a short but
// "successful" page list that the packer would then happily archive.
func TestFetchChapterContextCancelsMidFlight(t *testing.T) {
	pngData := testPNG(t)
	release := make(chan struct{})
	var started int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&started, 1) == 1 {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngData)
			return
		}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	defer close(release)

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/slow1", server.URL+"/slow2", server.URL+"/slow3")

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	start := time.Now()
	files, err := FetchChapterContext(ctx, site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatal("expected a cancellation error, got a successful download")
	}
	if files != nil {
		t.Fatalf("expected no files on cancellation, got %d", len(files))
	}
	if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Fatalf("expected a context error, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("cancellation took %s; it should abort in-flight requests", elapsed)
	}
}

// TestFetchChapterContextCancelMidDownload cancels after the first page has
// completed and checks that no partial file list reaches the caller.
func TestFetchChapterContextCancelMidDownload(t *testing.T) {
	pngData := testPNG(t)
	firstCompleted := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/page-1" {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngData)
			return
		}
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/page-1", server.URL+"/page-2")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type result struct {
		files []*File
		err   error
	}
	done := make(chan result, 1)
	go func() {
		files, err := FetchChapterContext(ctx, site, ch, func(_ int, _ int, err error) {
			if err == nil {
				select {
				case firstCompleted <- struct{}{}:
				default:
				}
			}
		})
		done <- result{files, err}
	}()

	select {
	case <-firstCompleted:
	case <-time.After(3 * time.Second):
		t.Fatal("the first page never completed")
	}
	cancel()

	select {
	case got := <-done:
		if !errors.Is(got.err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", got.err)
		}
		if got.files != nil {
			t.Fatalf("cancellation returned %d files, want none", len(got.files))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("FetchChapterContext did not return after cancellation")
	}
}

func TestFetchChapterContextFailsOnPageError(t *testing.T) {
	pngData := testPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/good", server.URL+"/bad")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatal("expected an error for the failing page")
	}
	if files != nil {
		t.Fatalf("expected no partial result, got %d files", len(files))
	}
}

// TestFetchChapterContextRejectsLargeHTMLPage is the adversarial counterpart
// of the size floor: a 4 KB challenge page is far above minImageBytes, so it
// can only be rejected by content classification, not by the size heuristic.
func TestFetchChapterContextRejectsLargeHTMLPage(t *testing.T) {
	body := "<!DOCTYPE html><html><head><title>Just a moment...</title></head><body>" +
		strings.Repeat("<p>Checking your browser before accessing the site. Enable JavaScript and cookies to continue.</p>", 50) +
		"</body></html>"
	if len(body) < 4096 {
		t.Fatalf("test fixture is only %d bytes", len(body))
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	files, err := FetchChapterContext(context.Background(), site, pageChapter(server.URL+"/page"), func(int, int, error) {})
	if err == nil {
		t.Fatalf("a %d-byte HTML page produced %d files", len(body), len(files))
	}
	if !strings.Contains(err.Error(), "html page instead of image") {
		t.Fatalf("error = %v, want the html classification", err)
	}
}

// TestFetchChapterContextResolvesRelativePageURL: adapters built from HTML emit
// relative srcs; they must be resolved against the site base, not handed to the
// HTTP layer as a schemeless URL.
func TestFetchChapterContextResolvesRelativePageURL(t *testing.T) {
	pngData := testPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chapters/1/page-1.png" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	files, err := FetchChapterContext(context.Background(), site, pageChapter("/chapters/1/page-1.png"), func(int, int, error) {})
	if err != nil {
		t.Fatalf("relative page URL was not resolved: %v", err)
	}
	if len(files) != 1 || !bytes.Equal(files[0].Data, pngData) {
		t.Fatalf("unexpected result: %+v", files)
	}
}

// TestFetchChapterRejectsPrivateRedirect is the native-adapter redirect
// regression: image redirects used to be followed without any hop policy.
func TestFetchChapterRejectsPrivateRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://10.255.255.1/image.png", http.StatusFound)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL + "/page")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatal("expected the private redirect to be rejected")
	}
	if files != nil {
		t.Fatalf("expected no files, got %d", len(files))
	}
	if !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("expected a blocked-address error, got %v", err)
	}
}

// TestFetchChapterAllowsLoopbackRedirect keeps local fixtures working: a
// loopback origin may redirect to another loopback server (CDN mirrors do the
// same thing on public hosts).
func TestFetchChapterAllowsLoopbackRedirect(t *testing.T) {
	pngData := testPNG(t)
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer target.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/cdn/image.png", http.StatusFound)
	}))
	defer origin.Close()

	site := newFakeSite(t, origin.URL)
	ch := pageChapter(origin.URL + "/page")

	files, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 || !bytes.Equal(files[0].Data, pngData) {
		t.Fatalf("unexpected result: %+v", files)
	}
}
