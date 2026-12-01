// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// Package bac is a thin client for the local Browser Automation Core daemon
// (BAC, H:\PersonalComputerSoftware\Code\browserAutomation).
//
// It exists for one job: fetching HTML from sites that refuse the Go TLS
// client (fingerprint-based bot filtering) or that only render their chapter
// list in JavaScript. The daemon owns a single visible Chrome, so every render
// is serialised here; callers must not expect the concurrency of the plain
// HTTP path.
//
// BAC never solves challenges for us: if a page lands on a Cloudflare
// interstitial or a gatekeeper form, Render returns that page and the adapter
// fails as usual. That is deliberate - bypassing access control is out of
// scope for this tool.
package bac

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// DefaultURL is where the daemon listens unless configured otherwise.
const DefaultURL = "http://127.0.0.1:8790"

// Client talks to one BAC daemon.
type Client struct {
	base  string
	token string
	hc    *http.Client

	// mu serialises renders: the daemon has a single browser and page
	// navigations would otherwise interleave between concurrent chapters.
	mu     sync.Mutex
	pageID string
	leased bool

	// settleWait bounds how long Render waits for a page to stop growing after
	// its first paint. Zero disables the wait.
	settleWait time.Duration
}

// New builds a client. baseURL may be empty for DefaultURL.
func New(baseURL, token string) *Client {
	if baseURL == "" {
		baseURL = DefaultURL
	}
	settle := 10 * time.Second
	if raw := os.Getenv("BAC_SETTLE"); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil {
			settle = d
		}
	}
	return &Client{
		base:       strings.TrimRight(baseURL, "/"),
		token:      token,
		hc:         &http.Client{Timeout: 120 * time.Second},
		settleWait: settle,
	}
}

// LoadToken reads the daemon token out of BAC's daemon.json.
//
// The token is generated per daemon start, so it has to be read from the file
// (or the environment) rather than configured once.
func LoadToken(path string) (string, error) {
	if path == "" {
		path = os.Getenv("BAC_DAEMON_JSON")
	}
	if path == "" {
		return "", fmt.Errorf("no BAC token: pass --bac-token-file or set BAC_DAEMON_JSON")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading BAC daemon file: %w", err)
	}
	var info struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &info); err != nil {
		return "", fmt.Errorf("parsing BAC daemon file: %w", err)
	}
	if info.Token == "" {
		return "", fmt.Errorf("BAC daemon file %s has no token", path)
	}
	return info.Token, nil
}

// Ping checks that the daemon answers and that the browser is running.
func (c *Client) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("BAC is not reachable at %s: %w", c.base, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("BAC health check returned %s", resp.Status)
	}
	return nil
}

type apiEnvelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// command dispatches one BAC command and decodes its data payload into out.
func (c *Client) command(ctx context.Context, name string, args map[string]any, out any) error {
	body, err := json.Marshal(args)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/commands/"+name, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("BAC %s: %w", name, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return fmt.Errorf("BAC %s: reading response: %w", name, err)
	}
	var env apiEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("BAC %s: unexpected response (%s)", name, resp.Status)
	}
	if !env.OK {
		if env.Error != nil {
			return fmt.Errorf("BAC %s: %s: %s", name, env.Error.Code, env.Error.Message)
		}
		return fmt.Errorf("BAC %s: %s", name, resp.Status)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("BAC %s: decoding data: %w", name, err)
	}
	return nil
}

// ensurePage navigates the client's dedicated page, creating one on first use.
//
// Opening a page is a write on the daemon, and the daemon refuses writes unless
// the caller has declared itself as the AI session first, so the lease is taken
// here rather than left to the operator.
func (c *Client) ensurePage(ctx context.Context) error {
	if c.pageID != "" {
		return nil
	}
	if !c.leased {
		task := fmt.Sprintf("manga-downloader-%d-%d", os.Getpid(), time.Now().Unix())
		begin := map[string]any{
			"reason": "manga-downloader page rendering (opt-in --bac-render URLs)",
			"taskId": task,
		}
		if err := c.command(ctx, "lease.begin", begin, nil); err != nil {
			return fmt.Errorf("BAC refused the AI lease needed to render pages: %w", err)
		}
		c.leased = true
	}
	var page struct {
		ID string `json:"id"`
	}
	if err := c.command(ctx, "page.new", map[string]any{}, &page); err != nil {
		return err
	}
	if page.ID == "" {
		return fmt.Errorf("BAC page.new returned no page id")
	}
	c.pageID = page.ID
	return nil
}

// Render loads rawURL in the daemon's Chrome and returns the rendered
// document HTML (document.documentElement.outerHTML after DOMContentLoaded).
//
// Renders are serialised across goroutines: one browser, one page.
func (c *Client) Render(ctx context.Context, rawURL string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.ensurePage(ctx); err != nil {
		return "", err
	}
	nav := map[string]any{
		"url":       rawURL,
		"waitUntil": "domcontentloaded",
		"pageId":    c.pageID,
	}
	if err := c.command(ctx, "page.navigate", nav, nil); err != nil {
		// A navigation that times out on a slow sub-resource still leaves the
		// document loadable; only a real dispatch failure is fatal here.
		if !strings.Contains(err.Error(), "TIMEOUT") {
			return "", err
		}
	}
	// Give client-side rendering a moment, then insist on a body element.
	_ = c.command(ctx, "page.wait", map[string]any{
		"selector":  "body",
		"timeoutMs": 15000,
		"pageId":    c.pageID,
	}, nil)

	if err := c.settle(ctx); err != nil {
		return "", err
	}

	var out struct {
		Value string `json:"value"`
	}
	if err := c.command(ctx, "page.eval", map[string]any{
		"expression": "document.documentElement.outerHTML",
		"pageId":     c.pageID,
	}, &out); err != nil {
		return "", err
	}
	if strings.TrimSpace(out.Value) == "" {
		return "", fmt.Errorf("BAC rendered %s but returned an empty document", rawURL)
	}
	return out.Value, nil
}

// documentSize accepts both shapes the daemon can return for an eval: a number
// for `.length`, or the string itself when a stub answers every eval with the
// document.
func documentSize(value any) int {
	switch v := value.(type) {
	case float64:
		return int(v)
	case string:
		return len(v)
	default:
		return -1
	}
}

// settle waits until the document stops growing, so lists that a page fills
// with a later XHR are present before the HTML is read. Madara sites are the
// reason this exists: their series page ships an empty #manga-chapters-holder
// and fills it from admin-ajax afterwards, so reading too early yields a page
// with no chapter links at all.
func (c *Client) settle(ctx context.Context) error {
	const (
		settlePoll    = 700 * time.Millisecond
		settleStableN = 2
	)
	if c.settleWait <= 0 {
		return nil
	}
	var out struct {
		Value any `json:"value"`
	}
	stable, last := 0, -1
	deadline := time.Now().Add(c.settleWait)
	for time.Now().Before(deadline) {
		if err := c.command(ctx, "page.eval", map[string]any{
			"expression": "document.documentElement.outerHTML.length",
			"pageId":     c.pageID,
		}, &out); err != nil {
			return err
		}
		size := documentSize(out.Value)
		if size == last && size > 0 {
			stable++
			if stable >= settleStableN {
				return nil
			}
		} else {
			stable = 0
			last = size
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(settlePoll):
		}
	}
	return nil
}

// Close closes the client's dedicated page and releases the AI lease it took.
func (c *Client) Close(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var firstErr error
	if c.pageID != "" {
		firstErr = c.command(ctx, "page.close", map[string]any{"pageId": c.pageID}, nil)
		c.pageID = ""
	}
	if c.leased {
		// Releasing is best effort: a stale lease expires on its own, and this
		// runs from a deferred cleanup where the ctx may already be cancelled.
		_ = c.command(context.WithoutCancel(ctx), "lease.release", map[string]any{
			"note": "manga-downloader finished rendering",
		}, nil)
		c.leased = false
	}
	return firstErr
}
