// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	mangahttp "github.com/elboletaire/manga-downloader/http"
)

// stubBrowser replaces the browser entry point for the duration of a test and
// returns a channel that records every call.
func stubBrowser(t *testing.T, fn func(url, selector string) (string, error)) chan string {
	t.Helper()
	calls := make(chan string, 8)
	prev := browserGetHTML
	browserGetHTML = func(url, selector string, timeout time.Duration) (string, error) {
		select {
		case calls <- url + "|" + selector:
		default:
		}
		return fn(url, selector)
	}
	t.Cleanup(func() { browserGetHTML = prev })
	return calls
}

func TestFetchHTMLUsesPlainHTTPWhenItWorks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "<html><body>plain</body></html>")
	}))
	defer srv.Close()

	calls := stubBrowser(t, func(string, string) (string, error) {
		t.Fatal("browser must not be used for a readable page")
		return "", nil
	})

	got, err := fetchHTML(mangahttp.RequestParams{URL: srv.URL}, "#chapters", 0)
	if err != nil {
		t.Fatalf("fetchHTML: %v", err)
	}
	if !strings.Contains(got, "plain") {
		t.Fatalf("got %q, want the plain body", got)
	}
	if len(calls) != 0 {
		t.Fatalf("browser was called %d times, want 0", len(calls))
	}
}

func TestFetchHTMLFallsBackToBrowserOn403(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "<html>cf blocked</html>")
	}))
	defer srv.Close()

	calls := stubBrowser(t, func(string, string) (string, error) {
		return "<html><body>rendered</body></html>", nil
	})

	got, err := fetchHTML(mangahttp.RequestParams{URL: srv.URL}, "#chapters", 0)
	if err != nil {
		t.Fatalf("fetchHTML: %v", err)
	}
	if !strings.Contains(got, "rendered") {
		t.Fatalf("got %q, want the rendered body", got)
	}
	if len(calls) != 1 {
		t.Fatalf("browser calls = %d, want 1", len(calls))
	}
	call := <-calls
	if !strings.HasPrefix(call, srv.URL+"|#chapters") {
		t.Fatalf("browser called with %q, want %s|#chapters", call, srv.URL)
	}
}

func TestFetchHTMLFallsBackOnChallengePageServedWith200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "<html><title>Just a moment...</title><body>checking</body></html>")
	}))
	defer srv.Close()

	calls := stubBrowser(t, func(string, string) (string, error) {
		return "<html><body>rendered after challenge</body></html>", nil
	})

	got, err := fetchHTML(mangahttp.RequestParams{URL: srv.URL}, "#chapters", 0)
	if err != nil {
		t.Fatalf("fetchHTML: %v", err)
	}
	if !strings.Contains(got, "rendered after challenge") {
		t.Fatalf("got %q, want the rendered body", got)
	}
	if len(calls) != 1 {
		t.Fatalf("browser calls = %d, want 1", len(calls))
	}
}

func TestFetchHTMLDoesNotFallBackOn404(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.NotFound(w, nil)
	}))
	defer srv.Close()

	calls := stubBrowser(t, func(string, string) (string, error) {
		t.Fatal("a 404 is a real answer, the browser must not be launched")
		return "", nil
	})

	_, err := fetchHTML(mangahttp.RequestParams{URL: srv.URL}, "", 0)
	if err == nil {
		t.Fatal("expected an error")
	}
	var statusErr *mangahttp.HTTPStatusError
	if !errors.As(err, &statusErr) || statusErr.Code != http.StatusNotFound {
		t.Fatalf("error = %v, want a typed 404", err)
	}
	if len(calls) != 0 {
		t.Fatalf("browser calls = %d, want 0", len(calls))
	}
}

func TestFetchHTMLBrowserFailureKeepsBothCauses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	stubBrowser(t, func(string, string) (string, error) {
		return "", errors.New("no Chrome-like browser found")
	})

	_, err := fetchHTML(mangahttp.RequestParams{URL: srv.URL}, "#chapters", 0)
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "browser fallback also failed") {
		t.Fatalf("error = %v, want both the 403 and the browser failure", err)
	}
}

func TestLooksLikeChallengePage(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{"cloudflare", "<html><title>Just a moment...</title></html>", true},
		{"attention", "<html><h1>Attention Required!</h1></html>", true},
		{"js-cookie", "<html>Enable JavaScript and cookies to continue</html>", true},
		{"plain-page", "<html><body>Chapter 1</body></html>", false},
		{"empty", "", false},
		{"big-page-with-marker", "<html>" + strings.Repeat("x", maxChallengeBodyBytes) + "Just a moment...", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := looksLikeChallengePage([]byte(tc.body)); got != tc.want {
				t.Fatalf("looksLikeChallengePage = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFetchHTMLKeepsWorkingWhenTimeoutIsZero(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "<html>ok</html>")
	}))
	defer srv.Close()

	stubBrowser(t, func(string, string) (string, error) {
		t.Fatal("browser must not be used")
		return "", nil
	})
	if _, err := fetchHTML(mangahttp.RequestParams{URL: srv.URL}, "", 0); err != nil {
		t.Fatalf("fetchHTML: %v", err)
	}
}
