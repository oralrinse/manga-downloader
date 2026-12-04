// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
	"github.com/fatih/color"
)

// PlainHTML is a grabber for any plain HTML page (with no ajax pagination whatsoever)
type PlainHTML struct {
	*Grabber
	doc  *goquery.Document
	rows *goquery.Selection
	site SiteSelector
}

func NewPlainHTML(g *Grabber) *PlainHTML {
	return &PlainHTML{Grabber: g}
}

type SiteSelector struct {
	Title        string
	Rows         string
	Link         string
	Chapter      string
	ChapterTitle string
	Image        string
	// TitleAttr reads the title from an attribute instead of the element's
	// text (for sites whose only clean title is a <meta property="og:title">).
	TitleAttr string
	// TitleCut trims the title at the first occurrence of this substring
	// (e.g. the " :: SITE" suffix some Qwik catalogues append).
	TitleCut string
	// ImageBlobArray names an inline JS array of page paths used when the
	// reader DOM carries few/no page images. Entries are joined with
	// ImageBlobPrefix (or resolved against the reader URL when it is empty).
	ImageBlobArray  string
	ImageBlobPrefix string
}

// PlainHTMLChapter represents a PlainHTML Chapter
type PlainHTMLChapter struct {
	Chapter
	URL string
}

// Test returns true if the URL is a valid grabber URL
func (m *PlainHTML) Test() (bool, error) {
	body, err := http.GetReader(http.RequestParams{
		URL: m.URL,
	})
	if err != nil {
		return false, err
	}
	m.doc, err = goquery.NewDocumentFromReader(body)
	if err != nil {
		return false, err
	}

	if !m.matchSite(siteSelectors) {
		return false, nil
	}

	if m.rows.Length() == 0 {
		// A Madara page whose list is filled in by /ajax/chapters is accepted
		// with zero rows on purpose: FetchChapters performs that request.
		return m.site.Rows == madaraChapterRows, nil
	}

	return true, nil
}

// matchSite picks the SiteSelector entry describing the already-parsed page,
// storing the matching rows in m.rows and the entry in m.site.
//
// Matching rows is not enough to accept an entry: several themes share generic
// class names (ul.chapter-list, #chapters), and an earlier entry can match rows
// whose links the site renders elsewhere. That used to end in "empty chapter
// list" for a page a later entry describes correctly, so the first entry that
// yields at least one usable chapter wins, and an entry that merely matched
// rows is only kept as a fallback.
//
// It is split out of Test so tests can run the same selection logic against a
// saved fixture, with no network involved.
func (m *PlainHTML) matchSite(selectors []SiteSelector) bool {
	var (
		fallback     *SiteSelector
		fallbackRows *goquery.Selection
	)
	for i := range selectors {
		rows := m.doc.Find(selectors[i].Rows)
		if rows.Length() == 0 {
			continue
		}
		if m.rowsYieldChapters(rows, selectors[i]) {
			m.rows = rows
			m.site = selectors[i]
			break
		}
		if fallback == nil {
			fallback, fallbackRows = &selectors[i], rows
		}
	}
	if m.rows == nil && fallback != nil {
		m.rows = fallbackRows
		m.site = *fallback
	}

	if m.rows != nil {
		return true
	}

	// Some Madara themes ship the series page with an empty
	// #manga-chapters-holder and fetch the list from /ajax/chapters after
	// load. Accept the page so FetchChapters can ask for the list; a site that
	// genuinely has no chapters still ends up reporting none.
	if madaraHolderAwaitingChapters(m.doc) {
		m.site = madaraAjaxSelector
		m.rows = m.doc.Find("#manga-chapters-holder").Find("li.madara-chapters-not-loaded")
		return true
	}
	return false
}

// madaraHolderAwaitingChapters reports whether the document is a Madara series
// page whose chapter list is filled in later from /ajax/chapters. The holder is
// often completely empty in the raw HTML (hentai20.ink ships only a spinner
// <i>), not just filled with the theme's "not loaded" placeholder rows, so its
// mere presence is the signal.
func madaraHolderAwaitingChapters(doc *goquery.Document) bool {
	return doc.Find("#manga-chapters-holder").Length() > 0 &&
		doc.Find(madaraAjaxSelector.Title).Length() > 0
}

// Ttitle returns the manga title
func (m PlainHTML) FetchTitle() (string, error) {
	title := textWithoutNoise(m.doc.Find(m.site.Title))
	if m.site.TitleAttr != "" {
		title = m.doc.Find(m.site.Title).AttrOr(m.site.TitleAttr, "")
	}
	title = sanitizeTitle(title)
	if m.site.TitleCut != "" {
		if i := strings.Index(title, m.site.TitleCut); i > 0 {
			title = strings.TrimSpace(title[:i])
		}
	}
	return title, nil
}

// textWithoutNoise returns a selection's text with common non-title noise
// stripped out first: <small> blocks (mangahub.io nests both a huge list of
// alternate-script/language titles in its <h1> — long enough to blow past
// filesystem filename limits — and a relative/absolute chapter date, e.g.
// "2 weeks ago", in every chapter row) and badge-like labels (e.g.
// mangahub's "Hot" tag, class "manga-label").
func textWithoutNoise(s *goquery.Selection) string {
	clone := s.Clone()
	clone.Find("small, .manga-label").Remove()
	return clone.Text()
}

// chapterNumberRe matches a chapter number in a chapter title, accepting
// "Chapter 10", "Ch. 10", "C. 10", the Spanish "Capítulo 10" and the French
// "Chapitre 10" (case insensitive).
var chapterNumberRe = regexp.MustCompile(`(?i)\b(?:chapter|chapitre|cap[ií]tulo|ch|c)\.?\s*(\d+\.?\d*)`)

// volumeNumberRe matches a volume number ("Volume 18", "Vol. 2", the Spanish
// "Volumen 3"), used as a fallback for sites that list volumes instead of
// chapters (e.g. sushiscan).
var volumeNumberRe = regexp.MustCompile(`(?i)\bvol(?:ume|umen)?\.?\s*(\d+\.?\d*)`)

// urlChapterNumberRe is a last-resort fallback for rows whose visible text
// carries no recognizable chapter/volume keyword (e.g. mangahub.io, whose
// latest-chapter row often just repeats the manga name and number, like
// "One Piece 1187" with no "Chapter" word) but whose reader URL always
// contains "chapter-<number>".
var urlChapterNumberRe = regexp.MustCompile(`(?i)chapter[-_](\d+\.?\d*)`)

// chineseChapterRe matches the Chinese numbering used by most Chinese
// catalogues: "第1话", "第 12 話", "第3章", "第 4 集". The numeric chapter
// keywords above never appear in those labels, so without this the number
// falls through to the reader URL and comes back as the site's internal
// chapter id (hxy4.com: 第1话 -> /chapter/1653628 -> "chapter 1653628").
var chineseChapterRe = regexp.MustCompile(`第\s*(\d+(?:\.\d+)?)\s*[话話章集回]`)

// thaiChapterRe matches the Thai numbering used by Thai catalogues such as
// 108read.com: "ตอนที่ 12" ("chapter 12"). The Latin keywords never appear in
// those labels, and neither does the number at the end of the reader URL
// (108read's URLs are "/12-<slug>/"), so without this the rows yield no
// chapter number at all and the whole series comes back empty.
var thaiChapterRe = regexp.MustCompile(`ตอนที่\s*(\d+(?:\.\d+)?)`)

// parseChapterNumber extracts the chapter number from a chapter title, falling
// back to a volume number. Returns false if no number could be found (these
// are usually site announcements rather than actual chapters).
func parseChapterNumber(text string) (float64, bool) {
	if match := chineseChapterRe.FindStringSubmatch(text); len(match) > 1 {
		if number, err := strconv.ParseFloat(match[1], 64); err == nil {
			return number, true
		}
	}
	if match := thaiChapterRe.FindStringSubmatch(text); len(match) > 1 {
		if number, err := strconv.ParseFloat(match[1], 64); err == nil {
			return number, true
		}
	}
	match := chapterNumberRe.FindStringSubmatch(text)
	if len(match) == 0 {
		// only checked as fallback so "Vol.2 Chapter 15" still prefers the chapter
		match = volumeNumberRe.FindStringSubmatch(text)
	}
	if len(match) == 0 {
		return 0, false
	}
	number, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

// madaraChapterRows is the row selector the Madara entry of the selector table
// uses. Some Madara themes ship the series page without any chapter markup and
// fill the list afterwards from /ajax/chapters; without this fallback those
// sites look like "no chapters found" even though the list is one request away.
const madaraChapterRows = "li.wp-manga-chapter"

// madaraAjaxSelector is the Madara reading theme entry: title in the page's
// <h1>, chapters as <li class="wp-manga-chapter"> rows, reader images inside
// div.reading-content. Hoisted out of the selector table because Test has to
// reference it when a page carries the list holder but no rows yet.
var madaraAjaxSelector = SiteSelector{
	Title:        "h1",
	Rows:         madaraChapterRows,
	Chapter:      "a",
	ChapterTitle: "a",
	Link:         "a",
	Image:        "div.reading-content img",
}

// fetchMadaraAjaxRows asks a Madara series page for its chapter list when the
// document itself carried none. It only runs for the Madara selector entry.
//
// A response that parses but carries no rows is not an error: the series may
// genuinely have no chapters (coin-locked, login-only, or not yet published).
// A request that never produced a usable answer is an error, because "the site
// answered 403" and "this series has no chapters" are different facts and the
// caller must be able to tell them apart.
func (m *PlainHTML) fetchMadaraAjaxRows() error {
	if m.site.Rows != madaraChapterRows || m.rows == nil || m.rows.Length() > 0 {
		return nil
	}
	endpoint := strings.TrimSuffix(m.URL, "/") + "/ajax/chapters"
	body, err := http.PostBytes(http.RequestParams{
		URL:     endpoint,
		Referer: m.URL,
		Headers: map[string]string{"X-Requested-With": "XMLHttpRequest"},
	}, 4<<20)
	if err != nil {
		return fmt.Errorf("madara chapter list request failed for %s: %w", endpoint, err)
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("madara chapter list response from %s is not HTML: %w", endpoint, err)
	}
	if rows := doc.Find(madaraChapterRows); rows.Length() > 0 {
		m.rows = rows
	}
	return nil
}

// FetchChapters returns a slice of chapters
func (m PlainHTML) FetchChapters() (chapters Filterables, errs []error) {
	if err := m.fetchMadaraAjaxRows(); err != nil {
		errs = append(errs, err)
	}
	m.rows.Each(func(i int, s *goquery.Selection) {
		u, number, ok := m.rowChapter(s)
		if !ok {
			return
		}
		title := rowChapterText(s, m.site)
		if m.site.ChapterTitle != "" {
			title = textWithoutNoise(s.Find(m.site.ChapterTitle))
		}
		title = sanitizeTitle(title)
		chapter := &PlainHTMLChapter{
			Chapter{
				Number: number,
				Title:  title,
			},
			u,
		}

		chapters = append(chapters, chapter)
	})

	return
}

// rowChapterText returns the text a row uses for its chapter label. An empty
// Chapter selector means the row itself carries the text (i.e. mangapill, where
// each chapter row is a plain <a> with no dedicated child element for the
// chapter number).
func rowChapterText(s *goquery.Selection, site SiteSelector) string {
	if site.Chapter == "" {
		return textWithoutNoise(s)
	}
	return textWithoutNoise(s.Find(site.Chapter))
}

// rowChapter reads one catalogue row into its reader URL and chapter number.
// A row with no destination is not a chapter: emitting it would only trip
// "blocked URL scheme" later, so ok is false instead.
func (m PlainHTML) rowChapter(s *goquery.Selection) (u string, number float64, ok bool) {
	u = s.AttrOr("href", "")
	if m.site.Link != "" {
		u = s.Find(m.site.Link).AttrOr("href", "")
	}
	if u == "" {
		// Some catalogues make the row itself the anchor while the Link
		// selector also matches it (karikari.app: Rows and Link both point at
		// the same <a>, so Find() looks inside the anchor and finds nothing).
		u = s.AttrOr("href", "")
	}
	if u == "" {
		// Some themes put the link on a nested anchor while the configured
		// Link selector points at a wrapper that carries no href (e.g. a
		// Madara list where the row is <li><div><a href=...>). Fall back to
		// the first anchor that actually has one.
		u = s.Find("a[href]").First().AttrOr("href", "")
	}
	if u == "" {
		return "", 0, false
	}
	u = m.resolveURL(u)

	number, ok = chapterNumberFromRow(rowChapterText(s, m.site), u)
	if !ok {
		return "", 0, false
	}

	if !strings.HasPrefix(u, "http") {
		u = m.BaseUrl() + u
	}
	return u, number, true
}

// bareNumberRe matches a row label that is nothing but the chapter number, as
// wamanga.ru does ("134" in its own element, with the word "глава" beside it).
var bareNumberRe = regexp.MustCompile(`^\s*(\d+(?:\.\d+)?)\s*$`)

// trailingNumberRe matches a reader URL whose last path segment ends in the
// chapter number, as up-manga.com does ("...-ตอนที่-221/") and wamanga.ru too
// (".../glava-134").
var trailingNumberRe = regexp.MustCompile(`(?:[-_/])(\d+(?:\.\d+)?)/?(?:\.html?)?$`)

// chapterNumberFromRow resolves a row's chapter number from the label first and
// from the reader URL only afterwards, so "Chapter 52" always wins over a
// numeric suffix elsewhere in the URL.
func chapterNumberFromRow(text, url string) (float64, bool) {
	if n, ok := parseChapterNumber(text); ok {
		return n, true
	}
	if match := bareNumberRe.FindStringSubmatch(text); len(match) > 0 {
		if n, err := strconv.ParseFloat(match[1], 64); err == nil {
			return n, true
		}
	}
	if match := urlChapterNumberRe.FindStringSubmatch(url); len(match) > 0 {
		if n, err := strconv.ParseFloat(match[1], 64); err == nil {
			return n, true
		}
	}
	if match := trailingNumberRe.FindStringSubmatch(url); len(match) > 0 {
		if n, err := strconv.ParseFloat(match[1], 64); err == nil {
			return n, true
		}
	}
	return 0, false
}

// rowsYieldChapters reports whether a candidate entry can actually turn this
// page's rows into chapters. Used by Test to skip entries that match rows but
// describe a different theme's markup.
func (m PlainHTML) rowsYieldChapters(rows *goquery.Selection, site SiteSelector) bool {
	if rows == nil || rows.Length() == 0 {
		return false
	}
	probe := m
	probe.site = site
	usable := false
	rows.EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if _, _, ok := probe.rowChapter(s); ok {
			usable = true
			return false
		}
		return true
	})
	return usable
}

// resolveURL turns a possibly-relative href into an absolute URL, resolved
// against the series page URL (m.URL). This correctly handles both
// root-relative hrefs ("/manga/x/chapter-1", the common case, equivalent to
// the old BaseUrl()-prefixing behaviour) and directory-relative hrefs with no
// leading slash (e.g. templetoons.com, whose rows link to "slug/chapter-1"
// relative to the series page's own directory).
func (m PlainHTML) resolveURL(href string) string {
	if strings.HasPrefix(href, "http") {
		return href
	}
	base, err := url.Parse(m.URL)
	if err != nil {
		return m.BaseUrl() + href
	}
	ref, err := url.Parse(href)
	if err != nil {
		return m.BaseUrl() + href
	}
	return base.ResolveReference(ref).String()
}

// FetchChapter fetches a chapter and its pages
func (m PlainHTML) FetchChapter(f Filterable) (*Chapter, error) {
	mchap := f.(*PlainHTMLChapter)
	body, err := http.GetReader(http.RequestParams{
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

	chapter := m.chapterFromDoc(f, doc)
	m.appendPaginatedPages(chapter, doc, mchap.URL)

	return chapter, nil
}

// readerPaginationLimit caps how many extra reader pages a single chapter may
// span. A reader that never stops offering a "next page" link must not turn one
// chapter into hundreds of requests.
const readerPaginationLimit = 60

// appendPaginatedPages follows a reader's own "next page" link and appends the
// images found there. Chinese readers (hxy4.com) split one chapter over several
// reader pages, five images each, linked by `<a id="nextPage" href="?page=N">`;
// without following that link the chapter is archived with a fifth of its
// pages, which is worse than failing.
//
// The walk stays on the reader's own host, stops on a repeated URL, and keeps
// whatever it already collected if a later page cannot be fetched: a partial
// page list still validates as a chapter, while aborting the whole chapter
// because page 9 failed would lose the eight that worked.
func (m PlainHTML) appendPaginatedPages(chapter *Chapter, doc *goquery.Document, pageURL string) {
	next := strings.TrimSpace(doc.Find("a#nextPage[href]").First().AttrOr("href", ""))
	if next == "" {
		return
	}
	base, err := url.Parse(pageURL)
	if err != nil {
		return
	}
	seen := map[string]bool{pageURL: true}
	for i := 0; next != "" && i < readerPaginationLimit; i++ {
		ref, err := url.Parse(next)
		if err != nil {
			return
		}
		target := base.ResolveReference(ref)
		key := target.String()
		if seen[key] || target.Hostname() != base.Hostname() {
			return
		}
		seen[key] = true

		body, err := http.GetReader(http.RequestParams{URL: key, Referer: pageURL})
		if err != nil {
			return
		}
		nextDoc, err := goquery.NewDocumentFromReader(body)
		body.Close()
		if err != nil {
			return
		}
		m.appendPageImages(chapter, nextDoc, key)
		next = strings.TrimSpace(nextDoc.Find("a#nextPage[href]").First().AttrOr("href", ""))
		base = target
	}
}

// appendPageImages appends the page images of one reader page to the chapter,
// numbering them after the pages already collected.
func (m PlainHTML) appendPageImages(chapter *Chapter, doc *goquery.Document, pageURL string) {
	for _, img := range getPlainHTMLReaderImages(m.site, doc, pageURL) {
		if img == "" {
			// this error is not critical and is not from our side, so just log it out
			color.Yellow("page %d of %s has no URL to fetch from 😕 (will be ignored)", len(chapter.Pages), chapter.GetTitle())
			continue
		}
		if !strings.HasPrefix(img, "http") {
			// A reader occasionally hands back an attribute fragment instead of
			// a URL — oremanga.net yields "width" from a lazy image whose real
			// address goes through a `/_next/image?url=` wrapper. Concatenating
			// that onto the base produced "www.oremanga.netwidth", so a
			// candidate with neither a path separator nor an extension is
			// dropped instead of being requested.
			if !strings.ContainsAny(img, "/.") {
				color.Yellow("page %d of %s has a fragment instead of a URL (%q), ignoring it", len(chapter.Pages), chapter.GetTitle(), img)
				continue
			}
			img = joinImageURL(m.BaseUrl(), img)
		}
		chapter.Pages = append(chapter.Pages, Page{
			Number: int64(len(chapter.Pages)),
			URL:    img,
		})
	}
	chapter.PagesCount = int64(len(chapter.Pages))
}

// chapterFromDoc builds a Chapter from an already parsed reader page
func (m PlainHTML) chapterFromDoc(f Filterable, doc *goquery.Document) *Chapter {
	chapter := &Chapter{
		Title:    f.GetTitle(),
		Number:   f.GetNumber(),
		Language: "en",
	}
	m.appendPageImages(chapter, doc, m.chapterPageURL(f))

	return chapter
}

// chapterPageURL returns the URL of the page being parsed, so the image filter
// can tell a link to another site from a link within the site. The reader URL
// lives on PlainHTMLChapter and both the plain and browser FetchChapter use
// that type; anything else falls back to the series URL, which shares the
// site's own host.
func (m PlainHTML) chapterPageURL(f Filterable) string {
	if c, ok := f.(*PlainHTMLChapter); ok && c.URL != "" {
		return c.URL
	}
	return m.URL
}

// joinImageURL attaches a relative page path to the site's origin. BaseUrl is
// "scheme://host" with no trailing slash, so the separator has to be explicit:
// plain concatenation produced "www.oremanga.netwidth" for a candidate that was
// not a path at all, and would produce "hostmedia/x.webp" for a real path that
// simply lacks a leading slash.
func joinImageURL(base, img string) string {
	base = strings.TrimRight(base, "/")
	if !strings.HasPrefix(img, "/") {
		img = "/" + img
	}
	return base + img
}

// getPlainHTMLImageURL collects the reader's page images without knowing the
// page URL, and therefore cannot drop anchored navigation banners. It is kept
// for callers outside the reader path (utoon has its own page builder).
func getPlainHTMLImageURL(selector string, doc *goquery.Document) []string {
	return getPlainHTMLImageURLFromPage(selector, doc, "")
}

// isNavigationBannerImage reports whether an <img> is a navigation banner
// rather than a page image. A banner is an image wrapped in a link whose
// nearest ancestor <a href> resolves to another host and does not point at an
// image file itself.
//
// This is the rizzfables.com case: its reader ends with a Discord invite
// banner, #readerarea > a[href="https://discord.com/invite/..."] > img, and
// the Image selector "#readerarea img" picks it up as if it were page 30 of
// 29. The test looks at the anchor, not at the image host, because page images
// may legitimately live on a third-party CDN (rizzfables serves its pages from
// cdn.55779955.xyz) while an anchor that leads to a page on the same site is
// still page content (a thumbnail or a pager link).
func isNavigationBannerImage(img *goquery.Selection, pageURL string) bool {
	if pageURL == "" {
		return false
	}
	page, err := url.Parse(pageURL)
	if err != nil || page.Hostname() == "" {
		return false
	}

	// Ancestors are ordered closest first, so First() is the nearest one.
	link := img.ParentsFiltered("a[href]").First()
	if link.Length() == 0 {
		return false
	}
	href := strings.TrimSpace(link.AttrOr("href", ""))
	if href == "" {
		return false
	}
	ref, err := url.Parse(href)
	if err != nil {
		return false
	}
	target := page.ResolveReference(ref)
	if target.Scheme != "http" && target.Scheme != "https" {
		// mailto:, javascript: or data: links do not lead off the page, and
		// they are not image addresses either.
		return false
	}
	// The www. variant of the page's own host is the same site (the browser
	// twin normalizes it the same way).
	host := strings.TrimPrefix(strings.ToLower(target.Hostname()), "www.")
	pageHost := strings.TrimPrefix(strings.ToLower(page.Hostname()), "www.")
	if host == "" || host == pageHost {
		return false
	}

	return !hasImageExtension(target.Path)
}

// isLazyPlaceholderSrc reports whether an <img src> is the shared "not loaded
// yet" asset that a lazy-loading plugin leaves in the DOM until JavaScript
// swaps the real address in. Such a placeholder must not win over data-src:
// a3-lazy-load (the w-number WordPress network) sets src to
// wp-content/plugins/a3-lazy-load/assets/images/lazy_placeholder.gif for every
// page and keeps the real URL in data-src, so trusting src would download the
// same 1x1 gif once per page.
func isLazyPlaceholderSrc(src string) bool {
	lower := strings.ToLower(src)
	return strings.Contains(lower, "lazy_placeholder") ||
		strings.Contains(lower, "lazy-placeholder") ||
		strings.Contains(lower, "lazyload-placeholder")
}

// hasImageExtension reports whether a URL path names an image file, i.e. the
// link around an <img> points at the image itself and not at a page.
func hasImageExtension(path string) bool {
	path = strings.ToLower(path)
	for _, ext := range []string{
		".jpg", ".jpeg", ".png", ".gif", ".webp", ".avif",
		".bmp", ".svg", ".jxl", ".tif", ".tiff", ".ico",
	} {
		if strings.HasSuffix(path, ext) {
			return true
		}
	}
	return false
}

// getPlainHTMLImageURLFromPage collects reader image URLs in DOM order. When
// pageURL is known, images wrapped in a link off the site (and not at an image
// file) are skipped: they are banners, never pages. Passing an empty pageURL
// disables that filter.
func getPlainHTMLImageURLFromPage(selector string, doc *goquery.Document, pageURL string) []string {
	return getPlainHTMLReaderImages(SiteSelector{Image: selector}, doc, pageURL)
}

// getPlainHTMLReaderImages is getPlainHTMLImageURLFromPage with the whole
// selector entry, so the bounded per-site blob hints (ImageBlobArray and
// ImageBlobPrefix) are available to the fallback at the end.
func getPlainHTMLReaderImages(site SiteSelector, doc *goquery.Document, pageURL string) []string {
	selector := site.Image
	// Check for chapImages JavaScript variable first

	html, _ := doc.Html()
	re := regexp.MustCompile(`var chapImages = '([^']+)'`)
	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		// Found chapImages variable, split by comma
		return strings.Split(matches[1], ",")
	}
	// some sites store a plain text array with the urls into a hidden layer
	pimages := doc.Find("#arraydata")
	if pimages.Length() == 1 {
		return strings.Split(pimages.Text(), ",")
	}

	// mangastream/themesia based readers (e.g. sushiscan) embed all the pages
	// of the chapter in a ts_reader javascript call
	re = regexp.MustCompile(`(?s)ts_reader\.run\(.*?"images":\s*\[(.*?)\]`)
	matches = re.FindStringSubmatch(html)
	if len(matches) > 1 {
		urls := regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(matches[1], -1)
		imgs := []string{}
		for _, u := range urls {
			imgs = append(imgs, strings.ReplaceAll(u[1], `\/`, `/`))
		}
		return imgs
	}

	// mangakatana.com assigns each page's real URL from an obfuscated JS
	// array (variable name changes, e.g. `thzq`) into data-src once the page
	// loads: `obj.attr('data-src', thzq[i])`; the <img> tags themselves only
	// ever contain a data-src="#" placeholder in the raw HTML. Find the
	// array's name from that assignment, then pull its literal contents.
	re = regexp.MustCompile(`\.attr\('data-src',\s*(\w+)\[i\]\)`)
	matches = re.FindStringSubmatch(html)
	if len(matches) > 1 {
		arrayRe := regexp.MustCompile(`var\s+` + regexp.QuoteMeta(matches[1]) + `\s*=\s*\[(.*?)\];`)
		arrayMatches := arrayRe.FindStringSubmatch(html)
		if len(arrayMatches) > 1 {
			urls := regexp.MustCompile(`'([^']+)'`).FindAllStringSubmatch(arrayMatches[1], -1)
			imgs := []string{}
			for _, u := range urls {
				imgs = append(imgs, u[1])
			}
			return imgs
		}
	}

	// FoOlSlide readers (e.g. deathtollscans.net) embed the full ordered page
	// list as a proper JSON array in a `var pages = [...]` variable, one
	// object per page with a "url" field; only the current page is actually
	// rendered as an <img> in the HTML. Anchoring on the following
	// `var next_chapter` avoids truncating at a stray "]" inside a string.
	re = regexp.MustCompile(`(?s)var pages\s*=\s*(\[.+?\]);\s*var next_chapter`)
	matches = re.FindStringSubmatch(html)
	if len(matches) > 1 {
		type foolslidePage struct {
			URL string `json:"url"`
		}
		var fpages []foolslidePage
		if err := json.Unmarshal([]byte(matches[1]), &fpages); err == nil {
			imgs := []string{}
			for _, p := range fpages {
				imgs = append(imgs, p.URL)
			}
			return imgs
		}
	}

	// dynasty-scans.com (Dynasty Reader) embeds the full, ordered page list
	// as a JSON array in a `var pages = [...]` blob; only the first page's
	// <img> actually exists in the DOM, the rest are swapped in by JS on
	// navigation, so the Image selector alone would only find one page.
	re = regexp.MustCompile(`(?s)var pages\s*=\s*(\[.*?\]);`)
	matches = re.FindStringSubmatch(html)
	if len(matches) > 1 {
		var pages []struct {
			Image string `json:"image"`
		}
		if err := json.Unmarshal([]byte(matches[1]), &pages); err == nil {
			imgs := []string{}
			for _, p := range pages {
				imgs = append(imgs, p.Image)
			}
			return imgs
		}
	}

	// templetoons.com's reader (Next.js RSC streaming) embeds the page list
	// as a flat JSON array inside a double-escaped JS string, i.e. the raw
	// HTML literally contains `\"pages\":[\"https://...\",...]`. Extract it
	// and unescape the `\"` delimiters.
	re = regexp.MustCompile(`\\"pages\\":\[([^\]]+)\]`)
	matches = re.FindStringSubmatch(html)
	if len(matches) > 1 {
		urls := regexp.MustCompile(`"([^"\\]+)\\?"`).FindAllStringSubmatch(matches[1], -1)
		imgs := []string{}
		for _, u := range urls {
			imgs = append(imgs, u[1])
		}
		return imgs
	}

	// ritharscans.com's Alpine.js reader stores every page's relative path
	// (plus a `baseLink` to prefix them with) inline in an `x-data` attribute:
	// x-data="immersiveReader({ pages: [{"path":"...","width":...},...], baseLink: 'https://.../storage/', ... })"
	reader := doc.Find(`[x-data*="immersiveReader("]`)
	if reader.Length() > 0 {
		xdata := reader.First().AttrOr("x-data", "")
		base := ""
		if m := regexp.MustCompile(`baseLink:\s*'([^']*)'`).FindStringSubmatch(xdata); len(m) > 1 {
			base = m[1]
		}
		paths := regexp.MustCompile(`"path":"([^"]+)"`).FindAllStringSubmatch(xdata, -1)
		imgs := []string{}
		for _, p := range paths {
			imgs = append(imgs, base+strings.ReplaceAll(p[1], `\/`, "/"))
		}
		if len(imgs) > 0 {
			return imgs
		}
	}

	// some sites (e.g. writerscans.com) lazy-load reader images: the <img>
	// only carries a placeholder `src` plus a `uid` attribute, and an inline
	// script builds the real URL from a template literal like
	// `https://cdn.example.com/uploads/${uid}`. If we find that pattern,
	// build each image's URL from its `uid` instead of reading src/data-src.
	re = regexp.MustCompile("`(https?://[^`]+?)\\$\\{uid\\}`")
	matches = re.FindStringSubmatch(html)
	if len(matches) > 1 {
		prefix := matches[1]
		pimages := doc.Find(selector)
		imgs := []string{}
		pimages.Each(func(i int, s *goquery.Selection) {
			if isNavigationBannerImage(s, pageURL) {
				return
			}
			uid := s.AttrOr("uid", "")
			imgs = append(imgs, prefix+uid)
		})
		return imgs
	}

	// init-manga WordPress themes (mangadrama.com) never put page <img> tags in
	// the reader HTML: #chapter-content carries an AES-CBC blob
	// ("InitMangaEncryptedChapter") that the theme decrypts in the browser with
	// the base64 decryption key from InitMangaData and injects as HTML. Decrypt
	// it here so the reader is usable from plain HTTP; without this the page has
	// no image URLs anywhere (not even in script blobs).
	if imgs := initMangaChapterImages(html); len(imgs) > 0 {
		return imgs
	}

	// images are inside picture objects
	pimages = doc.Find(selector)

	imgs := []string{}
	pimages.Each(func(i int, s *goquery.Selection) {
		// Drop linked banners before reading any attribute: a banner is not a
		// page, wherever its src points.
		if isNavigationBannerImage(s, pageURL) {
			return
		}
		// asmotoon.com: pages lazy-load via vanilla-lazyload, so src stays a
		// shared placeholder until the browser scrolls the image into view.
		// The real per-page identifier is always present in the uid
		// attribute, so prefer reconstructing the CDN URL from it.
		if uid := s.AttrOr("uid", ""); uid != "" {
			imgs = append(imgs, "https://cdn.meowing.org/uploads/"+uid)
			return
		}
		src := s.AttrOr("src", "")
		if src == "" || strings.HasPrefix(src, "data:image") || isLazyPlaceholderSrc(src) {
			src = s.AttrOr("data-src", "")
		}
		if src == "" {
			// SvelteKit themes (wamanga.ru) ship pages with no src at all and
			// put the real address in data-source, filled in by the reader.
			src = s.AttrOr("data-source", "")
		}
		if src == "" {
			// lazy-loading readers (hxy4.com and the Chinese themes it shares)
			// keep a 1x1 gif in src and the real address in data-original.
			src = s.AttrOr("data-original", "")
		}
		imgs = append(imgs, strings.Trim(src, " \n\r\t")) // trim whitespaces
	})

	if len(imgs) == 0 {
		// Some WordPress themes (up-manga.com) never render page <img> tags: the
		// ordered page list lives in a ts_reader.run({...}) payload instead.
		// Reuse the parser the profile adapters already use rather than growing
		// a second copy of it here.
		if urls, err := tsReaderImages(html); err == nil && len(urls) > 0 {
			return urls
		}
	}

	// Bounded script-blob fallback. Readers in the Qwik/SvelteKit families put
	// the ordered page URLs in an inline JS/JSON blob and render few or no
	// <img> tags (xcomic: zero; fffdm: page 1 only). Only accept a blob list
	// that is plausible as a chapter (>= 2) and larger than what the DOM
	// already yielded, so a reader whose <img> tags are complete is untouched
	// and a single stray URL cannot replace a real page list.
	if len(imgs) < 2 && site.ImageBlobArray != "" {
		if urls := blobArrayImageURLs(html, site.ImageBlobArray, site.ImageBlobPrefix, pageURL); len(urls) >= 2 && len(urls) > len(imgs) {
			imgs = urls
		}
	}
	if len(imgs) < 2 {
		if urls := scriptImageURLs(doc); len(urls) >= 2 && len(urls) > len(imgs) {
			imgs = urls
		}
	}

	return imgs
}

// initMangaKeyRe matches the base64 decryption key init-manga themes publish
// in their InitMangaData config blob.
var initMangaKeyRe = regexp.MustCompile(`"decryption_key"\s*:\s*"([^"]+)"`)

// initMangaChapterImages decrypts the chapter payload of init-manga based
// WordPress readers (mangadrama.com). Such a reader page ships no page <img>
// tags at all: #chapter-content contains only skeleton blocks plus
//
//	var InitMangaEncryptedChapter = {"ciphertext": "<base64>", "iv": "<hex>", "salt": "<hex>"};
//
// and the theme decrypts it in the browser (PBKDF2-SHA512, 999 iterations,
// 32-byte key from the base64 InitMangaData.decryption_key, AES-CBC) and
// replaces the container's html with the resulting <img> tags. The check is
// deliberately narrow (both the blob and the config key must be present) so
// no other template can be affected.
func initMangaChapterImages(html string) []string {
	if !strings.Contains(html, "InitMangaEncryptedChapter") {
		return nil
	}
	keyMatch := initMangaKeyRe.FindStringSubmatch(html)
	if len(keyMatch) < 2 {
		return nil
	}

	// The blob is JSON with escaped slashes ("...\/juQ\/..."), so it has to be
	// unmarshalled rather than scraped with a regexp: the raw base64 is not
	// decodable until the JSON escapes are resolved.
	var blob struct {
		Ciphertext string `json:"ciphertext"`
		IV         string `json:"iv"`
		Salt       string `json:"salt"`
	}
	if err := json.Unmarshal([]byte(jsonObjectAfter(html, "InitMangaEncryptedChapter")), &blob); err != nil {
		return nil
	}

	passphrase, err := base64.StdEncoding.DecodeString(keyMatch[1])
	if err != nil || len(passphrase) == 0 {
		return nil
	}
	ciphertext, err := base64.StdEncoding.DecodeString(blob.Ciphertext)
	if err != nil || len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil
	}
	iv, err := hex.DecodeString(blob.IV)
	if err != nil || len(iv) != aes.BlockSize {
		return nil
	}
	salt, err := hex.DecodeString(blob.Salt)
	if err != nil || len(salt) == 0 {
		return nil
	}

	block, err := aes.NewCipher(pbkdf2SHA512(passphrase, salt, 999, 32))
	if err != nil {
		return nil
	}
	plain := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, ciphertext)

	// Strip PKCS#7 padding, refusing a padding value that cannot be a real one.
	padding := int(plain[len(plain)-1])
	if padding == 0 || padding > aes.BlockSize || padding > len(plain) {
		return nil
	}
	for _, b := range plain[len(plain)-padding:] {
		if int(b) != padding {
			return nil
		}
	}
	plain = plain[:len(plain)-padding]

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(plain))
	if err != nil {
		return nil
	}
	imgs := []string{}
	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		src := strings.TrimSpace(s.AttrOr("src", ""))
		if src == "" || strings.HasPrefix(src, "data:image") {
			src = strings.TrimSpace(s.AttrOr("data-src", ""))
		}
		if src == "" || strings.HasPrefix(src, "data:image") {
			return
		}
		imgs = append(imgs, src)
	})
	return imgs
}

// jsonObjectAfter returns the first complete JSON object that appears after
// marker in html, or "" when there is none. The scan is string- and
// escape-aware, so braces or quotes inside string values cannot truncate it.
func jsonObjectAfter(html, marker string) string {
	at := strings.Index(html, marker)
	if at < 0 {
		return ""
	}
	start := strings.Index(html[at:], "{")
	if start < 0 {
		return ""
	}
	start += at
	depth := 0
	inString, escaped := false, false
	for i := start; i < len(html); i++ {
		c := html[i]
		if inString {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return html[start : i+1]
			}
		}
	}
	return ""
}

// pbkdf2SHA512 derives a key the way CryptoJS.PBKDF2 does for the init-manga
// themes (SHA-512 HMAC, single block chain). Only callers inside this file use
// it, so it stays unexported and dependency-free.
func pbkdf2SHA512(password, salt []byte, iterations, keyLen int) []byte {
	const hashLen = 64 // sha512 output size
	blocks := (keyLen + hashLen - 1) / hashLen
	out := make([]byte, 0, blocks*hashLen)
	for block := 1; block <= blocks; block++ {
		mac := hmac.New(sha512.New, password)
		mac.Write(salt)
		var counter [4]byte
		binary.BigEndian.PutUint32(counter[:], uint32(block))
		mac.Write(counter[:])
		u := mac.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iterations; i++ {
			mac = hmac.New(sha512.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

// scriptImageURLRe matches absolute image URLs inside inline <script> blobs.
// The character class stops at quotes/backslashes/whitespace so JSON and JS
// string delimiters do not leak into the URL.
var scriptImageURLRe = regexp.MustCompile(`(?i)https?://[^\s"'<>\\]+?\.(?:webp|jpg|jpeg|png|avif)(?:[?#][^\s"'<>\\]*)?`)

// scriptImageLimit bounds how many URLs one reader page may contribute from
// its script blobs. A chapter is at most a few hundred pages; anything past
// this is a data blob, not a reader.
const scriptImageLimit = 400

// scriptImageURLs collects absolute image URLs from the page's inline
// <script> blobs, in document order and de-duplicated. It is a fallback for
// readers that ship every page URL inside a JS/JSON payload and render no (or
// almost no) <img> tags. Restricting the scan to <script> keeps ordinary
// recommendation/sidebar <img> thumbnails out.
func scriptImageURLs(doc *goquery.Document) []string {
	seen := map[string]bool{}
	imgs := []string{}
	doc.Find("script").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		text := strings.ReplaceAll(s.Text(), `\/`, `/`)
		for _, u := range scriptImageURLRe.FindAllString(text, -1) {
			if seen[u] {
				continue
			}
			seen[u] = true
			imgs = append(imgs, u)
			if len(imgs) >= scriptImageLimit {
				return false
			}
		}
		return true
	})
	return imgs
}

// blobArrayImageURLs reads a named inline JS array of page paths (e.g.
// fffdm.com's `cont:[...]`) and turns it into absolute URLs, prefixing
// relative entries with prefix or resolving them against pageURL. The site
// hint is needed because the generic scanner only accepts absolute URLs and
// these entries are bare paths.
func blobArrayImageURLs(html, name, prefix, pageURL string) []string {
	if name == "" {
		return nil
	}
	re := regexp.MustCompile(`(?s)(?:^|[^\w$])` + regexp.QuoteMeta(name) + `\s*:\s*\[(.*?)\]`)
	match := re.FindStringSubmatch(html)
	if len(match) < 2 {
		return nil
	}
	var entries []string
	if err := json.Unmarshal([]byte("["+match[1]+"]"), &entries); err != nil {
		return nil
	}
	base, _ := url.Parse(pageURL)
	seen := map[string]bool{}
	imgs := []string{}
	for _, entry := range entries {
		entry = strings.TrimSpace(strings.ReplaceAll(entry, `\/`, `/`))
		if entry == "" {
			continue
		}
		if !strings.HasPrefix(entry, "http") {
			switch {
			case prefix != "":
				entry = strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(entry, "/")
			case base != nil:
				ref, err := url.Parse(entry)
				if err != nil {
					continue
				}
				entry = base.ResolveReference(ref).String()
			default:
				continue
			}
		}
		if seen[entry] {
			continue
		}
		seen[entry] = true
		imgs = append(imgs, entry)
	}
	return imgs
}

// sanitizeTitle sanitizes titles, trimming and removing extra spaces from titles
func sanitizeTitle(title string) string {
	spaces := regexp.MustCompile(`\s+`)
	title = spaces.ReplaceAllString(title, " ")
	title = strings.TrimSpace(title)

	return title
}

// siteSelectors is the ordered table of plain-HTML templates. Order is
// important, since several templates share very similar markup: the first
// entry that yields a usable chapter wins, so new entries are appended at the
// end with a row selector specific enough not to steal another template.
var siteSelectors = []SiteSelector{
	// tcbonepiecechapters.com (former tcbscans.com)
	{
		Title:        "h1",
		Rows:         "main .mx-auto .grid .col-span-2 a",
		Chapter:      ".font-bold",
		ChapterTitle: ".text-gray-500",
		Image:        "picture img",
	},
	// asurascans.com (former asuratoon.com)
	{
		Title:        "h1",
		Rows:         `a[data-astro-prefetch][href*="/chapter/"]`,
		Chapter:      "span.font-medium",
		ChapterTitle: "span.font-medium",
		Image:        "img[data-page-index]",
	},
	// sanascans.com: same Astro-based reader template family as
	// asurascans.com, but chapter URLs use "/chapter-N" (hyphen) instead
	// of "/chapter/N" (slash), so the two selectors don't collide. The
	// series page has several decorative <h1> stat labels (Status, Type,
	// Chapters, Last update) alongside the real title, so a plain "h1"
	// selector would concatenate all of them - scope it to the one with
	// itemprop="name". Recent chapters are often coin-locked (paid early
	// access) and render with zero page images (no error, just an empty
	// chapter) - pick an older/free chapter when testing.
	{
		Title:        `h1[itemprop="name"]`,
		Rows:         `a[data-astro-prefetch][href*="/chapter-"]`,
		Chapter:      "span.font-medium",
		ChapterTitle: "span.font-medium",
		Image:        "img[data-reader-page-image]",
	},
	// zonatmo.org (TuMangaOnline, former zonatmo.com)
	{
		Title:        "h1.element-title",
		Rows:         "li.upload-link",
		Chapter:      ".chapter-number",
		ChapterTitle: ".chapter-number",
		Link:         ".chapter-detail a.btn-primary",
		Image:        "img.reader-image",
	},
	// mangapill.com: each chapter row is a plain <a> with the chapter
	// number as its own text (no dedicated child selector), hence the
	// empty Chapter/ChapterTitle (see FetchChapters)
	{
		Title: "h1",
		Rows:  "#chapters [data-filter-list] a",
		Image: "img.js-page",
	},
	// demonicscans.org: reader page embeds the real (non-lazy) image
	// src directly, no JS variable needed
	{
		Title: "h1",
		Rows:  "#chapters-list li",
		Link:  "a",
		Image: "img.imgholder",
	},
	// mangakatana.com: reader page images never land in the HTML as real
	// <img src>/data-src (they stay as data-src="#" placeholders), they
	// are only assigned client-side from an obfuscated JS array (see
	// getPlainHTMLImageURL), so this Image selector is mostly unused
	{
		Title:        "h1.heading",
		Rows:         ".chapters tr",
		Chapter:      ".chapter a",
		ChapterTitle: ".chapter a",
		Link:         ".chapter a",
		Image:        "#imgs img",
	},
	// hentaimanga.me: its ordered chapter list also matches the Kiru row
	// selector below, but page images are inside the reader's strip container.
	{
		Title: "section.series-hero h1",
		Rows:  "section.chapter-panel ol#chapter-list > li > a[href]",
		Image: "div.chapter-content[data-reader] div.reader-pages > img",
	},
	// Fliptru renders the reader images directly. Limit this selector to
	// series whose chapter list has no load-more control.
	{
		Title: "h1 a[href^='/comic/']",
		Rows:  "body:not(:has(#chapters-load-more)) #chapterListContainer .chapter-list-item a[href^='/comic/']",
		Image: "div.comic_page_image > img",
	},
	// rawkuma.net: raw (Japanese) manga, Kiru WordPress theme. The reader
	// page looks JS-rendered (images load via a "chapter" JS module) but
	// the page URLs are already plain <img src='...'> tags (single-quoted
	// attrs, still fine for goquery) inside a `[data-image-data]` section
	// in the initial HTML - no browser needed. Plain "h1" is ambiguous: an
	// info-sidebar "Last Updates" label is also an <h1> earlier in the
	// DOM, so the title selector must be scoped to the real series title.
	{
		Title:        `h1[itemprop="name"]`,
		Rows:         "#chapter-list [data-chapter-number]",
		Chapter:      "span",
		ChapterTitle: "span",
		Link:         "a",
		Image:        "[data-image-data] img",
	},
	// dynasty-scans.com: chapters are <a class="name"> rows inside a
	// <dl class="chapter-list">; volume headers are sibling <dt>s so a
	// plain descendant selector already skips them. The row is the link
	// itself (empty Chapter/ChapterTitle/Link, like mangapill above).
	// Reader pages only place the first page's <img> in the DOM; the
	// rest come from a `var pages = [...]` JSON blob handled in
	// getPlainHTMLImageURL, so Image here is just a fallback.
	{
		Title: ".tag-title b",
		Rows:  "dl.chapter-list dd a.name",
		Image: "#reader img",
	},
	// mangaread.org & manhuaplus.com: plain-HTTP Madara wordpress themes
	// (not cloudflare-walled, unlike the toongod/dragontea/manhuaus group
	// in plainhtmlbrowser.go). The full chapter list ships in the series
	// page HTML (no ajax pagination) and reader pages are single-page.
	// manhuaplus prunes old chapters (pruned URLs soft-404 to the series
	// page with HTTP 200); the list is still complete for what's
	// downloadable, so nothing to work around here.
	madaraAjaxSelector,
	// mangastream/themesia WordPress themes reachable over plain HTTP
	// (same markup as the cloudflare-gated sushiscan.net in
	// plainhtmlbrowser.go): silentquill.net, lagoonscans.com,
	// rokaricomics.com and violetscans.org (witchscans.com moved to
	// witchtoons.net on a different platform; see the witchtoons
	// grabber). Reader pages embed all pages in a ts_reader.run(...)
	// blob, already handled by getPlainHTMLImageURL, so Image is just a
	// fallback here. Some of these coin-paywall their most recent
	// chapters (no href / no images in the HTML); test with an older,
	// unlocked chapter. Rows requires .chapternum so a bare #chapterlist
	// wrapper on an unrelated site (e.g. mangahere.cc) can't match this
	// entry, and Title is scoped by itemprop because some of these
	// (violetscans) also render decorative <h1> stat labels
	// (Type/Status/Views).
	{
		Title:        `h1[itemprop="name"]`,
		Rows:         "#chapterlist li:has(.chapternum)",
		Chapter:      ".chapternum",
		ChapterTitle: ".chapternum",
		Link:         "a",
		Image:        "#readerarea img",
	},
	// templetoons.com (Temple Scan): Next.js RSC-streamed page, but
	// server-rendered, so plain HTTP already gets the full chapter list
	// (unlike mangak.io, no need to reach for the __NEXT_DATA__ blob).
	// Each row is itself the <a> (Link empty), the chapter number lives
	// in a nested h1. Reader pages embed the page list as a flat JSON
	// "pages" array handled by getPlainHTMLImageURL, so Image is unused
	// but kept as a fallback.
	{
		Title:        "h1.text-3xl",
		Rows:         "div.grid.grid-cols-6 > a",
		Chapter:      "h1",
		ChapterTitle: "h1",
		Image:        "img",
	},
	// furyosociety.com: French scanlation site on the FoOlSlide engine.
	// Each chapter is listed twice (a desktop <div> and a mobile <a>);
	// only the mobile <a> is itself the reader link, so scoping Rows to
	// it avoids duplicate chapters. The reader page renders every page
	// image server-side (no ajax pagination), so a plain selector works.
	{
		Title:        "h1.fs-comic-title",
		Rows:         ".fs-chapter-list a.element.mobile",
		Chapter:      ".title-grp .title",
		ChapterTitle: ".name",
		Image:        ".fs-reader-page-container img",
	},
	// reader.deathtollscans.net: FoOlSlide reader. The reader page only
	// renders the current page's <img class="open">, but embeds every
	// page's URL in a `var pages = [...]` JSON blob (see
	// getPlainHTMLImageURL), so the Image selector below is just a
	// fallback/documentation of what a single rendered page looks like.
	{
		Title:        "h1.title",
		Rows:         ".list .element",
		Chapter:      ".title a",
		ChapterTitle: ".title a",
		Link:         ".title a",
		Image:        "img.open",
	},
	// elftoon.com: mangastream/themesia theme (same family as
	// sushiscan.net, see plainhtmlbrowser.go), reachable over plain HTTP
	// with no cloudflare. Some recent chapters are gem/coin-locked behind
	// a modal (href="#"), so Rows only matches rows whose overlay link is
	// a real URL; the reader page's images come from the embedded
	// ts_reader javascript call, already handled generically.
	{
		Title:        "h1",
		Rows:         `#chapterlist li:has(a.chapter-link-overlay[href^="http"])`,
		Chapter:      ".chapternum",
		ChapterTitle: ".chapternum",
		Link:         "a.chapter-link-overlay",
		Image:        "#readerarea img",
	},
	// asmotoon.com (Asmodeus Scans): chapter rows are plain <a> children
	// of #chapters. The reader lazy-loads pages, so most <img> keep a
	// shared placeholder src until scrolled into view; the real per-page
	// id always lives in the img's uid attribute (see
	// getPlainHTMLImageURL), so src/data-src are only used as a fallback.
	{
		Title:        "h1",
		Rows:         "#chapters > a",
		Chapter:      ".text-sm.truncate",
		ChapterTitle: ".text-sm.truncate",
		Image:        "img.myImage",
	},
	// madarascans.com/.org: mangareader/themesia theme; the reader page
	// already carries all its images in a ts_reader.run(...) blob (see
	// getPlainHTMLImageURL) so the Image selector is only a fallback.
	// Recent chapters are paywalled ("locked" class, no ts_reader blob in
	// the plain HTML) and simply won't parse any pages; only free
	// chapters are downloadable.
	{
		Title:        "h1",
		Rows:         ".ch-item",
		Chapter:      ".ch-num",
		ChapterTitle: ".ch-num",
		Link:         "a.ch-main-anchor",
		Image:        "#readerarea img",
	},
	// ritharscans.com: chapter pages aren't in <img> tags at all, they're
	// parsed out of an Alpine.js `immersiveReader(...)` blob (see
	// getPlainHTMLImageURL), so Image is unused but set for consistency
	// writerscans.com: each chapter row is a plain <a> inside #chapters;
	// reader page images are lazy-loaded (a placeholder `src` and a `uid`
	// attribute), see the getPlainHTMLImageURL template-literal fallback
	// mistscans.com (former Arven Scans members): each chapter row is the
	// <a> itself (no dedicated Link), the number lives in a child span
	// (see FetchChapters/Chapter), and reader images are lazy-loaded
	// client-side from a `uid` attribute (see getPlainHTMLImageURL)
	{
		Title:        "h1",
		Rows:         "#chapters a",
		Chapter:      ".text-sm.truncate",
		ChapterTitle: ".text-sm.truncate",
		Image:        "img",
	},
	// en-thunderscans.com: mangastream/themesia theme (reader page uses
	// ts_reader.run, already handled generically). Some recent chapters
	// are coin-locked premium content whose row has no href (just a
	// data-bs-toggle modal trigger); the `a[href]` filter on Rows keeps
	// those out of the chapter list entirely instead of yielding bogus
	// URLs. Title uses a specific class because the page has several
	// unrelated bare <h1> tags (Type, Status, Released...) whose text
	// would otherwise get concatenated in.
	{
		Title:        "h1.entry-title",
		Rows:         "#chapterlist li[data-num] a[href]",
		Chapter:      ".chapternum",
		ChapterTitle: ".chapternum",
		Image:        ".readercontent img",
	},
	// writerscans.com & mistscans.com (meowing.org platform): each chapter
	// row is a plain <a> inside #chapters; reader page images are lazy-loaded
	// (a placeholder `src` and a `uid` attribute), see the
	// getPlainHTMLImageURL template-literal fallback. Image is a union so it
	// matches both sites' reader markup.
	{
		Title:        "h1",
		Rows:         "#chapters a",
		Chapter:      ".text-sm.truncate",
		ChapterTitle: ".text-sm.truncate",
		Image:        "img.myImage, #pages img",
	},
	// manhwagalaxy.com: chapter rows are <li> wrappers whose anchor carries
	// the "Chapter N" text, so the row itself is not the link. The reader
	// page ships every page's real URL twice (src and data-src are the same
	// file), no JS array involved.
	{
		Title:        "h1",
		Rows:         "ul.row-content-chapter li",
		Chapter:      "a.chapter-name",
		ChapterTitle: "a.chapter-name",
		Link:         "a",
		Image:        "div.read-content img",
	},
	// lector-mangas.lat: rows carry their number in a data-chapter-num
	// attribute but the visible label says "Capítulo N" (Spanish), so the
	// Chapter selector must read that text - the URL uses "capitulo-N",
	// which urlChapterNumberRe does not match.
	{
		Title:        "h1.info-title",
		Rows:         "#chapters-list div[data-chapter-num]",
		Chapter:      ".d-flex.justify-space-between",
		ChapterTitle: ".d-flex.justify-space-between",
		Link:         "a",
		Image:        "div.reader-page-wrap img",
	},
	// nyxscans.com: same Astro reader family as sanascans/asurascans, but the
	// prefetch attribute is data-start-prefetch (and a bare one also matches
	// the whole nav, hence the href filter). Chapter 1 is only reachable from
	// the "Start Reading" call to action, and the newest chapter is
	// coin-locked: the row keeps its href but the reader has no pages.
	{
		Title:        `h1[itemprop="name"]`,
		Rows:         `a[data-start-prefetch][href*="/chapter-"]`,
		Chapter:      ".font-medium",
		ChapterTitle: ".font-medium",
		Image:        "img[data-reader-page-image]",
	},
	// mangafox.fun & mangaonline.fun: plain-HTTP catalogues of the MangaHub
	// engine (mangahub.us serves the same markup). mangahub.io itself stays
	// on plain-html-browser because it is behind a managed challenge, but
	// these hosts answer plain HTTP. Many chapter rows carry a second,
	// legacy <a> (chapter-<bignum>); Link:"a" takes the first match per row,
	// which is always the canonical URL, so the list is not doubled.
	{
		Title: "h1",
		Rows:  "#chapters-tab li.list-group-item",
		Link:  "a",
		Image: "#mangareader img",
	},
	// toongod.cc: custom PHP theme, plain-HTTP catalogue. The reading area
	// also carries sidebar cover thumbnails inside .reading-content, but
	// they are remote-host thumbnails and get dropped by the banner filter.
	{
		Title:        "h1.main-info-title",
		Rows:         "ul.chapter-list li",
		Link:         "a",
		Chapter:      "span.chapter-name",
		ChapterTitle: "span.chapter-name",
		Image:        "div.reading-content img",
	},
	// wamanga.ru: SvelteKit reader. Chapter rows are swiper slides, the
	// number lives in the row, and page <img> tags carry no src — the real
	// address is in data-source (read by the generic collector).
	{
		Title:   "h1.title-info-name",
		Rows:    "div.title-info-chapters swiper-slide",
		Link:    `a[href*="glava-"]`,
		Chapter: "div.chapters-minimal-preview-number",
		Image:   "img.reader-page",
	},
	// karikari.app: Next.js catalogue. The chapter list is rendered
	// server-side under #sec-capitulos and the reader tags its pages with
	// alt="Page N".
	{
		Title:   "h1",
		Rows:    `section#sec-capitulos a[href^="/ler/"]`,
		Link:    `a[href^="/ler/"]`,
		Chapter: "p.kk-body-strong",
		Image:   `img[alt^="Page "]`,
	},
	// hxy4.com: 布丁漫画 theme. Rows are "第1话" labels, the reader keeps a
	// 1x1 gif in src and the page address in data-original, and one chapter
	// spans several reader pages behind `<a id="nextPage">`.
	{
		Title: "h1",
		Rows:  "ul#detail-list-select li",
		Link:  "a",
		Image: "img.lazy",
	},
	// xcomic.me / xcomic.net / yona.to: one Qwik SSR backend (the latter
	// two redirect to comik.to). The /title/<id> page only aggregates the
	// per-source entries and their latest chapters, so the full chapter
	// list lives on /source/<id>; Rows is scoped to the chapter grid's
	// columns-1 wrapper so a /title page cannot be mistaken for one (it
	// would otherwise yield only the five latest chapters). Reader pages
	// contain no <img> at all: the ordered page URLs sit in a
	// <script type="qwik/state"> blob as "imageUrls",4,[0,"https://..."].
	// The bounded script-blob fallback in getPlainHTMLReaderImages reads
	// them; Image is only a fallback/documentation of the empty DOM.
	{
		Title:     `meta[property="og:title"]`,
		TitleAttr: "content",
		TitleCut:  " ::",
		Rows:      `div.columns-1 a[href^="/chapter/"]`,
		Image:     "img",
	},
	// www.fffdm.com (风之动漫, Chinese): SvelteKit. Chapter rows are the
	// <a> elements themselves inside the chapter grid and link to
	// "../<series>/<n>/" (the number is parsed from the URL; the visible
	// label has no "第N话" prefix). The reader page renders only page 1
	// (<img id="mhpic">); the rest are bare paths in an inline
	// `cont:[...]` array that must be joined with the site's CDN, hence
	// the per-entry blob hint: the generic scanner only accepts absolute
	// URLs, so it cannot see this array.
	{
		Title:           "h2.font-semibold",
		TitleCut:        "漫画",
		Rows:            `ul.grid a[href^="../"]`,
		Image:           "#mhpic",
		ImageBlobArray:  "cont",
		ImageBlobPrefix: "https://img.fzacg.com/",
	},
	// mangadrama.com: WordPress with a UIKit-based "init-manga" theme.
	// Chapter rows are div.uk-position-relative children of
	// div.chapter-list, each wrapping <a class="uk-button"
	// href=".../chapter-N/">; the label is a bare "Chapter N" inside
	// div.uk-flex-none (lock icons on recent chapters don't remove the
	// href). Reader pages carry no readable <img> at all: #chapter-content
	// holds an AES-CBC "InitMangaEncryptedChapter" blob that the theme
	// decrypts client-side with InitMangaData.decryption_key, so
	// getPlainHTMLReaderImages decrypts it before looking at the DOM (see
	// initMangaChapterImages); Image documents what the decrypted HTML
	// contains.
	{
		Title:        "h1#manga-title",
		Rows:         `div.chapter-list > div.uk-position-relative:has(a[href*="/chapter-"])`,
		Chapter:      "div.uk-flex-none",
		ChapterTitle: "div.uk-flex-none",
		Link:         `a.uk-button[href*="/chapter-"]`,
		Image:        "#chapter-content img",
	},
	// w-number WordPress network (w85.thetowerofgod.com,
	// w14.maid-sama.com, ...): each series is its own host and the homepage
	// IS the series page, so no /manga/<slug>/ path identifies it. The whole
	// chapter list is the "All Chapters" widget rendered into
	// div#Chapters_List (nested ul/li, one <a href=".../manga/<slug>-
	// chapter-N/"> per chapter, newest first); the "Latest Chapters"
	// sidebar repeats ten of those anchors but lives outside that div.
	// Reader pages are the theme's Blogger embed: the raw HTML carries each
	// page twice, once as an a3-lazy-load <img class="lazy"
	// src=".../lazy_placeholder.gif" data-src="https://1.bp.blogspot.com/
	// .../s15000/NNN.jpg"> and once as a <noscript> fallback carrying the
	// same real URL in src. net/html parses <noscript> content as text, so
	// goquery only ever sees the lazy node; isLazyPlaceholderSrc then makes
	// data-src win over the shared gif. Other series on the network (w14)
	// skip the lazy plugin entirely and ship plain <img src>, which the same
	// selector also collects.
	{
		Title: "h1.entry-title",
		Rows:  `#Chapters_List a[href*="chapter-"]`,
		Image: "div.entry-content img",
	},
}
