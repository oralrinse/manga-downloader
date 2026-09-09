// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

// Mycomic is a grabber for mycomic.com (我的漫畫), a Laravel/Flux SSR comic
// site. The series page lists the comic's own chapters as a single JSON array
// serialised into a single-quoted Alpine `x-data` attribute (`chapters:
// [{"id","title"}...]`, newest-first); everything else on the page that looks
// like a chapter link belongs to a cross-series "latest updates" widget, so the
// list can't be scraped from <a> rows. The reader page embeds every page as an
// <img x-ref="page-N"> on the biccam.com CDN (src for the first few, lazy
// data-src for the rest), and biccam 403s any request without a mycomic.com
// referer - which the downloader already sends. The /chapters/{id} reader route
// itself sits behind a Cloudflare managed challenge that's passable but
// stochastic (fetchReaderHTML handles the referer/no-Accept profile and the
// retries). No browser needed; challenges elsewhere on the site are handled by
// the retry flag / optional proxy like any other site.
//
// It needs its own grabber instead of a PlainHTML selector because the chapter
// list only exists as that client-side JSON array, and because the chapter
// numbers live in Chinese titles ("第N話"/"第N话") that chapterNumberRe doesn't
// recognise.
type Mycomic struct {
	*Grabber
	title     string
	titleOnce sync.Once
	titleErr  error
	// source caches the raw series page HTML, fetched once and shared between
	// FetchTitle and FetchChapters (which would otherwise each re-fetch it)
	sourceOnce sync.Once
	source     string
	sourceErr  error
}

func NewMycomic(g *Grabber) *Mycomic {
	return &Mycomic{Grabber: g}
}

// MycomicChapter represents a Mycomic Chapter
type MycomicChapter struct {
	Chapter
	// id addresses the chapter reader page /chapters/{id}
	id string
}

// mycomicChapterItem mirrors one entry of the series page's `chapters: [...]`
// array. The site renders numbers as their full title ("第1話"), so there is no
// separate numeric field to trust.
type mycomicChapterItem struct {
	Id    int64  `json:"id"`
	Title string `json:"title"`
}

// mycomicBase is the canonical origin. The user may paste a www. URL, but
// biccam's hotlink check wants exactly the mycomic.com origin as referer, so
// every request (and the BaseUrl used as referer) goes through this origin.
const mycomicBase = "https://mycomic.com"

// mycomicSeriesIDRe pulls the comic id out of a series URL. Reader chapter URLs
// (/chapters/{id}) are deliberately not accepted: a chapter id is a different
// id-space than the comic id, so one can't be normalised into the other.
var mycomicSeriesIDRe = regexp.MustCompile(`/comics/(\d+)`)

// mycomicTitleRe reads the real series title out of og:title (the rendered
// <h1> is a client-side placeholder)
var mycomicTitleRe = regexp.MustCompile(`<meta[^>]*property="og:title"[^>]*content="([^"]*)"`)

// Test returns true if the URL is a mycomic.com series URL. It does no fetch
// (mycomic.com is occasionally behind an intermittent challenge, so matching
// cheaply on the host+path keeps an unrelated page from shadowing a site that
// would answer 403 right now).
func (m *Mycomic) Test() (bool, error) {
	u, err := url.Parse(m.URL)
	if err != nil {
		return false, err
	}
	switch strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") {
	case "mycomic.com":
	default:
		return false, nil
	}
	return mycomicSeriesIDRe.MatchString(u.Path), nil
}

// BaseUrl returns the canonical origin, used by the downloader as the image
// referer (see mycomicBase)
func (m *Mycomic) BaseUrl() string {
	return mycomicBase
}

// seriesURL returns the canonical series page URL for the URL the user passed
func (m *Mycomic) seriesURL() string {
	u, err := url.Parse(m.URL)
	if err == nil {
		if matches := mycomicSeriesIDRe.FindStringSubmatch(u.Path); len(matches) == 2 {
			return mycomicBase + "/comics/" + matches[1]
		}
	}
	return m.URL
}

// sourceText fetches the raw series page HTML once and returns it for both
// FetchTitle and FetchChapters. It has to be the raw bytes: the chapters JSON
// lives inside a single-quoted HTML attribute, and goquery's re-serialisation
// would re-escape its double quotes and corrupt the JSON before regexing.
func (m *Mycomic) sourceText() (string, error) {
	m.sourceOnce.Do(func() {
		m.source, m.sourceErr = http.GetText(http.RequestParams{URL: m.seriesURL()})
	})
	return m.source, m.sourceErr
}

// FetchTitle fetches and returns the manga title. The rendered <h1> is a
// client-side placeholder; the real title lives in og:title, which carries the
// site's own suffix ("暗影刺客世界 - MYCOMIC - 我的漫畫") to strip.
func (m *Mycomic) FetchTitle() (string, error) {
	m.titleOnce.Do(func() {
		src, err := m.sourceText()
		if err != nil {
			m.titleErr = err
			return
		}

		match := mycomicTitleRe.FindStringSubmatch(src)
		if len(match) != 2 {
			m.titleErr = errors.New("no og:title meta found in mycomic series page")
			return
		}
		title := match[1]
		if i := strings.Index(title, " - MYCOMIC"); i >= 0 {
			title = title[:i]
		}
		m.title = sanitizeTitle(title)
		if m.title == "" {
			m.titleErr = errors.New("no series title found in mycomic series page")
		}
	})
	return m.title, m.titleErr
}

// FetchChapters returns the chapters of the manga, parsed from the single
// `chapters: [...]` JSON array the series page embeds in its Alpine state. It
// is the only source of the comic's own chapter list: every <a href="/chapters/..."> row
// elsewhere on the page belongs to the cross-series "latest updates" widget.
func (m *Mycomic) FetchChapters() (chapters Filterables, errs []error) {
	src, err := m.sourceText()
	if err != nil {
		return nil, []error{err}
	}

	items, err := parseMycomicChapters(src)
	if err != nil {
		return nil, []error{err}
	}
	if len(items) == 0 {
		return nil, []error{errors.New("no chapters found in mycomic series page")}
	}

	// the array is newest-first; SortOrder runs upward from the oldest entry so
	// same-numbered entries (split parts) tie-break in reading order
	order := float64(len(items))
	for _, c := range items {
		number, ok := renrensmChapterNumber(c.Title)
		if !ok {
			// 番外/特別篇 entries carry no "第N話" number; skip them like every
			// other grabber skips unnumbered rows
			continue
		}
		chapters = append(chapters, &MycomicChapter{
			Chapter: Chapter{
				Number:    number,
				Title:     c.Title,
				SortOrder: order,
			},
			id: strconv.FormatInt(c.Id, 10),
		})
		order--
	}

	if len(chapters) == 0 {
		return nil, []error{errors.New("no numbered chapters found in mycomic series page")}
	}
	return chapters, errs
}

// parseMycomicChapters extracts the `chapters: [{id,title},...]` JSON array
// from a series page. The array sits in a single-quoted x-data attribute, so
// its double quotes are literal and a simple bracket scanner over the raw HTML
// yields valid JSON for json.Unmarshal (no JS execution needed). It returns an
// error when no array is found, and an empty slice (no error) when the array
// holds no entries.
func parseMycomicChapters(body string) ([]mycomicChapterItem, error) {
	i := strings.Index(body, "chapters:")
	if i < 0 {
		return nil, errors.New("no chapters array found in mycomic series page")
	}
	start := strings.IndexByte(body[i:], '[')
	if start < 0 {
		return nil, errors.New("no chapters array found in mycomic series page")
	}
	raw, err := jsonArrayLiteral(body[i+start:])
	if err != nil {
		return nil, err
	}
	if len(raw) <= 2 {
		return []mycomicChapterItem{}, nil
	}
	var items []mycomicChapterItem
	if err = json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("parsing mycomic chapters: %w", err)
	}
	return items, nil
}

// jsonArrayLiteral returns the bytes of the first JSON array literal at the
// start of s, tracking nesting depth and string literals so `]`/`[` inside a
// quoted title or a nested object don't end the scan early.
func jsonArrayLiteral(s string) ([]byte, error) {
	depth := 0
	inString := false
	escaped := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inString {
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return []byte(s[:i+1]), nil
			}
		}
	}
	return nil, errors.New("unterminated chapters array in mycomic series page")
}

// FetchChapter fetches a chapter and its pages. The reader page embeds every
// page as an <img x-ref="page-N">; the first few carry the real URL in src, the
// rest are lazily loaded and carry it in data-src instead. The images live on
// biccam.com, which 403s without a mycomic.com referer (the downloader sends
// site.BaseUrl(), overridden above to the canonical origin).
// fetchReaderHTML gets a reader page. The /chapters/{id} route answers an
// intermittent Cloudflare managed challenge (403 "Just a moment..."): it needs
// a mycomic.com referer (a browser's same-origin header when a chapter is
// clicked from the series page), and empirically passes far more often with no
// Accept header than with the default long image/avif list (17/20 vs 5-8/20
// from the same IP - see http.RequestParams.SkipDefaultAccept). It's still
// stochastic, so retry a few times before giving up - each attempt is an
// independent coin flip.
func (m *Mycomic) fetchReaderHTML(id string) (io.ReadCloser, error) {
	const attempts = 6
	var (
		body io.ReadCloser
		err  error
	)
	for i := 0; i < attempts; i++ {
		body, err = http.Get(http.RequestParams{
			URL:               mycomicBase + "/chapters/" + id,
			Referer:           m.seriesURL(),
			SkipDefaultAccept: true,
		})
		if err == nil {
			return body, nil
		}
		if !strings.Contains(err.Error(), "403") {
			// a persistent failure (404, DNS, ...) won't be fixed by retrying
			return nil, err
		}
		time.Sleep(time.Duration(400*(i+1)) * time.Millisecond)
	}
	return nil, err
}

func (m *Mycomic) FetchChapter(f Filterable) (*Chapter, error) {
	mchap := f.(*MycomicChapter)

	body, err := m.fetchReaderHTML(mchap.id)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, err
	}

	// every page is an <img x-ref="page-N">; the first few carry the real URL in
	// src, the rest are lazily loaded and carry it in data-src instead
	pages := []Page{}
	doc.Find(`img[x-ref^="page-"]`).Each(func(i int, s *goquery.Selection) {
		img := strings.TrimSpace(s.AttrOr("data-src", s.AttrOr("src", "")))
		if img == "" {
			return
		}
		pages = append(pages, Page{
			Number: int64(len(pages) + 1),
			URL:    img,
		})
	})

	if len(pages) == 0 {
		return nil, fmt.Errorf("chapter %q has no pages (fee/premium locked?)", f.GetTitle())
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
