// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

// LeerCapitulo is a grabber for leercapitulo.co (Spanish scanlation site).
//
// Both pages are server-rendered: the series page carries the whole chapter
// list as a.lc-chapter-row rows (newest first, no pagination, no AJAX) and the
// reader page carries every page image as img[data-src] inside main#lcPages.
// The adapter therefore performs exactly one plain GET per page and never
// launches a browser. Reader URLs (/leer/<id>/<slug>/<num>/) are accepted but
// normalized to their series page, the only page that has the title and the
// full chapter list.
//
// Missing chapters are answered with a 301 to the series page (not a 404), so
// a reader response that has no #lcPages but does have #chapterList is
// reported as "chapter not available", while any other unexpected shape is
// reported as a markup change. Both errors are distinct so an empty result can
// never be mistaken for a valid one.
type LeerCapitulo struct {
	*Grabber
	doc *goquery.Document
}

func NewLeerCapitulo(g *Grabber) *LeerCapitulo {
	return &LeerCapitulo{Grabber: g}
}

// LeerCapituloChapter represents a LeerCapitulo Chapter
type LeerCapituloChapter struct {
	Chapter
	URL string
	// Date is the publication date shown next to the chapter number
	// (span.d, YYYY-MM-DD). No consumer uses it yet; it is kept so the row's
	// data is not silently dropped while it is being read.
	Date string
}

const (
	// leerCapituloTitleSelector is the new template's title; the fallback is
	// the h1.h3 class-only shape.
	leerCapituloTitleSelector         = "article.lc-panel h1"
	leerCapituloTitleFallbackSelector = "h1.h3"

	leerCapituloChapterContainer     = "div#chapterList"
	leerCapituloChapterRowSelector   = "a.lc-chapter-row"
	leerCapituloChapterLabelSelector = "span.n"
	leerCapituloChapterDateSelector  = "span.d"
	// leerCapituloChapterCountSelector is the "N disponibles" label shown
	// next to the "Capitulos" heading.
	leerCapituloChapterCountSelector = "span.lc-more"

	leerCapituloPagesContainer = "main#lcPages"
	leerCapituloImageSelector  = "main#lcPages img"
)

// leerCapituloImageAttrs is the attribute chain for page images. data-src is
// what the live reader uses; data-original is kept for older chapters and src
// is the last resort.
var leerCapituloImageAttrs = []string{"data-src", "data-original", "src"}

var (
	// leerCapituloHostRe accepts the canonical www host and the apex host.
	leerCapituloHostRe = regexp.MustCompile(`(?i)^(?:www\.)?leercapitulo\.co$`)
	// leerCapituloSeriesPathRe is the only readable series shape:
	// /manga/<id>/<slug>/, with the trailing slash optional.
	leerCapituloSeriesPathRe = regexp.MustCompile(`^/manga/[a-z0-9]+/[a-z0-9._-]+/?$`)
	// leerCapituloReaderPathRe is the reader shape:
	// /leer/<id>/<slug>/<num>/, where <num> may be decimal (19.1).
	leerCapituloReaderPathRe = regexp.MustCompile(`^/leer/([a-z0-9]+)/([a-z0-9._-]+)/([0-9]+(?:\.[0-9]+)?)/?$`)
	// leerCapituloCountRe extracts N from the "N disponibles" label.
	leerCapituloCountRe = regexp.MustCompile(`(?i)([0-9]+)\s+disponibles?`)
	// leerCapituloLoadMoreRe detects a load-more/pagination control inside
	// the chapter container: reading only its first screen would silently
	// truncate the list.
	leerCapituloLoadMoreRe = regexp.MustCompile(`(?i)(cargar|m[áa]s|siguiente|ver todo|load more|show more)`)
)

var (
	// errLeerCapituloChapterUnavailable reports a reader URL whose chapter
	// does not exist: the site redirects it to the series page, so the
	// response has a chapter list but no reader container.
	errLeerCapituloChapterUnavailable = errors.New("leercapitulo: chapter not available (site redirects missing chapters to the series page)")
	// errLeerCapituloMarkupChanged reports a page that does not match the
	// frozen markup contract: the site changed or the response was blocked.
	// It is deliberately different from the missing-chapter error.
	errLeerCapituloMarkupChanged = errors.New("leercapitulo: page markup changed")
)

// Test returns true if the URL is a leercapitulo.co series or reader URL.
func (m *LeerCapitulo) Test() (bool, error) {
	u, err := url.Parse(strings.TrimSpace(m.URL))
	if err != nil {
		return false, nil
	}

	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return false, nil
	}

	if !leerCapituloHostRe.MatchString(u.Hostname()) {
		return false, nil
	}

	return leerCapituloSeriesPathRe.MatchString(u.Path) ||
		leerCapituloReaderPathRe.MatchString(u.Path), nil
}

// seriesURL returns the /manga/<id>/<slug>/ page for the URL the user passed.
// A reader (/leer/...) URL is rewritten to its series page; anything else is
// returned unchanged.
func (m *LeerCapitulo) seriesURL() (string, error) {
	u, err := url.Parse(m.URL)
	if err != nil {
		return "", err
	}

	if mm := leerCapituloReaderPathRe.FindStringSubmatch(u.Path); mm != nil {
		u.Path = "/manga/" + mm[1] + "/" + mm[2] + "/"
		u.RawQuery = ""
		u.Fragment = ""
	}

	return u.String(), nil
}

// fetchDoc fetches and caches the manga series page. Reader URLs are
// normalized first: the reader page has neither the title nor the chapter
// list.
func (m *LeerCapitulo) fetchDoc() (*goquery.Document, error) {
	if m.doc != nil {
		return m.doc, nil
	}

	pageURL, err := m.seriesURL()
	if err != nil {
		return nil, err
	}

	body, err := http.Get(http.RequestParams{
		URL: pageURL,
	})
	if err != nil {
		return nil, err
	}
	defer body.Close()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, fmt.Errorf("leercapitulo: cannot parse %s: %w", pageURL, err)
	}
	m.doc = doc

	return doc, nil
}

// FetchTitle fetches and returns the manga title
func (m *LeerCapitulo) FetchTitle() (string, error) {
	doc, err := m.fetchDoc()
	if err != nil {
		return "", err
	}

	for _, sel := range []string{leerCapituloTitleSelector, leerCapituloTitleFallbackSelector} {
		if h1 := doc.Find(sel).First(); h1.Length() > 0 {
			if title := sanitizeTitle(h1.Text()); title != "" {
				return title, nil
			}
		}
	}

	pageURL, err := m.seriesURL()
	if err != nil {
		return "", err
	}

	return "", fmt.Errorf(
		"%w: %s has no title (selectors %q and %q matched no non-empty text)",
		errLeerCapituloMarkupChanged, pageURL,
		leerCapituloTitleSelector, leerCapituloTitleFallbackSelector,
	)
}

// FetchChapters returns every chapter of the manga. The list is read in one
// request and kept whole: no cap, no MaxChapters break, no chapter-number
// dedupe (only duplicate DOM hrefs are dropped).
func (m *LeerCapitulo) FetchChapters() (chapters Filterables, errs []error) {
	doc, err := m.fetchDoc()
	if err != nil {
		return nil, []error{err}
	}

	pageURL, err := m.seriesURL()
	if err != nil {
		return nil, []error{err}
	}

	container := doc.Find(leerCapituloChapterContainer)
	if container.Length() == 0 {
		return nil, []error{fmt.Errorf(
			"%w: %s has no chapter container %q",
			errLeerCapituloMarkupChanged, pageURL, leerCapituloChapterContainer,
		)}
	}

	// If the site ever switches to "first screen + load more", fail instead of
	// silently reading a partial list.
	if control := container.Find("button, a[href*='page'], a[role='button']").FilterFunction(
		func(_ int, s *goquery.Selection) bool {
			return leerCapituloLoadMoreRe.MatchString(collapseSpace(s.Text()))
		},
	); control.Length() > 0 {
		return nil, []error{fmt.Errorf(
			"%w: %s now paginates (%q); refusing to read a partial chapter list",
			errLeerCapituloMarkupChanged, pageURL, collapseSpace(control.First().Text()),
		)}
	}

	rows := container.Find(leerCapituloChapterRowSelector)
	if rows.Length() == 0 {
		return nil, []error{fmt.Errorf(
			"%w: %s has no chapter rows under %q",
			errLeerCapituloMarkupChanged, pageURL, leerCapituloChapterContainer,
		)}
	}

	base, err := url.Parse(pageURL)
	if err != nil {
		return nil, []error{err}
	}

	var rowErrs []error
	skipped := 0
	seen := make(map[string]bool, rows.Length())
	rows.Each(func(i int, s *goquery.Selection) {
		href := strings.TrimSpace(s.AttrOr("href", ""))
		if href == "" {
			rowErrs = append(rowErrs, fmt.Errorf(
				"%w: %s chapter row %d has no href",
				errLeerCapituloMarkupChanged, pageURL, i,
			))
			return
		}

		label := collapseSpace(s.Find(leerCapituloChapterLabelSelector).Text())

		number, ok := parseChapterNumber(label)
		if label == "" || !ok {
			// The label is missing or not a number: the URL's last segment is
			// the documented fallback ("Capitulo 519.5" is also /.../519.5/).
			number, ok = leerCapituloNumberFromURL(href)
		}
		if !ok {
			if !strings.Contains(href, "/leer/") {
				// Announcement/banner row: not a chapter, so it is not a
				// parse failure either.
				skipped++
				return
			}
			rowErrs = append(rowErrs, fmt.Errorf(
				"%w: %s chapter row %d has no parsable number (label %q, href %q)",
				errLeerCapituloMarkupChanged, pageURL, i, label, href,
			))
			return
		}

		ref, err := url.Parse(href)
		if err != nil {
			rowErrs = append(rowErrs, fmt.Errorf(
				"%w: %s chapter row %d has an unusable href %q: %v",
				errLeerCapituloMarkupChanged, pageURL, i, href, err,
			))
			return
		}
		full := base.ResolveReference(ref).String()
		if seen[full] {
			return
		}
		seen[full] = true

		chapters = append(chapters, &LeerCapituloChapter{
			Chapter: Chapter{
				Number:    number,
				Title:     sanitizeTitle(label),
				SortOrder: float64(i),
			},
			URL:  full,
			Date: collapseSpace(s.Find(leerCapituloChapterDateSelector).Text()),
		})
	})

	if len(rowErrs) > 0 {
		return nil, rowErrs
	}

	if len(chapters) == 0 {
		return nil, []error{fmt.Errorf(
			"%w: %s has %d chapter rows but none is a chapter",
			errLeerCapituloMarkupChanged, pageURL, rows.Length(),
		)}
	}

	// The site advertises the chapter count next to the list heading. A list
	// shorter than advertised (beyond the non-chapter rows we knowingly
	// skipped) means the page is truncated: fail instead of returning a
	// silently incomplete chapter list.
	if declared, ok := leerCapituloDeclaredChapters(container); ok && declared > len(chapters) {
		if declared-len(chapters) > skipped {
			return nil, []error{fmt.Errorf(
				"%w: %s advertises %d chapters but only %d parsed (+%d non-chapter rows); refusing a truncated list",
				errLeerCapituloMarkupChanged, pageURL, declared, len(chapters), skipped,
			)}
		}
	}

	return chapters, nil
}

// leerCapituloDeclaredChapters returns the "N disponibles" count advertised
// next to the chapter list, if the page shows one.
func leerCapituloDeclaredChapters(container *goquery.Selection) (int, bool) {
	section := container.Parent()
	if section.Length() == 0 {
		section = container
	}

	declared, found := 0, false
	section.Find(leerCapituloChapterCountSelector).EachWithBreak(func(_ int, s *goquery.Selection) bool {
		mm := leerCapituloCountRe.FindStringSubmatch(collapseSpace(s.Text()))
		if mm == nil {
			return true
		}
		n, err := strconv.Atoi(mm[1])
		if err != nil {
			return true
		}
		declared, found = n, true
		return false
	})

	return declared, found
}

// leerCapituloNumberFromURL parses the chapter number from the last segment of
// a chapter href ("/leer/<id>/<slug>/519.5/" -> 519.5).
func leerCapituloNumberFromURL(href string) (float64, bool) {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return 0, false
	}

	path := strings.TrimSuffix(u.Path, "/")
	segment := path[strings.LastIndex(path, "/")+1:]
	if segment == "" {
		return 0, false
	}

	number, err := strconv.ParseFloat(segment, 64)
	if err != nil {
		return 0, false
	}

	return number, true
}

// FetchChapter fetches the chapter reader page with a plain GET (the page
// images are already in the initial HTML, so no browser is needed) and
// extracts its pages.
func (m *LeerCapitulo) FetchChapter(f Filterable) (*Chapter, error) {
	chap, ok := f.(*LeerCapituloChapter)
	if !ok {
		return nil, fmt.Errorf("leercapitulo: unexpected chapter type %T", f)
	}

	body, err := http.Get(http.RequestParams{
		URL:     chap.URL,
		Referer: m.BaseUrl(),
	})
	if err != nil {
		return nil, err
	}
	defer body.Close()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, fmt.Errorf("leercapitulo: cannot parse %s: %w", chap.URL, err)
	}

	if doc.Find(leerCapituloPagesContainer).Length() == 0 {
		// Nonexistent chapters are 301-redirected to the series page, which
		// has the chapter list but no reader container. Any other shape is a
		// markup change, not a missing chapter.
		if doc.Find(leerCapituloChapterContainer).Length() > 0 {
			return nil, fmt.Errorf("%w: %s", errLeerCapituloChapterUnavailable, chap.URL)
		}
		return nil, fmt.Errorf(
			"%w: %s has no reader container %q and no series chapter list",
			errLeerCapituloMarkupChanged, chap.URL, leerCapituloPagesContainer,
		)
	}

	chapter := &Chapter{
		Title:    f.GetTitle(),
		Number:   f.GetNumber(),
		Language: "es",
	}

	images := doc.Find(leerCapituloImageSelector)
	seen := make(map[string]bool, images.Length())
	var parseErr error
	images.Each(func(_ int, s *goquery.Selection) {
		var src string
		for _, attr := range leerCapituloImageAttrs {
			if v := strings.TrimSpace(s.AttrOr(attr, "")); v != "" {
				src = v
				break
			}
		}
		if src == "" || isPlaceholderImageURL(src) {
			return
		}

		if strings.HasPrefix(src, "//") {
			src = "https:" + src
		}
		if !strings.HasPrefix(src, "http://") && !strings.HasPrefix(src, "https://") {
			ref, err := url.Parse(src)
			if err != nil {
				if parseErr == nil {
					parseErr = fmt.Errorf("page image %q: %w", src, err)
				}
				return
			}
			pageURL, err := url.Parse(chap.URL)
			if err != nil {
				if parseErr == nil {
					parseErr = fmt.Errorf("chapter URL %q: %w", chap.URL, err)
				}
				return
			}
			src = pageURL.ResolveReference(ref).String()
		}

		if seen[src] {
			return
		}
		seen[src] = true

		chapter.Pages = append(chapter.Pages, Page{
			Number: int64(len(chapter.Pages) + 1),
			URL:    src,
		})
	})

	if parseErr != nil {
		return nil, fmt.Errorf(
			"%w: %s has an unparsable page image URL: %v (selector %q)",
			errLeerCapituloMarkupChanged, chap.URL, parseErr, leerCapituloImageSelector,
		)
	}

	if len(chapter.Pages) == 0 {
		return nil, fmt.Errorf(
			"%w: %s has no page images (selector %q matched %d img)",
			errLeerCapituloMarkupChanged, chap.URL, leerCapituloImageSelector, images.Length(),
		)
	}
	chapter.PagesCount = int64(len(chapter.Pages))

	return chapter, nil
}
