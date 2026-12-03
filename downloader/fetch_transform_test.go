// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/elboletaire/manga-downloader/grabber"
	mangahttp "github.com/elboletaire/manga-downloader/http"
)

// TestFetchChapterRejectsDeclaredPageCountMismatch covers the P25 finding that
// an adapter can know the real page count but hand over fewer page URLs. The
// downloader used to download what it was given and report success, so the
// chapter was archived short with no error anywhere.
func TestFetchChapterRejectsDeclaredPageCountMismatch(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(testPNG(t))
	}))
	defer srv.Close()

	site := newFakeSite(t, srv.URL)
	ch := pageChapter(srv.URL+"/001", srv.URL+"/002")
	ch.PagesCount = 3 // the reader declared three pages

	_, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatal("a chapter that declares 3 pages but lists 2 was downloaded as complete")
	}
	if !strings.Contains(err.Error(), "declares 3 pages but listed 2 page URLs") {
		t.Fatalf("error = %q, want the declared/listed mismatch", err.Error())
	}
	if got := atomic.LoadInt32(&requests); got != 0 {
		t.Fatalf("made %d page requests despite the mismatch, want 0", got)
	}
}

// TestFetchChapterFailsWhenTransformYieldsEmptyPage proves the error semantics:
// a page whose transform returns no bytes must fail the chapter, not produce a
// "successful" download with an empty page in it.
func TestFetchChapterFailsWhenTransformYieldsEmptyPage(t *testing.T) {
	withFastRetryDelay(t)
	srv := imageServer(t, testPNG(t))
	site := newFakeSite(t, srv.URL)

	ch := &grabber.Chapter{Title: "Chapter 1", Number: 1, PagesCount: 1}
	ch.Pages = []grabber.Page{{
		Number: 1,
		URL:    srv.URL + "/001",
		Transform: func([]byte) ([]byte, error) {
			return nil, nil
		},
	}}

	_, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {})
	if err == nil {
		t.Fatal("a chapter whose page transform returned no bytes was reported as downloaded")
	}
	if !strings.Contains(err.Error(), "empty body") {
		t.Fatalf("error = %q, want it to name the empty transformed body", err.Error())
	}
}

// TestFetchFile_RejectsTransformProducingEmptyBody also pins that the empty
// transform output is a permanent failure: retrying a deterministic transform
// only delays the error.
func TestFetchFile_RejectsTransformProducingEmptyBody(t *testing.T) {
	withFastRetryDelay(t)
	srv := imageServer(t, testPNG(t))

	var transforms int32
	_, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 2, func([]byte) ([]byte, error) {
		atomic.AddInt32(&transforms, 1)
		return []byte{}, nil
	})
	if err == nil || !strings.Contains(err.Error(), "page transform produced an empty body") {
		t.Fatalf("err = %v, want an empty-transformed-body failure", err)
	}
	if got := atomic.LoadInt32(&transforms); got != 1 {
		t.Fatalf("transform ran %d times, want 1 (empty output is not retryable)", got)
	}
}

// TestFetchFile_RejectsTransformProducingNonImage covers the other half: bytes
// that are not an image after the transform must be rejected by the same
// validator as a raw body, with a diagnosable error.
func TestFetchFile_RejectsTransformProducingNonImage(t *testing.T) {
	srv := imageServer(t, testPNG(t))

	_, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 0, func([]byte) ([]byte, error) {
		return []byte(htmlChallengePage), nil
	})
	if err == nil {
		t.Fatal("a transform that returned HTML was accepted as a page")
	}
	if !strings.Contains(err.Error(), "page transform produced an unusable image") {
		t.Fatalf("error = %q, want it to name the transform", err.Error())
	}
	if !strings.Contains(err.Error(), "html page instead of image") {
		t.Fatalf("error = %q, want the underlying image classification", err.Error())
	}
}

// TestFetchFile_AcceptsTransformProducingValidImage keeps the transform path
// usable: a transform that returns a real, differently-sized page is fine.
func TestFetchFile_AcceptsTransformProducingValidImage(t *testing.T) {
	srv := imageServer(t, testPNG(t))
	transformed := encodePNG(t, testImage(320, 480))

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 0, func([]byte) ([]byte, error) {
		return transformed, nil
	})
	if err != nil {
		t.Fatalf("FetchFile: %v", err)
	}
	if string(file.Data) != string(transformed) {
		t.Fatalf("file data is not the transformed image")
	}
	if got := fmt.Sprintf("%d", len(file.Data)); got == "" {
		t.Fatal("unreachable")
	}
}
