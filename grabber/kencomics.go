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

// kencomicsDomains are the hosts serving the Kencomics (ex-Kenscans) React
// theme. kenscans.com is kept because it still answers with a 301 to
// kencomics.com; URLs are rewritten to the canonical host before use.
var kencomicsDomains = []string{
	"kencomics.com",
	"kenscans.com",
}

// kencomicsFetchHTML is a seam so tests can stub HTTP instead of running a
// server; it defaults to the shared fetchHTML helper (with browser fallback).
var kencomicsFetchHTML = fetchHTML

// kencomicsChapterRe matches the React Flight payload embedded in the series
// page. The visible chapter list is capped ("Show All" expands it client-side
// and the served HTML only carries the newest entries), but the flight data
// serialises every chapter object as
// `$R[n]={id:...,slug:"chapter-8",number:8,title:"",chapterStatus:"PUBLIC",...}`.
var kencomicsChapterRe = regexp.MustCompile(`slug:"(chapter-[0-9][0-9.]*)",number:([0-9]+(?:\.[0-9]+)?)`)

// kencomicsLockedRe matches the lock flags of a single chapter object.
var kencomicsLockedRe = regexp.MustCompile(`isPermanentlyLocked:(!0|!1),price:[0-9.]+,isLockedByCoins:(!0|!1),isShortLinkLocked:(!0|!1),isLocked:(!0|!1)`)

// kencomicsImageRe finds upload URLs in the raw HTML, including the ones that
// only exist inside the flight payload (no <img> element yet).
var kencomicsImageRe = regexp.MustCompile(`https://storage\.[A-Za-z0-9.-]+/public/upload/series/[^"'\s\\]+?\.(?:webp|jpe?g|png|avif)`)

// kencomicsPageNumRe extracts the page number from the upload file name
// (".../gbyfZ9jebP/01.webp").
var kencomicsPageNumRe = regexp.MustCompile(`/([0-9]+)\.(?:webp|jpe?g|png|avif)$`)

// Kencomics is a grabber for the Kencomics theme (kencomics.com, formerly
// kenscans.com). Both the chapter list and the page URLs are present in the
// server-rendered HTML; no JavaScript is required once Cloudflare has been
// passed. fetchHTML falls back to the shared browser for the CF challenge and
// harvests its cookies so the plain-HTTP image downloads reuse the session.
type Kencomics struct {
	*Grabber
	title string
	html  string
}

// NewKencomics creates a new Kencomics grabber.
func NewKencomics(g *Grabber) *Kencomics {
	return &Kencomics{Grabber: g}
}

// KencomicsChapter represents a chapter of a Kencomics site.
type KencomicsChapter struct {
	Chapter
	URL string
}

// Test returns true when the URL host belongs to the Kencomics family.
func (k *Kencomics) Test() (bool, error) {
	u, err := url.Parse(k.URL)
	if err != nil {
		return false, err
	}
	host := strings.ToLower(u.Hostname())
	for _, d := range kencomicsDomains {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true, nil
		}
	}
	return false, nil
}

// canonicalBase rewrites a legacy kenscans.com URL to kencomics.com and strips
// the query/fragment so chapter URLs can be built from it.
func (k *Kencomics) canonicalBase() string {
	u, err := url.Parse(k.URL)
	if err != nil {
		return strings.TrimRight(k.URL, "/")
	}
	host := strings.ToLower(u.Hostname())
	if host == "kenscans.com" || strings.HasSuffix(host, ".kenscans.com") {
		u.Host = "kencomics.com"
	}
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/")
}

// seriesSlug returns the last path segment of the series URL.
func (k *Kencomics) seriesSlug() string {
	base := k.canonicalBase()
	if i := strings.LastIndex(base, "/"); i >= 0 {
		return base[i+1:]
	}
	return ""
}

func (k *Kencomics) page() (string, error) {
	if k.html != "" {
		return k.html, nil
	}
	// "h1" is the title element; it also gives the browser fallback a stable
	// signal that the page finished rendering.
	body, err := kencomicsFetchHTML(http.RequestParams{URL: k.URL}, "h1", 0)
	if err != nil {
		return "", err
	}
	k.html = body
	return body, nil
}

// FetchTitle returns the series title.
func (k *Kencomics) FetchTitle() (string, error) {
	if k.title != "" {
		return k.title, nil
	}
	body, err := k.page()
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
	k.title = sanitizeTitle(title)
	return k.title, nil
}

// FetchChapters parses the React Flight payload of the series page. The
// visible list is capped client-side, so anchor scraping alone would silently
// return a partial series; the payload carries every chapter.
func (k *Kencomics) FetchChapters() (Filterables, []error) {
	body, err := k.page()
	if err != nil {
		return nil, []error{err}
	}
	base := k.canonicalBase()

	matches := kencomicsChapterRe.FindAllStringSubmatchIndex(body, -1)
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
		if lock := kencomicsLockedRe.FindStringSubmatch(window); len(lock) > 1 {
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
		href, err := resolveSafeURL(base+"/"+e.slug, k.URL, false)
		if err != nil {
			continue
		}
		chapters = append(chapters, &KencomicsChapter{
			Chapter: Chapter{Title: chapterTitleOrDefault("", e.number), Number: e.number, SortOrder: float64(i + 1)},
			URL:     href,
		})
	}
	if len(chapters) == 0 {
		return nil, []error{errors.New("no chapter list found")}
	}
	return chapters, nil
}

// FetchChapter resolves the page images. The reader renders <img> elements
// whose src points at the series upload directory; some of them only exist in
// the flight payload, so the raw HTML is scanned as well. Pages are ordered by
// the numeric file name, which is the only order the site guarantees.
func (k *Kencomics) FetchChapter(f Filterable) (*Chapter, error) {
	kc, ok := f.(*KencomicsChapter)
	if !ok {
		return nil, errors.New("invalid chapter type")
	}
	body, err := kencomicsFetchHTML(http.RequestParams{URL: kc.URL, Referer: k.URL}, "img", 0)
	if err != nil {
		return nil, err
	}

	slug := k.seriesSlug()
	if slug == "" {
		return nil, errors.New("cannot derive series slug")
	}
	needle := "/series/" + slug + "/"

	candidates := map[string]bool{}
	add := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.HasPrefix(raw, "data:") || strings.HasPrefix(raw, "blob:") {
			return
		}
		u, err := url.Parse(raw)
		if err != nil {
			return
		}
		u.Path = strings.ReplaceAll(u.Path, "//", "/")
		if !strings.Contains(u.Path, "/upload/") || !strings.Contains(u.Path, needle) {
			return
		}
		if !kencomicsPageNumRe.MatchString(u.Path) {
			return
		}
		candidates[u.String()] = true
	}

	for _, m := range kencomicsImageRe.FindAllString(body, -1) {
		add(m)
	}
	if doc, err := goquery.NewDocumentFromReader(strings.NewReader(body)); err == nil {
		doc.Find("#pages img[src], img[src]").Each(func(_ int, s *goquery.Selection) {
			if src, ok := s.Attr("src"); ok {
				add(src)
			}
		})
	}

	type page struct {
		num float64
		url string
	}
	var pages []page
	for raw := range candidates {
		if m := kencomicsPageNumRe.FindStringSubmatch(raw); len(m) > 1 {
			num, _ := strconv.ParseFloat(m[1], 64)
			pages = append(pages, page{num: num, url: raw})
		}
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i].num < pages[j].num })

	var out []Page
	for _, p := range pages {
		out = append(out, Page{Number: int64(len(out) + 1), URL: p.url})
	}
	if len(out) == 0 {
		return nil, errors.New("no pages found")
	}
	chapter := kc.Chapter
	chapter.Pages = out
	chapter.PagesCount = int64(len(out))
	return &chapter, nil
}
