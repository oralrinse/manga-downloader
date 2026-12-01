// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

// HTMLRenderer fetches a URL through an external browser and returns the
// rendered document HTML.
type HTMLRenderer func(ctx context.Context, rawURL string) (string, error)

var (
	renderMu       sync.RWMutex
	renderFunc     HTMLRenderer
	renderPrefixes []string
)

// SetRenderer installs an external renderer used for URLs whose string form
// starts with one of prefixes (case-insensitive).
//
// The prefix list is what keeps the renderer from swallowing JSON API calls
// that happen to share a host with the page: only the page URLs an operator
// lists are rendered, everything else keeps using the plain HTTP client.
func SetRenderer(renderer HTMLRenderer, prefixes []string) {
	renderMu.Lock()
	defer renderMu.Unlock()
	renderFunc = renderer
	renderPrefixes = nil
	for _, p := range prefixes {
		p = strings.ToLower(strings.TrimSpace(p))
		if p != "" {
			renderPrefixes = append(renderPrefixes, p)
		}
	}
}

// ClearRenderer removes a renderer installed by SetRenderer.
func ClearRenderer() {
	renderMu.Lock()
	defer renderMu.Unlock()
	renderFunc = nil
	renderPrefixes = nil
}

// RendererConfigured reports whether GetText would route any URL elsewhere.
func RendererConfigured() bool {
	renderMu.RLock()
	defer renderMu.RUnlock()
	return renderFunc != nil && len(renderPrefixes) > 0
}

// rendererFor returns the renderer applicable to rawURL, if any.
func rendererFor(rawURL string) (HTMLRenderer, bool) {
	renderMu.RLock()
	defer renderMu.RUnlock()
	if renderFunc == nil {
		return nil, false
	}
	lowered := strings.ToLower(rawURL)
	for _, p := range renderPrefixes {
		if strings.HasPrefix(lowered, p) {
			return renderFunc, true
		}
	}
	return nil, false
}

// render fetches rawURL through the installed renderer.
//
// A renderer is a different network stack (a real browser), so the same egress
// policy applies: a public page may be rendered, an internal target still
// needs the explicit private-host authorisation used elsewhere.
func render(rawURL string, allowPrivate bool) (string, error) {
	renderer, ok := rendererFor(rawURL)
	if !ok {
		return "", fmt.Errorf("no renderer configured for %s", shortURL(rawURL))
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL %q: %w", shortURL(rawURL), err)
	}
	ctx := RunContext()
	if ctx == nil {
		ctx = context.Background()
	}
	checkCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := checkURL(checkCtx, u, effectiveAllowPrivate(allowPrivate)); err != nil {
		return "", err
	}
	html, err := renderer(ctx, rawURL)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(html) == "" {
		return "", fmt.Errorf("renderer returned an empty document for %s", shortURL(rawURL))
	}
	return html, nil
}
