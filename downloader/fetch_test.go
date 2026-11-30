// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	mangahttp "github.com/elboletaire/manga-downloader/http"
)

// withFastRetryDelay shrinks the production retry backoff for the duration of
// one test, so retry paths do not spend real seconds sleeping.
func withFastRetryDelay(t *testing.T) {
	t.Helper()
	previous := retryDelay
	retryDelay = time.Millisecond
	t.Cleanup(func() { retryDelay = previous })
}

// htmlChallengePage is a synthetic 200-OK challenge page. It is modelled on the
// markup a CDN/anti-bot layer serves instead of the image (the P1 defect:
// "HTTP 200 HTML saved as 001.jpg"), not copied from any specific site.
const htmlChallengePage = `<!DOCTYPE html>
<html><head><title>Just a moment...</title></head>
<body><h1>Checking your browser before accessing the site</h1>
<p>Please complete the security check to continue.</p></body></html>`

func imageServer(t *testing.T, pngData []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestFetchFile_ReturnsValidImage(t *testing.T) {
	pngData := testPNG(t)
	srv := imageServer(t, pngData)

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 7, 0, nil)
	if err != nil {
		t.Fatalf("FetchFile: %v", err)
	}
	if file == nil {
		t.Fatal("FetchFile returned a nil file and no error")
	}
	if file.Page != 7 {
		t.Errorf("page = %d, want 7", file.Page)
	}
	if !bytes.Equal(file.Data, pngData) {
		t.Errorf("data (%d bytes) differs from the served PNG (%d bytes)", len(file.Data), len(pngData))
	}
}

// TestFetchFile_Rejects200HTMLPage is the T1 gate: a 200 OK that is an HTML
// challenge page must fail the download, never produce a *File.
func TestFetchFile_Rejects200HTMLPage(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(htmlChallengePage))
	}))
	defer srv.Close()

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL + "/chapter/1", AllowPrivateHosts: true}, 1, 0, nil)
	if err == nil {
		t.Fatalf("a 200 OK HTML page produced a file (%d bytes)", len(file.Data))
	}
	if file != nil {
		t.Fatalf("failed fetch also returned a non-nil file: %+v", file)
	}
	msg := err.Error()
	for _, want := range []string{
		"html page instead of image",
		"HTTP 200",
		"text/html",
		srv.URL + "/chapter/1",
		fmt.Sprintf("%d bytes", len(htmlChallengePage)),
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q does not contain %q", msg, want)
		}
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Errorf("made %d requests, want 1 (permanent classification must not retry)", got)
	}
}

// TestFetchFile_RetriesWhenHTMLThenImage proves the HTML rejection is a normal
// retryable failure: a transient challenge page followed by a real image
// succeeds.
func TestFetchFile_RetriesWhenHTMLThenImage(t *testing.T) {
	withFastRetryDelay(t)
	pngData := testPNG(t)
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(htmlChallengePage))
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer srv.Close()

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 1, nil)
	if err != nil {
		t.Fatalf("FetchFile after a transient challenge page: %v", err)
	}
	if !bytes.Equal(file.Data, pngData) {
		t.Error("returned data is not the PNG served on the second attempt")
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("made %d requests, want 2", got)
	}
}

// TestFetchFile_DoesNotRetry404 covers the permanent-4xx contract: net-guard's
// *HTTPStatusError reports Retryable()==false, so exactly one request is made.
func TestFetchFile_DoesNotRetry404(t *testing.T) {
	withFastRetryDelay(t)
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		http.NotFound(w, r)
	}))
	defer srv.Close()

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 3, nil)
	if err == nil {
		t.Fatalf("a 404 produced a file (%d bytes)", len(file.Data))
	}
	if file != nil {
		t.Fatalf("failed fetch returned a non-nil file: %+v", file)
	}
	var statusErr *mangahttp.HTTPStatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("error is %T (%[1]v), want *http.HTTPStatusError", err)
	}
	if statusErr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", statusErr.Code)
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Errorf("made %d requests for a 404, want exactly 1", got)
	}
}

// TestFetchFile_RejectsPNGDeclaredAsHTML: a declared non-image Content-Type is
// a hard failure even when the bytes happen to decode - the endpoint is not
// serving what it was asked for.
func TestFetchFile_RejectsPNGDeclaredAsHTML(t *testing.T) {
	pngData := testPNG(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(pngData)
	}))
	defer srv.Close()

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 0, nil)
	if err == nil {
		t.Fatalf("a PNG declared as text/html produced a file (%d bytes)", len(file.Data))
	}
	if !strings.Contains(err.Error(), "declared content-type") {
		t.Errorf("error = %q, want the declared-content-type classification", err)
	}
}

// TestFetchFile_RejectsBodyOverLimit covers D-19 end to end: the response is
// cut at maxImageBytes+1, rejected with the cap named, and not retried.
func TestFetchFile_RejectsBodyOverLimit(t *testing.T) {
	chunk := bytes.Repeat([]byte{0x00}, 1<<20)
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		for i := 0; i < 65; i++ {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 3, nil)
	if err == nil {
		t.Fatalf("an over-limit body produced a file (%d bytes)", len(file.Data))
	}
	if file != nil {
		t.Fatalf("failed fetch returned a non-nil file: %+v", file)
	}
	if !strings.Contains(err.Error(), "64 MiB") {
		t.Errorf("error = %q, want it to name the 64 MiB cap", err)
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Errorf("made %d requests for an over-limit body, want 1", got)
	}
}

func TestFetchFile_RetriesOnGetFailure(t *testing.T) {
	withFastRetryDelay(t)
	pngData := testPNG(t)
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			http.Error(w, "temporary failure", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer srv.Close()

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 1, nil)
	if err != nil {
		t.Fatalf("FetchFile: %v", err)
	}
	if !bytes.Equal(file.Data, pngData) {
		t.Error("returned data is not the served PNG")
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("made %d requests, want 2", got)
	}
}

func TestFetchFile_RetriesOnMidBodyReadFailure(t *testing.T) {
	withFastRetryDelay(t)
	pngData := testPNG(t)
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			hj, ok := w.(http.Hijacker)
			if !ok {
				t.Error("test server does not support hijacking")
				return
			}
			conn, _, err := hj.Hijack()
			if err != nil {
				t.Errorf("hijacking: %v", err)
				return
			}
			// Promise 10 bytes, deliver 3: the client sees an unexpected EOF
			// mid-body, which must be retried.
			_, _ = conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 10\r\n\r\nabc"))
			_ = conn.Close()
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer srv.Close()

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 1, nil)
	if err != nil {
		t.Fatalf("FetchFile: %v", err)
	}
	if !bytes.Equal(file.Data, pngData) {
		t.Error("returned data is not the served PNG")
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("made %d requests, want 2", got)
	}
}

func TestFetchFile_ExhaustsRetries(t *testing.T) {
	withFastRetryDelay(t)
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		http.Error(w, "always failing", http.StatusInternalServerError)
	}))
	defer srv.Close()

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 1, nil)
	if err == nil {
		t.Fatalf("expected an error, got a file with %d bytes", len(file.Data))
	}
	if file != nil {
		t.Fatalf("failed fetch returned a non-nil file: %+v", file)
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("made %d requests, want 2 (initial + 1 retry)", got)
	}
}

func TestFetchFile_NoRetries(t *testing.T) {
	withFastRetryDelay(t)
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		http.Error(w, "always failing", http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 0, nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Errorf("made %d requests, want 1", got)
	}
}

func TestFetchFile_AppliesTransform(t *testing.T) {
	pngData := testPNG(t)
	srv := imageServer(t, pngData)

	transformed := append(append([]byte{}, pngData...), []byte(" transformed")...)
	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 0, func(data []byte) ([]byte, error) {
		return append(data, []byte(" transformed")...), nil
	})
	if err != nil {
		t.Fatalf("FetchFile: %v", err)
	}
	if !bytes.Equal(file.Data, transformed) {
		t.Errorf("transform was not applied: got %d bytes, want %d", len(file.Data), len(transformed))
	}
}

func TestFetchFile_RetriesOnEmptyBody(t *testing.T) {
	withFastRetryDelay(t)
	pngData := testPNG(t)
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer srv.Close()

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 1, nil)
	if err != nil {
		t.Fatalf("FetchFile: %v", err)
	}
	if !bytes.Equal(file.Data, pngData) {
		t.Error("returned data is not the served PNG")
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("made %d requests, want 2", got)
	}
}

func TestFetchFile_RetriesOnTransformFailure(t *testing.T) {
	withFastRetryDelay(t)
	pngData := testPNG(t)
	var transforms int32
	srv := imageServer(t, pngData)

	file, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1, 1, func(data []byte) ([]byte, error) {
		if atomic.AddInt32(&transforms, 1) == 1 {
			return nil, errors.New("transform failed")
		}
		return data, nil
	})
	if err != nil {
		t.Fatalf("FetchFile: %v", err)
	}
	if !bytes.Equal(file.Data, pngData) {
		t.Error("returned data is not the served PNG")
	}
	if got := atomic.LoadInt32(&transforms); got != 2 {
		t.Errorf("transform ran %d times, want 2", got)
	}
}

// TestFetchFile_HonoursContextCancellation checks the retry backoff is
// interruptible and that cancellation is not wrapped into a retryable error.
func TestFetchFile_HonoursContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "temporary", http.StatusInternalServerError)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	retryDelay = time.Hour // the retry sleep must be interrupted, not waited out
	t.Cleanup(func() { retryDelay = time.Second })

	done := make(chan error, 1)
	go func() {
		_, err := FetchFile(mangahttp.RequestParams{URL: srv.URL, AllowPrivateHosts: true, Context: ctx}, 1, 3, nil)
		done <- err
	}()

	// Wait until the first attempt has failed and the code is in its backoff,
	// then cancel.
	select {
	case <-time.After(100 * time.Millisecond):
	case err := <-done:
		t.Fatalf("FetchFile returned before cancellation: %v", err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("FetchFile did not abort its retry backoff on cancellation")
	}
}

// TestFetchChapterLegacyWrapper checks the non-context entry point still exists
// and delegates to FetchChapterContext with a background context.
func TestFetchChapterLegacyWrapper(t *testing.T) {
	pngData := testPNG(t)
	srv := imageServer(t, pngData)
	site := newFakeSite(t, srv.URL)

	files, err := FetchChapter(site, pageChapter(srv.URL+"/page-1"), func(int, int, error) {})
	if err != nil {
		t.Fatalf("FetchChapter: %v", err)
	}
	if len(files) != 1 || !bytes.Equal(files[0].Data, pngData) {
		t.Fatalf("FetchChapter returned %d files, data mismatch", len(files))
	}
}
