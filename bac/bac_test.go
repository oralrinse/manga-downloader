// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package bac

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeDaemon implements just enough of the BAC command surface for the client.
type fakeDaemon struct {
	t *testing.T

	mu       sync.Mutex
	commands []string
	auth     []string
	html     string
	navErr   string // when set, page.navigate answers with this error code
	noPageID bool
}

func (f *fakeDaemon) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/api/health":
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "service": "bac"})
	case strings.HasPrefix(r.URL.Path, "/api/commands/"):
		name := strings.TrimPrefix(r.URL.Path, "/api/commands/")
		f.mu.Lock()
		f.commands = append(f.commands, name)
		f.auth = append(f.auth, r.Header.Get("Authorization"))
		f.mu.Unlock()

		var data any = map[string]any{}
		switch name {
		case "page.new":
			if f.noPageID {
				data = map[string]any{}
			} else {
				data = map[string]any{"id": "page-1"}
			}
		case "page.navigate":
			if f.navErr != "" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok":    false,
					"error": map[string]any{"code": f.navErr, "message": "navigation failed"},
				})
				return
			}
		case "page.eval":
			data = map[string]any{"value": f.html}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": data})
	default:
		http.NotFound(w, r)
	}
}

func TestRenderNavigatesEvaluatesAndCloses(t *testing.T) {
	t.Parallel()
	fake := &fakeDaemon{t: t, html: "<html><body>hi</body></html>"}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	client := New(srv.URL, "secret-token")
	if err := client.Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	html, err := client.Render(context.Background(), "https://example.com/series/1")
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if html != fake.html {
		t.Fatalf("Render returned %q, want %q", html, fake.html)
	}
	if err := client.Close(context.Background()); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// The daemon refuses writes from an undeclared caller, so the lease comes
	// first and is handed back when the client closes.
	want := []string{"lease.begin", "page.new", "page.navigate", "page.wait", "page.eval", "page.close", "lease.release"}
	if got := collapseRepeats(fake.commands); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("commands = %v, want %v", fake.commands, want)
	}
	for i, header := range fake.auth {
		if header != "Bearer secret-token" {
			t.Fatalf("command %s sent auth %q", fake.commands[i], header)
		}
	}
}

func TestRenderReusesOnePage(t *testing.T) {
	t.Parallel()
	fake := &fakeDaemon{t: t, html: "<html></html>"}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	client := New(srv.URL, "t")
	for i := 0; i < 3; i++ {
		if _, err := client.Render(context.Background(), fmt.Sprintf("https://example.com/%d", i)); err != nil {
			t.Fatalf("Render %d: %v", i, err)
		}
	}
	creates := 0
	for _, name := range fake.commands {
		if name == "page.new" {
			creates++
		}
	}
	if creates != 1 {
		t.Fatalf("page.new called %d times, want 1", creates)
	}
}

func TestRenderToleratesNavigationTimeout(t *testing.T) {
	t.Parallel()
	fake := &fakeDaemon{t: t, html: "<html>slow</html>", navErr: "TIMEOUT"}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	html, err := New(srv.URL, "t").Render(context.Background(), "https://example.com/")
	if err != nil {
		t.Fatalf("a TIMEOUT navigation still leaves a usable document, got error: %v", err)
	}
	if html != "<html>slow</html>" {
		t.Fatalf("html = %q", html)
	}
}

func TestRenderPropagatesOtherNavigationErrors(t *testing.T) {
	t.Parallel()
	fake := &fakeDaemon{t: t, html: "<html></html>", navErr: "BAC_UNAVAILABLE"}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	_, err := New(srv.URL, "t").Render(context.Background(), "https://example.com/")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "BAC_UNAVAILABLE") {
		t.Fatalf("error = %v, want it to name the BAC code", err)
	}
}

func TestRenderRejectsEmptyDocument(t *testing.T) {
	t.Parallel()
	fake := &fakeDaemon{t: t, html: "   "}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	if _, err := New(srv.URL, "t").Render(context.Background(), "https://example.com/"); err == nil {
		t.Fatal("expected an error for an empty document")
	}
}

func TestRenderFailsWhenPageNewReturnsNoID(t *testing.T) {
	t.Parallel()
	fake := &fakeDaemon{t: t, html: "<html></html>", noPageID: true}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	if _, err := New(srv.URL, "t").Render(context.Background(), "https://example.com/"); err == nil {
		t.Fatal("expected an error when page.new gives no page id")
	}
}

func TestPingRejectsMissingDaemon(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer srv.Close()

	err := New(srv.URL, "t").Ping(context.Background())
	if err == nil || !strings.Contains(err.Error(), "health check") {
		t.Fatalf("error = %v, want a health-check failure", err)
	}
}

func TestLoadToken(t *testing.T) {
	// No t.Parallel: the subtests below set environment variables.
	dir := t.TempDir()
	path := filepath.Join(dir, "daemon.json")
	if err := os.WriteFile(path, []byte(`{"pid":1,"token":"abc123"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	token, err := LoadToken(path)
	if err != nil {
		t.Fatalf("LoadToken: %v", err)
	}
	if token != "abc123" {
		t.Fatalf("token = %q", token)
	}

	t.Setenv("BAC_DAEMON_JSON", path)
	if token, err := LoadToken(""); err != nil || token != "abc123" {
		t.Fatalf("LoadToken from env = %q, %v", token, err)
	}

	t.Setenv("BAC_DAEMON_JSON", "")
	if _, err := LoadToken(""); err == nil {
		t.Fatal("expected an error without a path or environment variable")
	}
	if _, err := LoadToken(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
	if err := os.WriteFile(filepath.Join(dir, "empty.json"), []byte(`{"pid":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadToken(filepath.Join(dir, "empty.json")); err == nil {
		t.Fatal("expected an error for a file without a token")
	}
}

// collapseRepeats removes consecutive duplicates, so the settle loop's polling
// evals do not obscure the order of the meaningful commands.
func collapseRepeats(in []string) []string {
	out := make([]string, 0, len(in))
	for _, cmd := range in {
		if len(out) > 0 && out[len(out)-1] == cmd {
			continue
		}
		out = append(out, cmd)
	}
	return out
}

// documentSize has to understand both answers the daemon can give for an eval:
// a number for `.length`, and a string when a stub replies with the document.
func TestDocumentSizeAcceptsNumbersAndStrings(t *testing.T) {
	t.Parallel()

	if got := documentSize(float64(42)); got != 42 {
		t.Fatalf("documentSize(number) = %d, want 42", got)
	}
	if got := documentSize("abcde"); got != 5 {
		t.Fatalf("documentSize(string) = %d, want 5", got)
	}
	if got := documentSize(nil); got != -1 {
		t.Fatalf("documentSize(nil) = %d, want -1", got)
	}
}

// A zero settle budget must skip the polling entirely, so callers that do not
// want the extra round trips can turn it off.
func TestSettleCanBeDisabled(t *testing.T) {
	t.Parallel()
	fake := &fakeDaemon{t: t, html: "<html><body>hi</body></html>"}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	client := New(srv.URL, "secret-token")
	client.settleWait = 0
	if _, err := client.Render(context.Background(), "https://example.com/x"); err != nil {
		t.Fatalf("Render: %v", err)
	}
	for _, cmd := range fake.commands {
		if cmd == "page.eval" {
			continue
		}
	}
	if n := strings.Count(strings.Join(fake.commands, ","), "page.eval"); n != 1 {
		t.Fatalf("page.eval ran %d times with settle disabled, want 1", n)
	}
}
