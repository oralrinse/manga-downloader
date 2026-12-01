// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	mangahttp "github.com/elboletaire/manga-downloader/http"
)

// TestFetchChapterRequestsImageAccept pins the Accept header the downloader
// sends for a page image. It is not cosmetic: some CDNs pick the response
// representation from Accept. WordPress.com (files.wordpress.com, which serves
// manhuaplus.com's pages) answers an HTML-first Accept with the attachment page
// - HTTP 200 with a text/html body - so the URL looks correct while the bytes
// are a web page. The image validator then reports "html page instead of
// image", which reads like a broken URL and sent the previous round chasing the
// URL builder.
func TestFetchChapterRequestsImageAccept(t *testing.T) {
	var mu sync.Mutex
	accepts := map[string]int{}

	pngData := testPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		accepts[r.Header.Get("Accept")]++
		mu.Unlock()
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData)
	}))
	defer server.Close()

	site := newFakeSite(t, server.URL)
	ch := pageChapter(server.URL+"/a", server.URL+"/b")

	if _, err := FetchChapterContext(context.Background(), site, ch, func(int, int, error) {}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(accepts) == 0 {
		t.Fatal("server received no requests")
	}
	for accept, n := range accepts {
		if accept != imageAcceptHeader {
			t.Errorf("page request %d sent Accept %q, want %q", n, accept, imageAcceptHeader)
		}
		if strings.HasPrefix(accept, "text/html") {
			t.Errorf("page request sent an HTML-first Accept (%q): a CDN may answer with the attachment page", accept)
		}
		if !strings.HasPrefix(accept, "image/") {
			t.Errorf("page request Accept (%q) does not list image types first", accept)
		}
	}
}

// TestPageRequestsKeepHTMLAccept guards the other direction: the HTML/JSON path
// must keep the browser-like, HTML-first Accept. Only image fetches opt into the
// image-first header.
func TestPageRequestsKeepHTMLAccept(t *testing.T) {
	var mu sync.Mutex
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = r.Header.Get("Accept")
		mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body>ok</body></html>"))
	}))
	defer server.Close()

	var allow mangahttp.RequestParams
	allow.URL = server.URL
	allow.AllowPrivateHosts = true
	if _, err := mangahttp.GetText(allow); err != nil {
		t.Fatalf("GetText: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !strings.HasPrefix(got, "text/html") {
		t.Errorf("page request Accept = %q, want an HTML-first header", got)
	}
}
