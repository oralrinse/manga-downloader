// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/bac"
	"github.com/elboletaire/manga-downloader/http"
)

// BAC integration settings. Rendering is opt-in: the operator has to name the
// URL prefixes that should go through the browser, because a rendered request
// is slower and cannot be parallelised (one page in one browser).
var (
	bacEnabled   bool
	bacURL       string
	bacTokenFile string
	bacRender    string
)

// setupBAC connects to the daemon and installs the renderer for the configured
// prefixes. It fails loudly rather than silently falling back to plain HTTP: a
// user who asked for rendering wants to know the browser is not available.
func setupBAC(ctx context.Context) (*bac.Client, func(), error) {
	prefixes := splitPrefixes(bacRender)
	if len(prefixes) == 0 {
		return nil, nil, fmt.Errorf("--bac needs --bac-render with at least one URL prefix")
	}

	token, err := bac.LoadToken(bacTokenFile)
	if err != nil {
		return nil, nil, err
	}

	client := bac.New(bacURL, token)
	if err := client.Ping(ctx); err != nil {
		return nil, nil, err
	}
	http.SetRenderer(client.Render, prefixes)

	cleanup := func() {
		http.ClearRenderer()
		// Closing the page must not hang on a dead browser.
		closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = client.Close(closeCtx)
	}
	return client, cleanup, nil
}

// splitPrefixes normalises the comma-separated --bac-render value.
func splitPrefixes(value string) []string {
	var prefixes []string
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			prefixes = append(prefixes, part)
		}
	}
	return prefixes
}
