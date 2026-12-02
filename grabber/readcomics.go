// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

// Readcomics is a grabber for readcomicsonline.lol, another tenant of the
// Next.js App Router comic platform that rsccomic.go already parses. It differs
// from the elftoon family in exactly two places:
//
//   - the chapter list is server-rendered as plain <a href="/comic/<slug>/<n>">
//     anchors instead of shipping in the flight payload (reading-only pages that
//     are easy to scrape, but there is no chapter array to cross-check against);
//   - the reader's page array names each entry "url" (absolute CDN address)
//     rather than "imageUrl" (site-relative). rscComicDownloadablePages accepts
//     both, so no new parsing primitive is needed here.
//
// The DOM is still not a source of truth for the reader: the captured chapter
// rendered 6 <img> tags for 42 payload pages, so a selector-driven grabber would
// pack a truncated archive. FetchChapter is inherited from rscComic unchanged.
type Readcomics struct {
	rscComic
}

// readcomicsHost is the only host this adapter claims. The platform serves the
// same catalogue on www., which Test() strips before comparing.
const readcomicsHost = "readcomicsonline.lol"

// readcomicsSeriesRe matches the series part of a path, i.e. /comic/<slug>; a
// reader URL (…/comic/<slug>/12/) shares the prefix, which is what makes it
// recoverable from a chapter link. Slugs may contain hyphens and digits, so the
// boundary is a slash rather than a character class.
var readcomicsSeriesRe = regexp.MustCompile(`(?i)^(/comic/[^/]+)`)

// readcomicsSlug returns the series slug inside a /comic/<slug>[/…] path.
func readcomicsSlug(path string) string {
	m := readcomicsSeriesRe.FindStringSubmatch(path)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimPrefix(m[1], "/comic/")
}

func NewReadcomics(g *Grabber) *Readcomics {
	return &Readcomics{rscComic{Grabber: g}}
}

// Test returns true for the readcomicsonline.lol host (with any subdomain the
// site may move to, as long as the registrable name matches).
func (r *Readcomics) Test() (bool, error) {
	uri, err := url.Parse(r.URL)
	if err != nil {
		return false, err
	}
	if uri.Host == "" {
		return false, nil
	}
	host := strings.ToLower(uri.Hostname())
	if host != readcomicsHost && !strings.HasSuffix(host, "."+readcomicsHost) {
		return false, nil
	}

	// the chapter links are relative to the series page, so a reader URL has to
	// be rewritten before FetchChapters can anchor its regexp on a slug (a
	// series URL is left byte-identical, trailing slash included)
	if m := readcomicsSeriesRe.FindStringSubmatch(uri.Path); len(m) == 2 &&
		strings.TrimSuffix(m[1], "/") != strings.TrimSuffix(uri.Path, "/") {
		uri.Path = m[1]
		r.URL = uri.String()
	}

	return true, nil
}

// FetchTitle returns the series title from the page's first <h1>.
func (r *Readcomics) FetchTitle() (string, error) {
	doc, err := r.seriesDoc()
	if err != nil {
		return "", err
	}
	title := collapseSpace(doc.Find("h1").First().Text())
	if title == "" {
		return "", fmt.Errorf("no series title found on %s", r.URL)
	}
	return sanitizeTitle(title), nil
}

// FetchChapters returns the server-rendered chapter anchors, de-duplicated by
// number and sorted ascending. A series page with no reader link is reported as
// an error instead of an empty list, because "the selector missed" and "this
// series has no chapters" are different facts.
func (r *Readcomics) FetchChapters() (chapters Filterables, errs []error) {
	doc, err := r.seriesDoc()
	if err != nil {
		return nil, []error{err}
	}

	base, err := url.Parse(r.URL)
	if err != nil {
		return nil, []error{err}
	}

	slug := readcomicsSlug(base.Path)
	if slug == "" {
		return nil, []error{fmt.Errorf("no series slug in %s", r.URL)}
	}
	chapterRe := regexp.MustCompile(`(?i)^/comic/` + regexp.QuoteMeta(slug) + `/([0-9]+(?:\.[0-9]+)?)/?$`)

	found := map[float64]string{}
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, ok := s.Attr("href")
		if !ok {
			return
		}
		// links are series-relative here, but absolute ones are accepted too so
		// a CDN-hosted mirror of the same series keeps working
		path := href
		if u, err := url.Parse(href); err == nil && u.Path != "" {
			path = u.Path
		}
		m := chapterRe.FindStringSubmatch(path)
		if len(m) < 2 {
			return
		}
		num, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return
		}
		abs, err := base.Parse(path)
		if err != nil {
			return
		}
		found[num] = strings.TrimSuffix(abs.String(), "/") + "/"
	})

	if len(found) == 0 {
		return nil, []error{fmt.Errorf("no chapter links found on %s", r.URL)}
	}

	numbers := make([]float64, 0, len(found))
	for n := range found {
		numbers = append(numbers, n)
	}
	sort.Float64s(numbers)

	for _, n := range numbers {
		chapters = append(chapters, &RSCComicChapter{
			Chapter: Chapter{Number: n, Title: chapterTitleOrDefault("", n)},
			URL:     found[n],
		})
	}
	return chapters, nil
}

// seriesDoc fetches and parses the series page the adapter is pointed at.
func (r *Readcomics) seriesDoc() (*goquery.Document, error) {
	body, err := http.GetText(http.RequestParams{URL: r.URL, Referer: r.BaseUrl()})
	if err != nil {
		return nil, fmt.Errorf("could not fetch %s: %w", r.URL, err)
	}
	return goquery.NewDocumentFromReader(strings.NewReader(body))
}
