// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

// Webtoonoku is a grabber for OkuToon (webtoonoku.org), a Turkish-language
// aggregator of manhwa/webtoon translations. The site is fully server-rendered:
//
//   - the series page (/manhwa/{slug}/) embeds the whole catalogue in a
//     `div#chapterList` grid of `a.chapter-box[data-chapter]` anchors, newest
//     chapter first, with no pagination and no premium/locked markers;
//   - the reader page (/{slug}-chapter-{n}/) embeds every page as a lazy
//     `<img data-src="...">` inside `div#readerImages`, served either from
//     cdn-2.webtoon-oku.net (JPEG) or media.okutoon.com (WebP). Both download
//     over plain HTTP without a referer or cookies.
//
// It needs its own grabber instead of a PlainHTML selector because the series
// and reader markers differ from every registered site, and because chapter
// numbers live in a `data-chapter` attribute (including decimals such as
// "498.5") rather than in text the generic chapter-number parser recognises.
type Webtoonoku struct {
	*Grabber
	title     string
	titleOnce sync.Once
	titleErr  error
	// the series page is fetched once and shared between FetchTitle and
	// FetchChapters, which would otherwise each re-fetch a ~2 MB document
	docOnce    sync.Once
	doc        *goquery.Document
	docErr     error
	seriesOnce sync.Once
	seriesURL  string
	seriesErr  error
}

// NewWebtoonoku returns a new OkuToon grabber.
func NewWebtoonoku(g *Grabber) *Webtoonoku {
	return &Webtoonoku{Grabber: g}
}

// WebtoonokuChapter represents an OkuToon chapter.
type WebtoonokuChapter struct {
	Chapter
	URL string
}

// webtoonokuSeriesRe matches the series route ("/manhwa/{slug}/").
var webtoonokuSeriesRe = regexp.MustCompile(`^/manhwa/[a-z0-9][a-z0-9-]*/?$`)

// webtoonokuChapterRe matches the reader route ("/{slug}-chapter-{number}/").
// Decimals are allowed ("tales-of-demons-and-gods-chapter-498-5/").
var webtoonokuChapterRe = regexp.MustCompile(`^/[a-z0-9][a-z0-9-]*-chapter-\d+(?:-\d+)?/?$`)

// webtoonokuChapterNumRe extracts a number from a chapter label, tolerating
// both "3867" and decimal forms ("498.5", "498-5").
var webtoonokuChapterNumRe = regexp.MustCompile(`\d+(?:[.-]\d+)?`)

// Test returns true for OkuToon series and reader URLs. The hostname is matched
// exactly after stripping "www." so lookalikes stay out, and non-content routes
// (homepage, /manhwa/ listing, search, blog) are rejected because they carry no
// chapter list.
func (w *Webtoonoku) Test() (bool, error) {
	u, err := url.Parse(w.URL)
	if err != nil {
		return false, err
	}
	switch strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") {
	case "webtoonoku.org":
		if !webtoonokuSeriesRe.MatchString(u.Path) && !webtoonokuChapterRe.MatchString(u.Path) {
			return false, nil
		}
		return true, nil
	}
	return false, nil
}

// seriesURLFor returns the series page URL for the URL the user passed: a
// /manhwa/{slug}/ URL is used as-is, while a reader URL is resolved through the
// reader title link back to its series, so a chapter link pasted into the CLI
// still lists the whole catalogue.
func (w *Webtoonoku) seriesURLFor() (string, error) {
	w.seriesOnce.Do(func() {
		u, err := url.Parse(w.URL)
		if err != nil {
			w.seriesErr = err
			return
		}
		base := u.Scheme + "://" + u.Host
		if webtoonokuSeriesRe.MatchString(u.Path) {
			w.seriesURL = base + strings.TrimSuffix(u.Path, "/") + "/"
			return
		}
		if !webtoonokuChapterRe.MatchString(u.Path) {
			w.seriesErr = fmt.Errorf("webtoonoku: %q is neither a /manhwa/ nor a -chapter- url", w.URL)
			return
		}

		body, err := http.Get(http.RequestParams{URL: w.URL})
		if err != nil {
			w.seriesErr = err
			return
		}
		defer body.Close()

		doc, err := goquery.NewDocumentFromReader(body)
		if err != nil {
			w.seriesErr = err
			return
		}
		// h1.reader-title links back to the series; the reader breadcrumb
		// repeats the same link, so either selector is enough
		sel := doc.Find(`h1.reader-title a[href*="/manhwa/"]`).First()
		if sel.Length() == 0 {
			sel = doc.Find(`.reader-breadcrumb a[href*="/manhwa/"]`).First()
		}
		href := strings.TrimSpace(sel.AttrOr("href", ""))
		if href == "" {
			w.seriesErr = errors.New("webtoonoku: no series link on the chapter page (selector drift?)")
			return
		}
		w.seriesURL = webtoonokuResolveURL(u, href)
	})
	return w.seriesURL, w.seriesErr
}

// seriesDoc fetches and parses the series page once.
func (w *Webtoonoku) seriesDoc() (*goquery.Document, error) {
	w.docOnce.Do(func() {
		seriesURL, err := w.seriesURLFor()
		if err != nil {
			w.docErr = err
			return
		}
		body, err := http.Get(http.RequestParams{URL: seriesURL})
		if err != nil {
			w.docErr = err
			return
		}
		defer body.Close()

		w.doc, w.docErr = goquery.NewDocumentFromReader(body)
	})
	return w.doc, w.docErr
}

// FetchTitle fetches and returns the manga title.
func (w *Webtoonoku) FetchTitle() (string, error) {
	w.titleOnce.Do(func() {
		doc, err := w.seriesDoc()
		if err != nil {
			w.titleErr = err
			return
		}

		title := sanitizeTitle(doc.Find("h1.manga-title-main, h1").First().Text())
		if title == "" {
			// <title> is "{series} — OkuToon ..." / "{series} | OkuToon"
			raw := doc.Find("title").First().Text()
			for _, sep := range []string{" — ", " | ", " - "} {
				if i := strings.Index(raw, sep); i > 0 {
					title = sanitizeTitle(raw[:i])
					break
				}
			}
		}
		if title == "" {
			w.titleErr = errors.New("webtoonoku: no series title found (selector drift?)")
			return
		}
		w.title = title
	})
	return w.title, w.titleErr
}

// FetchChapters returns the chapters of the manga. The site renders the whole
// catalogue as `a.chapter-box[data-chapter]` rows inside `div#chapterList`,
// newest first. Rows are deduped by URL and SortOrder is assigned ascending by
// chapter number (the DOM order is the reverse) so bundled output keeps the
// reading order even when Chapter.Number ties.
func (w *Webtoonoku) FetchChapters() (chapters Filterables, errs []error) {
	doc, err := w.seriesDoc()
	if err != nil {
		return nil, []error{err}
	}

	seriesURL, err := w.seriesURLFor()
	if err != nil {
		return nil, []error{err}
	}
	baseURL, err := url.Parse(seriesURL)
	if err != nil {
		return nil, []error{err}
	}

	seen := map[string]bool{}
	doc.Find(`#chapterList a.chapter-box[href], .chapter-grid a.chapter-box[href]`).Each(func(i int, s *goquery.Selection) {
		href := strings.TrimSpace(s.AttrOr("href", ""))
		if href == "" || href == "#" {
			return
		}
		chapterURL := webtoonokuResolveURL(baseURL, href)
		if seen[chapterURL] {
			return
		}
		seen[chapterURL] = true

		label := sanitizeTitle(s.Find(".chapter-num, .chapter-title").First().Text())
		if label == "" {
			label = sanitizeTitle(s.Text())
		}

		number, ok := webtoonokuChapterNumber(s.AttrOr("data-chapter", ""))
		if !ok {
			number, ok = webtoonokuChapterNumber(href)
		}
		if !ok {
			// a row without a parsable number (notice/preview) is not a chapter
			return
		}

		chapters = append(chapters, &WebtoonokuChapter{
			Chapter: Chapter{
				Number: number,
				Title:  label,
			},
			URL: chapterURL,
		})
	})

	// the grid is newest first; hand the downloader an ascending SortOrder
	for i := len(chapters) - 1; i >= 0; i-- {
		order := len(chapters) - i
		if c, ok := chapters[i].(*WebtoonokuChapter); ok {
			c.SortOrder = float64(order)
		}
	}

	return chapters, errs
}

// FetchChapter fetches a chapter and its pages. Every page is a lazy
// `div#readerImages img[data-src]` (a handful of older chapters ship WebP from
// media.okutoon.com instead of JPEG from cdn-2.webtoon-oku.net); a relative or
// protocol-relative value is resolved against the chapter URL.
func (w *Webtoonoku) FetchChapter(f Filterable) (*Chapter, error) {
	mchap := f.(*WebtoonokuChapter)

	body, err := http.Get(http.RequestParams{URL: mchap.URL})
	if err != nil {
		return nil, err
	}
	defer body.Close()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, err
	}

	chapterURL, err := url.Parse(mchap.URL)
	if err != nil {
		return nil, err
	}

	pages := []Page{}
	doc.Find(`#readerImages img`).Each(func(i int, s *goquery.Selection) {
		raw := strings.TrimSpace(s.AttrOr("data-src", ""))
		if raw == "" {
			raw = strings.TrimSpace(s.AttrOr("src", ""))
		}
		// the lazy placeholder (no-image.svg / a data: URI) is not a page
		if raw == "" || strings.HasPrefix(raw, "data:") || strings.Contains(raw, "no-image") {
			return
		}
		pages = append(pages, Page{
			Number: int64(len(pages) + 1),
			URL:    webtoonokuResolveURL(chapterURL, raw),
		})
	})

	if len(pages) == 0 {
		return nil, fmt.Errorf("webtoonoku: chapter %q has no pages (selector drift or removed chapter?)", f.GetTitle())
	}

	return &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		SortOrder:  mchap.GetSortOrder(),
		PagesCount: int64(len(pages)),
		Language:   "tr",
		Pages:      pages,
	}, nil
}

// webtoonokuChapterNumber parses a chapter number out of a data-chapter value or
// a reader URL fragment. Decimals are read both as "498.5" and "498-5" (the
// slug form), the latter only when the dash follows the chapter marker so a
// series slug's own dashes are not mistaken for a decimal point.
func webtoonokuChapterNumber(raw string) (float64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	m := webtoonokuChapterNumRe.FindString(raw)
	if m == "" {
		return 0, false
	}
	number, err := strconv.ParseFloat(strings.ReplaceAll(m, "-", "."), 64)
	if err != nil || number < 0 {
		return 0, false
	}
	return number, true
}

// webtoonokuResolveURL turns a chapter-link or page-image reference into an
// absolute URL, tolerating protocol-relative, root-relative and plain relative
// forms (the two CDN hosts are rendered differently).
func webtoonokuResolveURL(base *url.URL, raw string) string {
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	if strings.HasPrefix(raw, "//") {
		return base.Scheme + ":" + raw
	}
	if strings.HasPrefix(raw, "/") {
		return base.Scheme + "://" + base.Host + raw
	}
	ref, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return base.ResolveReference(ref).String()
}
