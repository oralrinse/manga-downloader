// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/browser"
	"github.com/elboletaire/manga-downloader/http"
)

// Mangapark is a grabber for mangapark1.com (mangapark.page redirects to it
// since Nov 2026; mangapark.to answers 523 from Cloudflare, i.e. dead origin).
// The current site still exposes the two things this grabber depends on: the
// series page carries the slug in `window.comicSlug` and the title in
// `<h1 itemprop="name">`, and `/get-chapter-list?slug=...` still returns the
// complete chapter list as JSON. Chapter URLs moved from `/series/{slug}/...`
// to `/read/{slug}/...`; the legacy `window.seriesData` blob is kept as a
// fallback for the pre-Nov-2026 layout.
//
// Old description (mangapark.page): The series page only server-renders
// the newest ~20 chapters (parsed out of a `window.seriesData` JS blob), but
// its "Load All Chapters" button hits a plain JSON API
// (`/get-chapter-list?slug=...`) that returns the complete list. Reader pages
// are static HTML with every page image already in an `<img data-src>`.
//
// Since Aug 2026 the whole domain sits behind a Cloudflare JS challenge. Until
// Nov 2026 harvesting the clearance cookies from that browser request was
// enough for everything else to keep downloading over plain HTTP; today the
// block also keys on the client fingerprint, so every HTML/JSON request has to
// be rendered: the series page (title + slug), the chapter list (harvested
// from the "Load All Chapters" call the rendered page fires itself) and each
// reader page. Page images are the exception — they live on a CDN
// (cdnx.snapvip2.xyz) that answers plain HTTP, which matters because a chapter
// is ~200 images. Plain HTTP is still tried first everywhere: it's one fast
// request, it keeps the grabber CI-testable, and if the challenge is ever
// turned off the browser is silently skipped with no code change.
type Mangapark struct {
	*Grabber
	title string
	slug  string
	// seriesPath is the first segment of the chapter URL: "read" on the
	// current site, "series" on the legacy mangapark.page layout.
	seriesPath string
}

func NewMangapark(g *Grabber) *Mangapark {
	return &Mangapark{Grabber: g}
}

// MangaparkChapter represents a Mangapark Chapter
type MangaparkChapter struct {
	Chapter
	Slug string
}

// mangaparkSeriesDataRe extracts the title and slug fields out of the
// `window.seriesData = {...}` JS object embedded in the series page.
// The blob also carries a `slug_hash` ("rowdy-reunion.NTFztg") that the site's
// own chapter links now use, but `slug:` is matched before it and the bare
// slug still works for both the API and the reader URLs, so it's ignored.
// mangaparkHostRe matches the hosts that serve the MangaPark reader app. It is
// anchored and hostname-only so a lookalike (mangapark1.com.evil.test) cannot
// claim the adapter.
//
// mangapark.tv is deliberately absent: it is a separate Cloudflare zone running
// WordPress + Madara (own NS pair, own certificate, /manhwa/<slug>/chapter-N/
// URLs, no /get-chapter-list endpoint), so this adapter's JSON contract does not
// exist there. Claiming it here only produced a five-minute wait for a
// #chapter-list element that never appears.
var mangaparkHostRe = regexp.MustCompile(`(?i)^(www\.)?mangapark1?\.(to|page|com)$`)

var mangaparkSeriesDataRe = regexp.MustCompile(`(?s)window\.seriesData\s*=\s*\{.*?title:\s*"([^"]*)".*?slug:\s*"([^"]*)"`)

// mangaparkComicSlugRe and mangaparkTitleRe extract the same two values from
// the Nov-2026 site, which renders them as a plain JS global and an <h1>
// instead of the seriesData blob.
var (
	mangaparkComicSlugRe = regexp.MustCompile(`window\.comicSlug\s*=\s*"([^"]*)"`)
	mangaparkTitleRe     = regexp.MustCompile(`(?s)<h1[^>]*itemprop="name"[^>]*>\s*([^<]+?)\s*</h1>`)
	mangaparkSlugPathRe  = regexp.MustCompile(`/manga/([^/?#]+)`)
)

// mangaparkSeriesWait is a selector that exists only on a rendered series page
// (its chapter list), never on a Cloudflare interstitial. Waiting on something
// the challenge page also has — `body`, say — would make the challenge look
// like a successful render, and the browser package keys its escalation to a
// visible window off exactly this selector timing out.
//
// #chapter-list is present on both the legacy and the Nov-2026 series pages
// (the latter still renders the list container when it has no chapters yet),
// while the old `a[href*="/series/"]` no longer matches the current site.
const mangaparkSeriesWait = `#chapter-list`

// Test returns true if the URL is a mangapark URL
func (m *Mangapark) Test() (bool, error) {
	u, err := url.Parse(m.URL)
	if err != nil {
		return false, nil
	}

	return mangaparkHostRe.MatchString(u.Hostname()), nil
}

// FetchTitle fetches and returns the manga title
func (m *Mangapark) FetchTitle() (string, error) {
	if err := m.fetchSeriesData(); err != nil {
		return "", err
	}

	return m.title, nil
}

// FetchChapters returns the chapters of the manga. get-chapter-list takes no
// paging params and returned complete lists in every audited case, but no
// 500+-chapter series could be verified (Cloudflare blocks access) — re-check
// this endpoint if truncation is ever reported.
func (m *Mangapark) FetchChapters() (Filterables, []error) {
	if err := m.fetchSeriesData(); err != nil {
		return nil, []error{err}
	}

	uri, err := url.Parse(m.BaseUrl())
	if err != nil {
		return nil, []error{err}
	}
	uri.Path = "/get-chapter-list"
	q := uri.Query()
	q.Set("slug", m.slug)
	uri.RawQuery = q.Encode()

	// plain HTTP first: it's one fast request, and all that's needed whenever
	// the challenge happens to be off
	if body, err := http.GetText(http.RequestParams{
		URL:     uri.String(),
		Referer: m.URL,
	}); err == nil {
		if chapters, err := mangaparkParseChapters(body); err == nil {
			return chapters, nil
		}
	}

	// Since Nov 2026 the API rejects any non-browser client (a Go/curl request
	// gets the 403 JS challenge even after the clearance cookies are harvested
	// from the series page — the block is on the whole site), so render the
	// series page and harvest the response the site's own "Load All Chapters"
	// button fires: same endpoint, same JSON, valid challenge signature.
	responses, err := browser.GetAPIResponses(
		m.URL,
		mangaparkSeriesWait,
		"/get-chapter-list",
		"#load-all-chapters-btn",
		1,
		0,
	)
	if err != nil {
		return nil, []error{err}
	}

	var lastErr error
	for _, r := range responses {
		chapters, err := mangaparkParseChapters(r.Body)
		if err != nil {
			lastErr = err
			continue
		}
		if len(chapters) > 0 {
			return chapters, nil
		}
	}
	if lastErr == nil {
		lastErr = errors.New("mangapark: no chapter list response captured from the series page")
	}

	return nil, []error{lastErr}
}

// mangaparkParseChapters parses the /get-chapter-list JSON body.
func mangaparkParseChapters(body string) (Filterables, error) {
	feed := mangaparkChaptersFeed{}
	if err := json.Unmarshal([]byte(body), &feed); err != nil {
		return nil, err
	}
	if !feed.Success {
		return nil, fmt.Errorf("mangapark: %s", feed.Error)
	}

	chapters := make(Filterables, 0, len(feed.Data))
	for _, c := range feed.Data {
		chapters = append(chapters, &MangaparkChapter{
			Chapter{
				Number: c.Number,
				Title:  c.Name,
			},
			c.Slug,
		})
	}

	return chapters, nil
}

// FetchChapter fetches a chapter and its pages
func (m *Mangapark) FetchChapter(f Filterable) (*Chapter, error) {
	mchap := f.(*MangaparkChapter)

	// current site: /read/{slug}/{chapter-slug}; legacy site: /series/...
	section := m.seriesPath
	if section == "" {
		section = "series"
	}
	uri, err := url.JoinPath(m.BaseUrl(), section, m.slug, mchap.Slug)
	if err != nil {
		return nil, err
	}

	// the reader page sits behind the same Cloudflare JS challenge as the API,
	// so this plain request usually gets a 403; render it then
	var doc *goquery.Document
	if body, err := http.Get(http.RequestParams{
		URL:     uri,
		Referer: m.URL,
	}); err == nil {
		doc, _ = goquery.NewDocumentFromReader(body)
		body.Close()
	}

	var pages []Page
	if doc != nil {
		pages = mangaparkChapterPages(doc)
	}
	if len(pages) == 0 {
		html, err := browser.GetHTML(uri, ".image-thumb", 0)
		if err != nil {
			return nil, err
		}
		if doc, err = goquery.NewDocumentFromReader(strings.NewReader(html)); err != nil {
			return nil, err
		}
		pages = mangaparkChapterPages(doc)
	}

	chapter := &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		Language:   "en",
		Pages:      pages,
		PagesCount: int64(len(pages)),
	}

	if chapter.PagesCount == 0 {
		return nil, errors.New("no pages found in the chapter page")
	}

	return chapter, nil
}

// mangaparkChapterPages collects the reader images of a chapter page. Both the
// legacy and the Nov-2026 reader render them as `img.image-thumb[data-number]`
// with a placeholder SVG in `src` (or the real URL there, for eagerly loaded
// pages) and the URL also in `data-src`. Pages are numbered from 0 in the
// attribute, and the reader also injects a `data-number="notice"` banner (a
// Discord ad) that is not a page, hence the numeric filter.
func mangaparkChapterPages(doc *goquery.Document) []Page {
	type numbered struct {
		n   int
		url string
	}
	imgs := []numbered{}

	doc.Find("img.image-thumb[data-number]").Each(func(_ int, s *goquery.Selection) {
		n, err := strconv.Atoi(strings.TrimSpace(s.AttrOr("data-number", "")))
		if err != nil {
			return
		}
		src := s.AttrOr("data-src", s.AttrOr("src", ""))
		if src == "" || strings.HasPrefix(src, "data:") {
			return
		}
		imgs = append(imgs, numbered{n, src})
	})

	// the DOM order is the reading order, but the numbers are authoritative
	sort.SliceStable(imgs, func(i, j int) bool { return imgs[i].n < imgs[j].n })

	pages := make([]Page, 0, len(imgs))
	for i, im := range imgs {
		pages = append(pages, Page{
			Number: int64(i + 1),
			URL:    im.url,
		})
	}

	return pages
}

// fetchSeriesData fetches the series page and caches its title and slug,
// parsed out of the `window.seriesData` JS blob. The slug is needed to hit
// the paginated chapters API, since the series page itself only renders the
// newest ~20 chapters.
//
// This is the only request in the grabber that may need a browser, so it is
// also what warms up the Cloudflare clearance for everything that follows.
func (m *Mangapark) fetchSeriesData() error {
	if m.slug != "" {
		return nil
	}

	// plain HTTP first: it's a single fast request, and it's all that's needed
	// whenever the challenge happens to be off
	if body, err := http.GetText(http.RequestParams{URL: m.URL}); err == nil {
		if err = m.parseSeriesData(body); err == nil {
			return nil
		}
	}

	// blocked (403 "Just a moment..."): render it, which also harvests the
	// clearance cookies into http/session.go for the plain-HTTP requests that
	// FetchChapters and FetchChapter make afterwards
	html, err := browser.GetHTML(m.URL, mangaparkSeriesWait, 0)
	if err != nil {
		return err
	}

	return m.parseSeriesData(html)
}

// parseSeriesData pulls the title and slug out of a fetched series page,
// accepting both the legacy `window.seriesData` blob and the Nov-2026 layout
// (`window.comicSlug` + `<h1 itemprop="name">`).
func (m *Mangapark) parseSeriesData(body string) error {
	if matches := mangaparkSeriesDataRe.FindStringSubmatch(body); len(matches) == 3 {
		m.title = sanitizeTitle(matches[1])
		m.slug = matches[2]
		m.seriesPath = "series"
		return nil
	}

	title := mangaparkTitleRe.FindStringSubmatch(body)
	if len(title) != 2 {
		return errors.New("could not find series data in the series page")
	}

	slug := mangaparkComicSlugRe.FindStringSubmatch(body)
	if len(slug) == 2 {
		m.slug = slug[1]
	} else if u, err := url.Parse(m.URL); err == nil {
		// fall back to the /manga/{slug} path the reader URL is built from
		if path := mangaparkSlugPathRe.FindStringSubmatch(u.Path); len(path) == 2 {
			m.slug = path[1]
		}
	}
	if m.slug == "" {
		return errors.New("could not find series slug in the series page")
	}

	m.title = sanitizeTitle(title[1])
	m.seriesPath = "read"

	return nil
}

// mangaparkChaptersFeed is the JSON feed for the chapters list
type mangaparkChaptersFeed struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Data    []struct {
		Slug   string  `json:"chapter_slug"`
		Name   string  `json:"chapter_name"`
		Number float64 `json:"chapter_num"`
	} `json:"data"`
}
