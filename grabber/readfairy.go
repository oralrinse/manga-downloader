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

// ReadFairy is a grabber for the readfairytail.com network, which runs the
// same Next-style template on four domains and their ww<number> mirrors:
//
//	readfairytail.com     -> ww9.readfairytail.com
//	read7deadlysins.com   -> ww8.read7deadlysins.com
//	readjujutsukaisen.com -> ww6.readjujutsukaisen.com
//	readkingdom.com       -> ww6.readkingdom.com
//
// The series page (/manga/<slug>/) is server-rendered and lists every chapter
// as a /chapter/<slug>-chapter-<n>/ anchor; the reader page embeds the pages as
// img.js-page nodes whose real URL is in data-src for lazy images and in src
// for the first one. No browser, pagination, cookie or API request is involved.
//
// It needs its own grabber instead of a PlainHTML selector because the reader
// page repeats every page inside <noscript> and hides the lazy ones behind a
// data: URI placeholder, and because the chapter list carries the same URL
// twice (title anchor + "Read" button).
type ReadFairy struct {
	*Grabber
	title     string
	titleOnce sync.Once
	titleErr  error
	// the series page is fetched once and shared between FetchTitle and
	// FetchChapters, which would otherwise each re-fetch it
	docOnce    sync.Once
	doc        *goquery.Document
	docErr     error
	seriesURL  string
	seriesOnce sync.Once
	seriesErr  error
}

func NewReadFairy(g *Grabber) *ReadFairy {
	return &ReadFairy{Grabber: g}
}

// ReadFairyChapter represents a ReadFairy chapter
type ReadFairyChapter struct {
	Chapter
	URL string
}

// readFairyHostRe matches the four base domains, with or without a www. or
// ww<number>. prefix. Matching the whole hostname keeps lookalikes such as
// readfairytail.com.evil.io out.
var readFairyHostRe = regexp.MustCompile(`^(?:www\.|ww\d+\.)?(?:readfairytail\.com|read7deadlysins\.com|readjujutsukaisen\.com|readkingdom\.com)$`)

// readFairySeriesRe matches the series route ("/manga/{slug}").
var readFairySeriesRe = regexp.MustCompile(`^/manga/[a-z0-9][a-z0-9-]*/?$`)

// readFairyChapterRe matches the reader route ("/chapter/{slug}-chapter-{n}").
// Dots and hyphens are both allowed in the slug because the site spells the
// same decimal chapter as "chapter-082-5" in the URL and "Chapter 82.5" in the
// title.
var readFairyChapterRe = regexp.MustCompile(`^/chapter/[a-z0-9][a-z0-9.-]*/?$`)

// readFairyChapterSuffixRe strips the "-chapter-<number>" tail from a reader
// slug to recover the series slug.
var readFairyChapterSuffixRe = regexp.MustCompile(`-chapter-(\d+(?:[.-]\d+)?)/?$`)

// Test returns true for the readfairytail network. Apex and mirror hosts are
// both accepted, but only series and reader URLs: the homepage and the plain
// listings carry no chapter list, so accepting them would only fail later.
func (m *ReadFairy) Test() (bool, error) {
	u, err := url.Parse(m.URL)
	if err != nil {
		return false, err
	}
	if !readFairyHostRe.MatchString(strings.ToLower(u.Hostname())) {
		return false, nil
	}
	if !readFairySeriesRe.MatchString(u.Path) && !readFairyChapterRe.MatchString(u.Path) {
		return false, nil
	}
	return true, nil
}

// seriesURLFor returns the series page URL for the URL the user passed: a
// /manga/{slug} URL is used as-is, while a /chapter/{slug}-chapter-{n} reader
// URL is resolved back to /manga/{slug}/. The chapter page has no reliable
// "current series" link (its navigation lists many unrelated series), so the
// slug is derived from the reader URL itself.
func (m *ReadFairy) seriesURLFor() (string, error) {
	m.seriesOnce.Do(func() {
		u, err := url.Parse(m.URL)
		if err != nil {
			m.seriesErr = err
			return
		}
		base := u.Scheme + "://" + u.Host
		path := strings.TrimSuffix(u.Path, "/")
		if readFairySeriesRe.MatchString(u.Path) {
			m.seriesURL = base + path + "/"
			return
		}
		if !readFairyChapterRe.MatchString(u.Path) {
			m.seriesErr = fmt.Errorf("readfairy: %q is neither a /manga/ nor a /chapter/ url", m.URL)
			return
		}
		loc := readFairyChapterSuffixRe.FindStringIndex(path)
		if loc == nil {
			m.seriesErr = fmt.Errorf("readfairy: cannot derive the series from %q (no -chapter-<n> suffix)", m.URL)
			return
		}
		slug := strings.TrimPrefix(path[:loc[0]], "/chapter/")
		if slug == "" {
			m.seriesErr = fmt.Errorf("readfairy: cannot derive the series from %q", m.URL)
			return
		}
		m.seriesURL = base + "/manga/" + slug + "/"
	})
	return m.seriesURL, m.seriesErr
}

// seriesDoc fetches and parses the series page once.
func (m *ReadFairy) seriesDoc() (*goquery.Document, error) {
	m.docOnce.Do(func() {
		seriesURL, err := m.seriesURLFor()
		if err != nil {
			m.docErr = err
			return
		}
		body, err := http.Get(http.RequestParams{URL: seriesURL})
		if err != nil {
			m.docErr = err
			return
		}
		defer body.Close()

		m.doc, m.docErr = goquery.NewDocumentFromReader(body)
	})
	return m.doc, m.docErr
}

// FetchTitle fetches and returns the manga title. The series page has two
// <h1>s: the banner ("Read Fairy Tail & Eden's Zero &amp; Dead Rock Manga
// Online") and the series title in h1.my-3 ("Fairy Tail"); the class is the
// template-wide marker for the latter on all four domains. The <title> tag is
// only a fallback because some series add a suffix to it (kingdom:
// "Kingdom | Read Kingdom Manga Online").
func (m *ReadFairy) FetchTitle() (string, error) {
	m.titleOnce.Do(func() {
		doc, err := m.seriesDoc()
		if err != nil {
			m.titleErr = err
			return
		}

		title := sanitizeTitle(doc.Find("h1.my-3").First().Text())
		if title == "" {
			// the series h1 follows the banner one in document order
			title = sanitizeTitle(doc.Find("h1").Last().Text())
		}
		if title == "" {
			title = sanitizeTitle(doc.Find("title").First().Text())
			if i := strings.Index(title, " | "); i > 0 {
				title = sanitizeTitle(title[:i])
			}
		}
		if title == "" {
			m.titleErr = errors.New("readfairy: no series title found (selector drift?)")
			return
		}
		m.title = title
	})
	return m.title, m.titleErr
}

// FetchChapters returns the chapters of the manga. The list lives in the
// series page's div.bg-bg-secondary rows, each of which links the same reader
// URL twice (title anchor + "Read" button); duplicates are collapsed by their
// path, keeping the title anchor's text and the site's newest-first order in
// Chapter.SortOrder.
func (m *ReadFairy) FetchChapters() (chapters Filterables, errs []error) {
	doc, err := m.seriesDoc()
	if err != nil {
		return nil, []error{err}
	}

	seriesURL, err := m.seriesURLFor()
	if err != nil {
		return nil, []error{err}
	}
	baseURL, err := url.Parse(seriesURL)
	if err != nil {
		return nil, []error{err}
	}

	// Restrict to the chapter-list rows: the page's navigation also links
	// chapter-shaped URLs that are not part of the series (e.g. kingdom's
	// "History Spoilers" menu entry). Fall back to every chapter anchor if the
	// theme drops that class.
	rows := doc.Find(`div.bg-bg-secondary a[href*="/chapter/"]`)
	if rows.Length() == 0 {
		rows = doc.Find(`a[href*="/chapter/"]`)
	}

	seen := map[string]bool{}
	order := 0
	rows.Each(func(i int, s *goquery.Selection) {
		href := strings.TrimSpace(s.AttrOr("href", ""))
		if href == "" || href == "#" {
			return
		}
		ref, err := url.Parse(href)
		if err != nil || !readFairyChapterRe.MatchString(ref.Path) {
			return
		}

		title := sanitizeTitle(s.Text())
		number, ok := parseChapterNumber(title)
		if !ok {
			// the "Read" button repeats the URL with no number in its text;
			// the title anchor comes first, so this only matters if the theme
			// reorders them
			number, ok = readFairyChapterNumberFromPath(ref.Path)
		}
		if !ok {
			// unnumbered rows (previews, notices) are not chapters
			return
		}

		key := strings.TrimSuffix(ref.Path, "/")
		if seen[key] {
			// the "Read" button repeats the title anchor's URL; the first one
			// already carries the numbered title
			return
		}
		seen[key] = true

		order++
		chapters = append(chapters, &ReadFairyChapter{
			Chapter: Chapter{
				Number:    number,
				Title:     title,
				SortOrder: float64(order),
			},
			URL: readFairyResolveURL(baseURL, href),
		})
	})

	return chapters, errs
}

// FetchChapter fetches a chapter and its pages. Every page is an img.js-page;
// lazy ones carry a data: URI in src and the real URL in data-src, while the
// first one and the <noscript> copies carry it in src. data-src wins, data:
// URIs are skipped and duplicates are dropped while keeping document order.
func (m *ReadFairy) FetchChapter(f Filterable) (*Chapter, error) {
	mchap := f.(*ReadFairyChapter)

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
	seen := map[string]bool{}
	doc.Find(`img.js-page`).Each(func(i int, s *goquery.Selection) {
		raw := strings.TrimSpace(s.AttrOr("data-src", ""))
		if raw == "" {
			raw = strings.TrimSpace(s.AttrOr("src", ""))
		}
		if raw == "" || strings.HasPrefix(raw, "data:") {
			return
		}
		pageURL := readFairyResolveURL(chapterURL, raw)
		if seen[pageURL] {
			return
		}
		seen[pageURL] = true
		pages = append(pages, Page{
			Number: int64(len(pages) + 1),
			URL:    pageURL,
		})
	})

	if len(pages) == 0 {
		// a numbered chapter that yields no pages is broken (selector drift,
		// or the CDN moved and the reader renders a placeholder instead)
		return nil, fmt.Errorf("readfairy: chapter %q has no pages (selector drift or premium lock?)", f.GetTitle())
	}

	return &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		SortOrder:  mchap.GetSortOrder(),
		PagesCount: int64(len(pages)),
		Language:   "en",
		Pages:      pages,
	}, nil
}

// readFairyChapterNumberFromPath extracts the chapter number from a reader
// path such as /chapter/fairy-tail-chapter-545/ or
// /chapter/fairy-tail-chapter-082-5/, where a hyphen stands in for the decimal
// point. It is only a fallback for rows whose visible text carries no number.
func readFairyChapterNumberFromPath(path string) (float64, bool) {
	loc := readFairyChapterSuffixRe.FindStringSubmatch(path)
	if len(loc) < 2 {
		return 0, false
	}
	raw := strings.Replace(loc[1], "-", ".", 1)
	number, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

// readFairyResolveURL turns a chapter-link or page-image reference into an
// absolute URL: protocol-relative, root-relative and plain relative forms are
// all tolerated, since the four mirrors render the same markup on different
// hosts.
func readFairyResolveURL(base *url.URL, raw string) string {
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
