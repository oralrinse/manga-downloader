package main

import (
	"context"
	"html"
	"io"
	"net/url"
	"regexp"
	"strings"
	"time"

	mangahttp "github.com/elboletaire/manga-downloader/http"
)

// hrefRe extracts anchor targets; it is deliberately tolerant of unquoted and
// uppercase attributes because the target sites are hand-written PHP/WordPress
// themes, not well-formed HTML.
var hrefRe = regexp.MustCompile(`(?i)<a\b[^>]*\bhref\s*=\s*["']?([^"'>\s]+)`)

// detailPathRe matches the URL shapes the four families use for a series page:
// /manga/<slug>/, /comic/<slug>/, /manhua/<slug>/, /series/<slug>/,
// /title/<id>/<slug>/, /book/<id>/, /manga-<slug>/.
//
// P24 added the shapes found while triaging the sites discovery missed entirely:
// /webtoon/<slug>/ (trmanga, toongod), /title-detail/<id>/ (baetoon),
// /obra/<id>/ (Portuguese themes), /detail/<id> and the same set behind a
// two-letter language prefix (/en/manga/<slug>/). listingPathRe still rejects
// the bare catalogue paths these prefixes expose.
var detailPathRe = regexp.MustCompile(`(?i)^(?:/[a-z]{2}(?:-[a-z]{2})?)?/(manga|mangas|comic|comics|manhua|manhwa|manhwas|series|title|titles|book|books|webtoon|webtoons|obra|obras|title-detail|manga-detail|detail|manga-[^/]+|comic-[^/]+|manhwa-[^/]+)(/[^/?#]+)(/[^/?#]+)?/?$`)

// listingPathRe and nonDetailRe reject index pages that share the detail
// prefix, e.g. /series/, /manga/, /manga-list.html. Without this filter the
// first discovered "detail" link of half the sites is its own catalog page.
var (
	listingPathRe = regexp.MustCompile(`(?i)^/(manga|mangas|comic|comics|manhua|manhwa|series|book|books)/?$`)
	nonDetailRe   = regexp.MustCompile(`(?i)(list|page|genre|category|tag|search|filter|latest|popular|ranking|browse)`)
)

// discover fetches a public page with the hardened HTTP stack and returns
// same-host detail-page candidates in document order.
func discover(rawURL string, timeout time.Duration, limit int) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	body, err := mangahttp.Get(mangahttp.RequestParams{URL: rawURL, Context: ctx, Timeout: timeout})
	if err != nil {
		return nil, err
	}
	defer body.Close()

	// 8 MiB is far above any real index page and keeps a hostile response
	// from filling memory.
	data, err := io.ReadAll(io.LimitReader(body, 8<<20))
	if err != nil {
		return nil, err
	}
	base, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	seen := map[string]struct{}{}
	var out []string
	for _, m := range hrefRe.FindAllSubmatch(data, -1) {
		raw := string(m[1])
		if raw == "" || strings.HasPrefix(raw, "#") || strings.HasPrefix(raw, "javascript:") ||
			strings.HasPrefix(raw, "mailto:") || strings.HasPrefix(raw, "tel:") {
			continue
		}
		ref, err := url.Parse(htmlUnescape(raw))
		if err != nil {
			continue
		}
		abs := base.ResolveReference(ref)
		if abs.Host != base.Host || (abs.Scheme != "http" && abs.Scheme != "https") {
			continue
		}
		if !detailPathRe.MatchString(abs.Path) || listingPathRe.MatchString(abs.Path) {
			continue
		}
		if segs := strings.Split(strings.Trim(abs.Path, "/"), "/"); len(segs) > 0 && nonDetailRe.MatchString(segs[len(segs)-1]) {
			continue
		}
		abs.RawQuery = ""
		abs.Fragment = ""
		s := abs.String()
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

// htmlUnescape decodes the five named entities and numeric references that
// appear inside href attributes. encoding/xml's UnescapeString covers the same
// set without pulling in a full HTML parser.
func htmlUnescape(s string) string {
	return html.UnescapeString(strings.TrimSpace(s))
}

// discoverOne formats the result as one JSONL record.
type discoverResult struct {
	URL        string   `json:"url"`
	Error      string   `json:"error,omitempty"`
	Candidates []string `json:"candidates,omitempty"`
	Count      int      `json:"count"`
}

func discoverAll(urls []string, timeout time.Duration, limit int) []discoverResult {
	res := make([]discoverResult, 0, len(urls))
	fallbacks := []string{"manga/", "comic/", "series/", "manhua/", "manga-list/"}
	for _, u := range urls {
		cands, err := discover(u, timeout, limit)
		// Many homepages are JS shells that link nowhere; try the usual
		// catalog paths before declaring the site has no reachable titles.
		if err == nil && len(cands) == 0 {
			seen := map[string]struct{}{}
			root := strings.TrimSuffix(u, "/") + "/"
			for _, p := range fallbacks {
				more, e2 := discover(root+p, timeout, limit)
				if e2 != nil {
					continue
				}
				for _, m := range more {
					if _, ok := seen[m]; ok {
						continue
					}
					seen[m] = struct{}{}
					cands = append(cands, m)
				}
				if len(cands) >= limit {
					break
				}
			}
		}
		r := discoverResult{URL: u, Candidates: cands, Count: len(cands)}
		if err != nil {
			r.Error = err.Error()
		}
		res = append(res, r)
	}
	return res
}
