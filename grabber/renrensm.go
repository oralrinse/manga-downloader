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

// Renrensm is a grabber for renrensm.org (人人涩漫). The series page is plain
// server-rendered HTML listing every chapter, and the reader page embeds every
// page as an <img class="lazyload" data-original="..."> with a real CDN URL on
// pic{a,b}.18senlin.xyz - no browser, no pagination, no javascript needed; the
// images download over plain HTTP with the site as referer.
//
// It needs its own grabber instead of a PlainHTML selector because chapter
// numbers live in Chinese titles ("第4话"), which chapterNumberRe doesn't
// recognise - same reason as baozimh.
type Renrensm struct {
	*Grabber
	title     string
	titleOnce sync.Once
	titleErr  error
	// the parsed series page is fetched once and shared between FetchTitle and
	// FetchChapters, which would otherwise each re-fetch the same page
	docOnce sync.Once
	doc     *goquery.Document
	docErr  error
}

func NewRenrensm(g *Grabber) *Renrensm {
	return &Renrensm{Grabber: g}
}

// RenrensmChapter represents a Renrensm Chapter
type RenrensmChapter struct {
	Chapter
	URL string
}

// renrensmChapterNumberRe extracts the chapter number from the start of a
// Chinese chapter title. Most series use "第N话" ("第4话", "第01话"), others
// "第N章" with a split-part suffix ("第01章-上"); both put the number right
// after an optional 第. Go's regexp is RE2, so the date check below is done in
// code instead of a lookahead.
var renrensmChapterNumberRe = regexp.MustCompile(`^(?:第\s*)?(\d+(?:\.\d+)?)`)

// renrensmChapterNumber parses the chapter number off a title, returning false
// for entries without one. That includes 预告篇 (preview) entries and any
// launch notices that begin with a digit but are followed by a date unit
// ("7月18號正式上線！") rather than a chapter title.
func renrensmChapterNumber(text string) (float64, bool) {
	match := renrensmChapterNumberRe.FindStringSubmatch(text)
	if len(match) == 0 {
		return 0, false
	}
	// a number followed straight by 月/年/日 is a date, not a chapter number;
	// everything else that matched is fine
	if rest := text[len(match[0]):]; strings.HasPrefix(rest, "月") || strings.HasPrefix(rest, "年") || strings.HasPrefix(rest, "日") {
		return 0, false
	}
	number, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

// Test returns true if the URL points at renrensm.org (or its renrensm.com
// alias, which serves the same site - both show up in the site's own
// sitemaps). Matching the hostname (after stripping "www.") rather than a
// substring keeps a lookalike like "renrensm.org.evil.io" from matching.
func (m *Renrensm) Test() (bool, error) {
	u, err := url.Parse(m.URL)
	if err != nil {
		return false, err
	}
	switch strings.TrimPrefix(u.Hostname(), "www.") {
	case "renrensm.org", "renrensm.com":
		return true, nil
	}
	return false, nil
}

// seriesURL returns the series page URL for the URL the user passed. Series
// pages are /man-hua-yu-edu/{id}.html, one level above the chapter pages
// (/man-hua-yu-edu/{id}/{hash}.html), so a chapter URL pasted into the CLI
// (e.g. one copied straight from a reader) is normalised to its series page,
// which is the page that lists the chapters.
func (m *Renrensm) seriesURL() string {
	u, err := url.Parse(m.URL)
	if err != nil {
		return m.URL
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) > 2 && strings.HasSuffix(parts[len(parts)-1], ".html") {
		parts = parts[:len(parts)-1]
		// the series page is {base}/{category}/{id}.html: the id segment needs
		// its .html extension back after the chapter hash was stripped
		if !strings.HasSuffix(parts[len(parts)-1], ".html") {
			parts[len(parts)-1] += ".html"
		}
		u.Path = "/" + strings.Join(parts, "/")
		return u.String()
	}
	return m.URL
}

// FetchTitle fetches and returns the manga title
func (m *Renrensm) FetchTitle() (string, error) {
	m.titleOnce.Do(func() {
		doc, err := m.seriesDoc()
		if err != nil {
			m.titleErr = err
			return
		}

		// the <h1 class="title"> is the series title ("邻家三姐妹"); it's the
		// only h1.title on the page, but scope with First() anyway
		m.title = sanitizeTitle(doc.Find("h1.title").First().Text())
		if m.title == "" {
			m.titleErr = errors.New("no series title found (selector drift?)")
		}
	})
	return m.title, m.titleErr
}

// seriesDoc fetches and parses the series page once, then hands the same
// document to FetchTitle and FetchChapters instead of each fetching the page.
func (m *Renrensm) seriesDoc() (*goquery.Document, error) {
	m.docOnce.Do(func() {
		body, err := http.Get(http.RequestParams{
			URL: m.seriesURL(),
		})
		if err != nil {
			m.docErr = err
			return
		}
		defer body.Close()

		m.doc, m.docErr = goquery.NewDocumentFromReader(body)
	})
	return m.doc, m.docErr
}

// FetchChapters returns the chapters of the manga
func (m *Renrensm) FetchChapters() (chapters Filterables, errs []error) {
	doc, err := m.seriesDoc()
	if err != nil {
		return nil, []error{err}
	}

	// The chapter list is rendered twice in two ul.content_playlist containers
	// (a preview strip and the full list), each carrying the same rows, so rows
	// are deduped by URL. Split chapters ("第01章-上"/"第01章-中"/"第01章-下")
	// share a number; their position in the listing is the site's own reading
	// order, and feeds Chapter.SortOrder so Filterables.SortByNumber breaks the
	// tie deterministically (sort.Slice is unstable).
	seen := map[string]bool{}
	order := 0
	doc.Find(`ul.content_playlist a[href]`).Each(func(i int, s *goquery.Selection) {
		title := sanitizeTitle(s.Text())

		number, ok := renrensmChapterNumber(title)
		if !ok {
			// 预告篇 (preview) entries carry no "第N话" number; skip them like
			// PlainHTML skips non-chapter rows
			return
		}

		u := s.AttrOr("href", "")
		if u == "" || u == "#" {
			return
		}
		// hrefs are root-relative (/man-hua-yu-edu/{id}/{hash}.html) but
		// tolerate an absolute one if the markup ever changes
		if !strings.HasPrefix(u, "http") {
			u = m.BaseUrl() + u
		}
		if seen[u] {
			return
		}
		seen[u] = true

		order++
		chapters = append(chapters, &RenrensmChapter{
			Chapter{
				Number:    number,
				Title:     title,
				SortOrder: float64(order),
			},
			u,
		})
	})

	return
}

// FetchChapter fetches a chapter and its pages. Reader pages embed every page
// as a plain <img class="lazyload" data-original="...">; the only other img on
// the page is a tracking pixel without data-original, so the attribute is the
// discriminator.
func (m *Renrensm) FetchChapter(f Filterable) (*Chapter, error) {
	mchap := f.(*RenrensmChapter)

	body, err := http.Get(http.RequestParams{
		URL: mchap.URL,
	})
	if err != nil {
		return nil, err
	}
	defer body.Close()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, err
	}

	pages := []Page{}
	doc.Find(`img.lazyload[data-original]`).Each(func(i int, s *goquery.Selection) {
		img := strings.TrimSpace(s.AttrOr("data-original", ""))
		if img == "" {
			return
		}
		pages = append(pages, Page{
			Number: int64(len(pages) + 1),
			URL:    img,
		})
	})

	if len(pages) == 0 {
		// the chapter list skips 预告篇, so a numbered chapter that yields no
		// pages is broken (premium locked, or selector drift) - fail loudly
		// instead of silently producing an empty archive
		return nil, fmt.Errorf("chapter %q has no pages (premium/early-access locked?)", f.GetTitle())
	}

	return &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		SortOrder:  mchap.GetSortOrder(),
		PagesCount: int64(len(pages)),
		Language:   "zh",
		Pages:      pages,
	}, nil
}
