// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

// Hivetoons is a grabber for hivetoons.org (HiveToons, VoidScans). The site
// migrated to the vcomics React theme (the same one kencomics.com runs): the
// series page is a client-side app whose HTML embeds the full chapter list in a
// React Flight payload, and the old astro-island blob is gone. Chapter pages
// carry their page images in the same payload, under
// /public/upload/series/<slug>/<series-id>/page-NNNN_*.webp.
type Hivetoons struct {
	*Grabber
	title string
	html  string
}

// hivetoonsFetchHTML is a seam so tests can stub HTTP instead of running a
// server; it defaults to the shared fetchHTML helper (with browser fallback).
var hivetoonsFetchHTML = fetchHTML

// hivetoonsChapterRe matches the flight-payload chapter objects, serialised as
// `$R[n]={id:...,slug:"chapter-35",number:35,title:"",chapterStatus:"PUBLIC",...}`.
var hivetoonsChapterRe = regexp.MustCompile(`slug:"(chapter-[0-9][0-9.]*)",number:([0-9]+(?:\.[0-9]+)?)`)

// hivetoonsLockedRe matches the lock flags of a single chapter object.
var hivetoonsLockedRe = regexp.MustCompile(`isPermanentlyLocked:(!0|!1),price:[0-9.]+,isLockedByCoins:(!0|!1),isShortLinkLocked:(!0|!1),isLocked:(!0|!1)`)

// hivetoonImageRe finds upload URLs in the raw HTML, including the ones that
// only exist inside the flight payload (no <img> element yet).
var hivetoonImageRe = regexp.MustCompile(`https://storage\.hivetoon\.com/public/upload/series/[^"'\s\\]+?\.(?:webp|jpe?g|png|avif)`)

// hivetoonPageNumRe extracts the page number from
// ".../<series-id>/page-0001_01_1795878986708-97749.webp".
var hivetoonPageNumRe = regexp.MustCompile(`/page-([0-9]+)[._]`)

// hivetoonFallbackNumRe extracts the trailing number of an upload file name.
var hivetoonFallbackNumRe = regexp.MustCompile(`/([0-9]+)\.(?:webp|jpe?g|png|avif)$`)

// NewHivetoons creates a new Hivetoons grabber.
func NewHivetoons(g *Grabber) *Hivetoons {
	return &Hivetoons{Grabber: g}
}

// HivetoonsChapter represents a chapter of hivetoons.org.
type HivetoonsChapter struct {
	Chapter
	URL string
}

// Test returns true when the URL host is hivetoons.org.
func (h *Hivetoons) Test() (bool, error) {
	u, err := url.Parse(h.URL)
	if err != nil {
		return false, nil
	}
	host := strings.ToLower(u.Hostname())
	return host == "hivetoons.org" || strings.HasSuffix(host, ".hivetoons.org"), nil
}

// canonicalBase strips query/fragment so chapter URLs can be built from it.
func (h *Hivetoons) canonicalBase() string {
	u, err := url.Parse(h.URL)
	if err != nil {
		return strings.TrimRight(h.URL, "/")
	}
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/")
}

// seriesSlug returns the path segment after /series/.
func (h *Hivetoons) seriesSlug() string {
	u, err := url.Parse(h.canonicalBase())
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i, p := range parts {
		if p == "series" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

func (h *Hivetoons) page() (string, error) {
	if h.html != "" {
		return h.html, nil
	}
	body, err := hivetoonsFetchHTML(http.RequestParams{URL: h.canonicalBase()}, "h1", 0)
	if err != nil {
		return "", err
	}
	h.html = body
	return body, nil
}

// FetchTitle returns the series title.
func (h *Hivetoons) FetchTitle() (string, error) {
	if h.title != "" {
		return h.title, nil
	}
	body, err := h.page()
	if err != nil {
		return "", err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return "", err
	}
	title := collapseSpace(doc.Find("h1").First().Text())
	if title == "" {
		title, _ = doc.Find(`meta[property="og:title"]`).Attr("content")
	}
	h.title = sanitizeTitle(title)
	return h.title, nil
}

// FetchChapters parses the React Flight payload of the series page. The
// visible list is capped client-side, so anchor scraping alone would silently
// return a partial series; the payload carries every chapter.
func (h *Hivetoons) FetchChapters() (Filterables, []error) {
	body, err := h.page()
	if err != nil {
		return nil, []error{err}
	}
	base := h.canonicalBase()

	matches := hivetoonsChapterRe.FindAllStringSubmatchIndex(body, -1)
	type entry struct {
		slug   string
		number float64
	}
	seen := map[string]bool{}
	var entries []entry
	for i, m := range matches {
		slug := body[m[2]:m[3]]
		num, err := strconv.ParseFloat(body[m[4]:m[5]], 64)
		if err != nil || num <= 0 {
			continue
		}
		// The chapter's own flags live between its slug and the next chapter's
		// slug; slicing there avoids reading the next object's lock state.
		end := len(body)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		window := body[m[0]:end]
		if !strings.Contains(window, `chapterStatus:"PUBLIC"`) {
			continue
		}
		if lock := hivetoonsLockedRe.FindStringSubmatch(window); len(lock) > 1 {
			if lock[1] == "!0" || lock[2] == "!0" || lock[3] == "!0" || lock[4] == "!0" {
				continue
			}
		}
		if seen[slug] {
			continue
		}
		seen[slug] = true
		entries = append(entries, entry{slug: slug, number: num})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].number < entries[j].number })

	var chapters Filterables
	for i, e := range entries {
		href, err := resolveSafeURL(base+"/"+e.slug, h.URL, false)
		if err != nil {
			continue
		}
		chapters = append(chapters, &HivetoonsChapter{
			Chapter: Chapter{Title: chapterTitleOrDefault("", e.number), Number: e.number, SortOrder: float64(i + 1)},
			URL:     href,
		})
	}
	if len(chapters) == 0 {
		return nil, []error{errors.New("no chapter list found")}
	}
	return chapters, nil
}

// FetchChapter resolves the page images from the chapter flight payload. Their
// file names start with page-NNNN, which is the only order the site guarantees;
// the featured cover image is excluded because it does not live under the
// series' own <slug>/ directory.
func (h *Hivetoons) FetchChapter(f Filterable) (*Chapter, error) {
	hc, ok := f.(*HivetoonsChapter)
	if !ok {
		return nil, errors.New("invalid chapter type")
	}
	body, err := hivetoonsFetchHTML(http.RequestParams{URL: hc.URL, Referer: h.canonicalBase()}, "img", 0)
	if err != nil {
		return nil, err
	}

	slug := h.seriesSlug()
	if slug == "" {
		return nil, errors.New("cannot derive series slug")
	}
	needle := "/series/" + slug + "/"

	seen := map[string]bool{}
	type page struct {
		num float64
		url string
	}
	var pages []page
	add := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" || seen[raw] {
			return
		}
		u, err := url.Parse(raw)
		if err != nil {
			return
		}
		u.Path = strings.ReplaceAll(u.Path, "//", "/")
		if !strings.Contains(u.Path, needle) {
			return
		}
		// The reader injects a "read advance chapters" teaser image into the
		// first page slot (file name contains "-hivetoons-advance-chapters");
		// it is promotion, not part of the chapter.
		if strings.Contains(u.Path, "advance-chapters") {
			return
		}
		num := float64(-1)
		if m := hivetoonPageNumRe.FindStringSubmatch(u.Path); len(m) > 1 {
			num, _ = strconv.ParseFloat(m[1], 64)
		} else if m := hivetoonFallbackNumRe.FindStringSubmatch(u.Path); len(m) > 1 {
			num, _ = strconv.ParseFloat(m[1], 64)
		}
		if num < 0 {
			return
		}
		seen[raw] = true
		pages = append(pages, page{num: num, url: u.String()})
	}

	for _, m := range hivetoonImageRe.FindAllString(body, -1) {
		add(m)
	}
	if doc, err := goquery.NewDocumentFromReader(strings.NewReader(body)); err == nil {
		doc.Find("img[src]").Each(func(_ int, s *goquery.Selection) {
			if src, ok := s.Attr("src"); ok {
				add(src)
			}
		})
	}

	sort.SliceStable(pages, func(i, j int) bool { return pages[i].num < pages[j].num })

	var out []Page
	for _, p := range pages {
		out = append(out, Page{Number: int64(len(out) + 1), URL: p.url})
	}
	if len(out) == 0 {
		return nil, errors.New("no pages found")
	}
	chapter := hc.Chapter
	chapter.Pages = out
	chapter.PagesCount = int64(len(out))
	return &chapter, nil
}
