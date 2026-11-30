// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Searcher is an optional capability: an adapter that can look up series by
// keyword on its own site. Existing adapters do not have to implement it.
type Searcher interface {
	Search(query string, page int) ([]SearchResult, error)
}

// SearchResult is one series match. It never implies the title is downloadable:
// callers must still identify and verify the site before fetching content.
type SearchResult struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Site     string `json:"site"`
	Family   string `json:"family,omitempty"`
	Language string `json:"language,omitempty"`
	// Cover and Authors are optional metadata offered by native JSON search
	// providers; HTML profile search leaves them empty.
	Cover   string `json:"cover,omitempty"`
	Authors string `json:"authors,omitempty"`
}

// NativeSearcher is a search capability that does not need a declarative
// profile: the site exposes a public JSON search API that the binary can query
// directly. It is code-reviewed Go, never third-party code.
type NativeSearcher struct {
	ID         string
	Name       string
	Languages  []string
	SearchFunc func(query string, page int) ([]SearchResult, error)
}

// NativeSearchers returns the built-in JSON search providers.
func NativeSearchers() []NativeSearcher {
	return []NativeSearcher{zaimanhuaSearcher}
}

// ErrSearchUnsupported is returned by adapters without a search capability.
var ErrSearchUnsupported = errors.New("adapter does not support search")

// ErrSearchNoPagination reports that a provider's search is single-page. It is
// a permanent property of the endpoint, not a transient failure: callers should
// surface it as such instead of retrying or silently repeating page 1 (A26).
var ErrSearchNoPagination = errors.New("provider search has no pagination")

var searchTemplates = map[string]string{
	// Madara and MangaThemesia both expose a WordPress search endpoint.
	"madara":        "/?s=%s&post_type=wp-manga",
	"mangathemesia": "/?s=%s",
	"mangareader":   "/?s=%s",
}

// Search queries the site's public search page. Only enabled, verified
// profiles with a search item selector can reach this point.
func (a *ProfileAdapter) Search(query string, page int) ([]SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 200 {
		return nil, errors.New("invalid search query")
	}
	if page < 1 || page > 100 {
		return nil, errors.New("invalid search page")
	}
	if a.prof.ID == "" || !a.prof.Enabled {
		return nil, ErrSearchUnsupported
	}
	var base string
	var doc *goquery.Document
	if a.spec.searchPostField != "" {
		// FoolSlide search is a POST form, not a query-string endpoint. The
		// reader has no result pagination: asking for page 2 used to repeat
		// page 1 under a different label, which looked like extra results
		// (A26). Report the missing capability instead.
		if page > 1 {
			return nil, ErrSearchNoPagination
		}
		path := strings.Trim(a.spec.searchPath, "/")
		if path == "" {
			return nil, ErrSearchUnsupported
		}
		base = strings.TrimRight(a.prof.BaseURL, "/") + "/" + path + "/"
		searchURL, err := url.Parse(base)
		if err != nil {
			return nil, err
		}
		if err := checkAllowedURL(searchURL, a.prof.Limits.AllowPrivateHosts); err != nil {
			return nil, err
		}
		body, err := a.fetchDocBytes(base, a.prof.BaseURL, url.Values{a.spec.searchPostField: {query}})
		if err != nil {
			return nil, err
		}
		doc, err = goquery.NewDocumentFromReader(bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
	} else {
		tmpl, ok := searchTemplates[a.family]
		if !ok {
			return nil, ErrSearchUnsupported
		}
		base = strings.TrimRight(a.prof.BaseURL, "/") + fmt.Sprintf(tmpl, url.QueryEscape(query))
		if page > 1 {
			sep := "?"
			if strings.Contains(base, "?") {
				sep = "&"
			}
			base += fmt.Sprintf("%spaged=%d", sep, page)
		}
		searchURL, err := url.Parse(base)
		if err != nil {
			return nil, err
		}
		if err := checkAllowedURL(searchURL, a.prof.Limits.AllowPrivateHosts); err != nil {
			return nil, err
		}
		doc, err = a.fetchDoc(base, a.prof.BaseURL)
		if err != nil {
			return nil, err
		}
	}
	itemSel := a.spec.searchItem
	if itemSel == "" {
		return nil, ErrSearchUnsupported
	}
	linkSel := a.spec.searchLink
	if linkSel == "" {
		linkSel = "a[href]"
	}
	var out []SearchResult
	seen := map[string]bool{}
	doc.Find(itemSel).EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if len(out) >= 50 {
			return false
		}
		link := s.Find(linkSel).First()
		href, ok := link.Attr("href")
		if !ok {
			return true
		}
		u, err := resolveSafeURL(href, base, a.prof.Limits.AllowPrivateHosts)
		if err != nil || seen[u] {
			return true
		}
		parsed, err := url.Parse(u)
		if err != nil || !a.prof.MatchesHost(parsed.Hostname()) {
			// A search page that links off-site must not leak another site's
			// results into this profile's result set.
			return true
		}
		title := collapseSpace(strings.TrimSpace(link.Text()))
		if title == "" {
			title = collapseSpace(strings.TrimSpace(s.Text()))
		}
		if title == "" {
			return true
		}
		seen[u] = true
		out = append(out, SearchResult{Title: title, URL: u, Site: a.prof.Metadata.Name, Family: a.family, Language: a.prof.Metadata.Language})
		return true
	})
	return out, nil
}
