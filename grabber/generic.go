// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
	"github.com/elboletaire/manga-downloader/profile"
)

// genericSpec describes the default DOM contract of a supported family. Every
// selector can be overridden per profile, but a profile can never supply code.
type genericSpec struct {
	titleSel   string
	chapterSel string
	linkSel    string
	imageSel   string
	// styleList marks the Madara reader contract: a chapter served in "paged"
	// mode (it contains #single-pager) must be re-fetched with ?style=list,
	// which returns the whole chapter as one list of images. The paged URL
	// only ever exposes the current image and a chapter dropdown; treating
	// that dropdown as page links silently downloads other pages/chapters.
	styleList  bool
	searchItem string
	searchLink string
	// pageJSON marks families that do not expose page <img> elements but embed
	// a JSON array of page objects in a script (FoolSlide's `var pages = [...]`).
	// When set, page URLs are read from that array instead of imageSel.
	pageJSON string
	// tsReader marks families that do not render the chapter images into the
	// DOM at all and instead hand a `ts_reader.run({...})` payload to their own
	// JavaScript (MangaThemesia's reader). It is only consulted when imageSel
	// produced no images, so it can never override images present in the page.
	tsReader bool
	// searchPostField, when set, makes search a POST to the family's relative
	// search path with this form field instead of the GET template used by the
	// WordPress families.
	searchPostField string
	// searchPath is the relative endpoint used together with searchPostField
	// (FoolSlide defaults to "search/"; a profile can override it).
	searchPath string
}

var genericSpecs = map[string]genericSpec{
	profile.FamilyMadara: {
		titleSel:   "h1",
		chapterSel: "li.wp-manga-chapter",
		linkSel:    "a[href]",
		imageSel:   "div.reading-content img",
		styleList:  true,
		searchItem: ".c-tabs-item__content",
		searchLink: "h3 a, a[href]",
	},
	profile.FamilyMangaReader: {
		titleSel:   "h1",
		chapterSel: "#chapterlist > ul > li, #en-chapters > li.chapter-item",
		linkSel:    "a[href]",
		imageSel:   "div#readerarea img, .container-reader-chapter > div > img",
		// Several MangaReader installs pair the MangaReader chapter list with
		// the MangaThemesia reader, so the chapter page carries an empty
		// #readerarea and the page list only inside ts_reader.run({...}).
		// This is a fallback that runs solely when the DOM yields no images.
		tsReader:   true,
		searchItem: ".manga-item, .listupd .bs",
		searchLink: "a[href]",
	},
	profile.FamilyMangaThemesia: {
		titleSel:   "h1.entry-title, h1",
		chapterSel: "#chapterlist li",
		linkSel:    "a[href]",
		imageSel:   "#readerarea img",
		tsReader:   true,
		searchItem: ".listupd .bs .bsx",
		searchLink: "a[href]",
	},
	profile.FamilyFoolSlide: {
		titleSel:        "h1.title, h1",
		chapterSel:      "div.list div.element, div.group div.element",
		linkSel:         ".title a, a[title]",
		imageSel:        "",
		searchItem:      "div.list div.group, div.group",
		searchLink:      ".title a, a[title]",
		pageJSON:        "var pages =",
		searchPostField: "search",
		searchPath:      "search/",
	},
}

// ProfileAdapter is the generic, declarative adapter for one family. It is
// only ever constructed for enabled, verified profiles.
type ProfileAdapter struct {
	*Grabber
	family   string
	set      *profile.Set
	loadErr  error
	prof     profile.Profile
	spec     genericSpec
	doc      *goquery.Document
	title    string
	chapters Filterables
}

// NewProfileAdapter builds a family adapter backed by the embedded profiles
// plus the user's runtime store, so profiles enabled locally are usable
// without rebuilding the binary.
func NewProfileAdapter(g *Grabber, family string) *ProfileAdapter {
	set, err := profile.Active()
	return newProfileAdapter(g, family, set, err)
}

// NewProfileAdapterFromSet is the explicit-set constructor used by tests and
// by CLI commands that validate an external profile bundle without installing
// it. Callers must pass an already validated set.
func NewProfileAdapterFromSet(g *Grabber, family string, set *profile.Set) *ProfileAdapter {
	return newProfileAdapter(g, family, set, nil)
}

// NewProfileAdapterForProfile binds one validated profile directly. It is used
// by `search` and `download --profile` style commands; the profile must already
// be enabled and verified.
func NewProfileAdapterForProfile(g *Grabber, p profile.Profile) *ProfileAdapter {
	a := newProfileAdapter(g, p.Family, nil, nil)
	a.prof = p
	a.spec = applyOverrides(genericSpecs[p.Family], p.Selectors)
	return a
}

func newProfileAdapter(g *Grabber, family string, set *profile.Set, err error) *ProfileAdapter {
	spec, ok := genericSpecs[family]
	if !ok {
		err = fmt.Errorf("unknown profile family %q", family)
	}
	return &ProfileAdapter{Grabber: g, family: family, set: set, loadErr: err, spec: spec}
}

// Test matches the URL host against enabled profiles and confirms the page
// really exposes a chapter listing. Host matching alone is never enough.
//
// Direct-profile adapters (built by NewProfileAdapterForProfile) intentionally
// work for unverified profiles: verification has to be possible before a
// profile is enabled, otherwise the state machine deadlocks.
func (a *ProfileAdapter) Test() (bool, error) {
	if a.loadErr != nil {
		return false, a.loadErr
	}
	u, err := url.Parse(a.URL)
	if err != nil || u.Hostname() == "" {
		return false, nil
	}
	var p profile.Profile
	if a.set != nil {
		var ok bool
		p, ok = a.set.Match(a.family, u.Hostname())
		if !ok {
			return false, nil
		}
	} else if a.prof.ID != "" {
		p = a.prof
		if p.Family != a.family || !p.MatchesHost(u.Hostname()) {
			return false, nil
		}
	} else {
		return false, errors.New("no profile set loaded")
	}
	// Content classification is not an identification rule. A profile's adult
	// label used to short-circuit here, which made every adult site invisible
	// to the generic families ("Site not recognised") even when the markup was
	// identical to a general one. Whether an adult profile may be *used* is a
	// separate, explicit decision taken at activation/enable time; whether it
	// can be *recognised* depends only on the page.
	if err := checkAllowedURL(u, p.Limits.AllowPrivateHosts); err != nil {
		return false, fmt.Errorf("profile %s: %w", p.ID, err)
	}
	a.prof = p
	a.spec = applyOverrides(genericSpecs[p.Family], p.Selectors)

	doc, err := a.fetchDoc(a.URL, a.prof.BaseURL)
	if err != nil {
		return false, fmt.Errorf("profile %s: %w", p.ID, err)
	}
	chapters := a.parseChapters(doc)
	if len(chapters) == 0 && a.family == profile.FamilyMadara {
		// Madara ships a "chapter list is loaded via AJAX" mode: the series
		// page carries no chapter rows at all and the theme fills the list by
		// POSTing to <series>/ajax/chapters. Without this fallback such a site
		// is readable in a browser but reports "no chapters found" here, which
		// is what P24 hit on eight candidates.
		chapters = a.madaraAjaxChapters()
	}
	if len(chapters) == 0 {
		return false, fmt.Errorf("profile %s: no chapters found on %s", p.ID, u.Hostname())
	}
	a.doc = doc
	a.chapters = chapters
	a.title = a.extractTitle(doc)
	return true, nil
}

// FetchTitle returns the series title from the page, with an OpenGraph
// fallback for themes that do not use an h1.
// ValidateRedirect applies the profile's private-host policy to image
// redirects. downloader.FetchChapter detects this method on the Site and wires
// it into http.RequestParams, so a page URL cannot bounce into the LAN.
func (a *ProfileAdapter) ValidateRedirect(u *url.URL) error {
	return checkAllowedURL(u, a.allowPrivateHosts())
}

// MaxRedirects is the profile's bounded redirect budget for image downloads.
func (a *ProfileAdapter) MaxRedirects() int {
	if a.prof.ID == "" {
		return 3
	}
	if n := a.prof.Limits.MaxRedirects; n > 0 {
		return n
	}
	return 3
}

func (a *ProfileAdapter) allowPrivateHosts() bool {
	return a.prof.ID != "" && a.prof.Limits.AllowPrivateHosts
}

func (a *ProfileAdapter) FetchTitle() (string, error) {
	if a.title != "" {
		return a.title, nil
	}
	doc, err := a.fetchDoc(a.URL, a.prof.BaseURL)
	if err != nil {
		return "", err
	}
	a.title = a.extractTitle(doc)
	if a.title == "" {
		return "", errors.New("profile: no title found")
	}
	return a.title, nil
}

// FetchChapters returns the parsed listing from the cached document.
func (a *ProfileAdapter) FetchChapters() (Filterables, []error) {
	if a.chapters != nil {
		return a.chapters, nil
	}
	doc, err := a.fetchDoc(a.URL, a.prof.BaseURL)
	if err != nil {
		return nil, []error{err}
	}
	parsed := a.parseChapters(doc)
	if len(parsed) == 0 && a.family == profile.FamilyMadara {
		parsed = a.madaraAjaxChapters()
	}
	if len(parsed) == 0 {
		return nil, []error{errors.New("profile: no chapters found")}
	}
	return parsed, nil
}

// madaraAjaxChapters fetches the chapter list from the Madara AJAX endpoint and
// parses it with the family selectors. It is a fallback only: callers ask for it
// when the series page itself produced no rows.
func (a *ProfileAdapter) madaraAjaxChapters() Filterables {
	ajaxURL, ok := madaraAjaxChaptersURL(a.URL)
	if !ok {
		return nil
	}
	body, err := a.fetchDocBytes(ajaxURL, a.prof.BaseURL, url.Values{})
	if err != nil {
		return nil
	}
	adoc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil
	}
	return a.parseChapters(adoc)
}

// madaraAjaxChaptersURL turns a Madara series URL into its chapter AJAX
// endpoint: <series>/ajax/chapters. The series path is theme-specific
// (/manga/<slug>/, /comic/<slug>/, /series/<slug>/), but the AJAX route is the
// same relative suffix everywhere, so the path itself is the base. Pages with
// no series path are refused instead of guessing an endpoint.
func madaraAjaxChaptersURL(seriesURL string) (string, bool) {
	u, err := url.Parse(seriesURL)
	if err != nil || u.Host == "" {
		return "", false
	}
	path := strings.Trim(u.Path, "/")
	if path == "" {
		return "", false
	}
	return u.Scheme + "://" + u.Host + "/" + path + "/ajax/chapters", true
}

// FetchChapter walks the chapter's pages and collects validated image URLs.
func (a *ProfileAdapter) FetchChapter(f Filterable) (*Chapter, error) {
	c, ok := f.(*ProfileChapter)
	if !ok {
		return nil, fmt.Errorf("profile %s: unexpected chapter type %T", a.prof.ID, f)
	}
	body, err := a.fetchDocBytes(c.URL, a.prof.BaseURL, nil)
	if err != nil {
		return nil, err
	}
	if a.spec.pageJSON != "" {
		return a.fetchJSONPages(c, body)
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	docURL := c.URL
	if a.spec.styleList && doc.Find("#single-pager").Length() > 0 {
		// Madara serves a chapter in "paged" mode by default: one image per
		// page plus a #single-pager dropdown. ?style=list returns the whole
		// chapter on one page, which is what we actually want to download.
		listURL, err := styleListURL(c.URL)
		if err != nil {
			return nil, fmt.Errorf("profile %s: %w", a.prof.ID, err)
		}
		listBody, err := a.fetchDocBytes(listURL, a.prof.BaseURL, nil)
		if err != nil {
			return nil, err
		}
		doc, err = goquery.NewDocumentFromReader(bytes.NewReader(listBody))
		if err != nil {
			return nil, err
		}
		body = listBody
		docURL = listURL
	}

	var urls []string
	images := map[string]bool{}
	appendImages := func(d *goquery.Document, pageBase string) {
		d.Find(a.spec.imageSel).EachWithBreak(func(_ int, s *goquery.Selection) bool {
			if len(urls) >= a.prof.Limits.MaxImages {
				return false
			}
			raw := imageAttr(s)
			u, err := resolveSafeURL(raw, pageBase, a.prof.Limits.AllowPrivateHosts)
			if err != nil || images[u] {
				return true
			}
			images[u] = true
			urls = append(urls, u)
			return true
		})
	}
	appendImages(doc, docURL)
	if len(urls) == 0 && a.spec.tsReader {
		pages, tsErr := a.fetchTSReaderPages(body, docURL)
		if tsErr != nil {
			return nil, fmt.Errorf("profile %s: no page images found on %s (DOM: 0 images; ts_reader: %v)", a.prof.ID, c.URL, tsErr)
		}
		urls = pages
	}
	if len(urls) == 0 {
		return nil, fmt.Errorf("profile %s: no page images found", a.prof.ID)
	}

	out := make([]Page, 0, len(urls))
	for i, u := range urls {
		out = append(out, Page{Number: int64(i + 1), URL: u})
	}
	return &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		PagesCount: int64(len(out)),
		Pages:      out,
		Language:   a.prof.Metadata.Language,
	}, nil
}

// styleListURL returns the chapter URL in Madara's "list" reader mode. It only
// changes the style parameter and preserves every other query parameter, so a
// signed or paginated chapter URL is not disturbed.
func styleListURL(chapterURL string) (string, error) {
	u, err := url.Parse(chapterURL)
	if err != nil {
		return "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return "", fmt.Errorf("invalid chapter URL %q", chapterURL)
	}
	q := u.Query()
	q.Set("style", "list")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// fetchJSONPages implements the FoolSlide-style reader: the page list is a JSON
// array embedded in the chapter HTML, not a set of <img> elements. Only the
// array is parsed as data; no JavaScript is executed.
func (a *ProfileAdapter) fetchJSONPages(c *ProfileChapter, body []byte) (*Chapter, error) {
	rawPages, err := extractPageManifest(string(body), a.spec.pageJSON)
	if err != nil {
		return nil, fmt.Errorf("profile %s: %w", a.prof.ID, err)
	}
	seen := map[string]bool{}
	urls := make([]string, 0, len(rawPages))
	for _, raw := range rawPages {
		if len(urls) >= a.prof.Limits.MaxImages {
			break
		}
		u, err := resolveSafeURL(raw, c.URL, a.prof.Limits.AllowPrivateHosts)
		if err != nil || seen[u] {
			continue
		}
		seen[u] = true
		urls = append(urls, u)
	}
	if len(urls) == 0 {
		return nil, fmt.Errorf("profile %s: no page images found", a.prof.ID)
	}
	out := make([]Page, 0, len(urls))
	for i, u := range urls {
		out = append(out, Page{Number: int64(i + 1), URL: u})
	}
	return &Chapter{
		Title:      c.GetTitle(),
		Number:     c.GetNumber(),
		PagesCount: int64(len(out)),
		Pages:      out,
		Language:   a.prof.Metadata.Language,
	}, nil
}

// extractPageManifest returns the `url` values of the first JSON array after
// marker. The bracket scanner tracks string state so URLs containing brackets
// cannot terminate the array early.
func extractPageManifest(htmlText, marker string) ([]string, error) {
	if marker == "" {
		return nil, errors.New("page manifest marker missing")
	}
	i := strings.Index(htmlText, marker)
	if i < 0 {
		return nil, errors.New("page manifest not found")
	}
	rest := htmlText[i+len(marker):]
	start := strings.Index(rest, "[")
	if start < 0 {
		return nil, errors.New("page manifest array not found")
	}
	depth, inString, escaped, end := 0, false, false, -1
scan:
	for j := start; j < len(rest); j++ {
		ch := rest[j]
		if inString {
			switch {
			case escaped:
				escaped = false
			case ch == '\\':
				escaped = true
			case ch == '"':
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
				end = j + 1
				break scan
			}
		}
	}
	if end < 0 {
		return nil, errors.New("unterminated page manifest array")
	}
	var entries []struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal([]byte(rest[start:end]), &entries); err != nil {
		return nil, fmt.Errorf("invalid page manifest: %w", err)
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if strings.TrimSpace(e.URL) != "" {
			out = append(out, e.URL)
		}
	}
	return out, nil
}

func applyOverrides(s genericSpec, o profile.Selectors) genericSpec {
	if o.Title != "" {
		s.titleSel = o.Title
	}
	if o.ChapterList != "" {
		s.chapterSel = o.ChapterList
	}
	if o.ChapterLink != "" {
		s.linkSel = o.ChapterLink
	}
	if o.PageImage != "" {
		s.imageSel = o.PageImage
	}
	if o.SearchItem != "" {
		s.searchItem = o.SearchItem
	}
	if o.SearchTitle != "" {
		s.searchLink = o.SearchTitle
	}
	if o.SearchPath != "" {
		s.searchPath = o.SearchPath
	}
	return s
}

// ProfileChapter is a chapter discovered through a declarative profile.
type ProfileChapter struct {
	Chapter
	URL string
}

func (a *ProfileAdapter) extractTitle(doc *goquery.Document) string {
	t := strings.TrimSpace(doc.Find(a.spec.titleSel).First().Text())
	if t == "" {
		t, _ = doc.Find(`meta[property="og:title"]`).Attr("content")
		t = strings.TrimSpace(t)
	}
	return collapseSpace(t)
}

var chapterNumRe = regexp.MustCompile(`(?i)(?:chapter|chap\.?|ch\.?|第)\s*([0-9]+(?:\.[0-9]+)?)`)
var anyNumRe = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)`)

func parseProfileChapterNumber(title string) (float64, bool) {
	if m := chapterNumRe.FindStringSubmatch(title); len(m) > 1 {
		if n, err := strconv.ParseFloat(m[1], 64); err == nil {
			return n, true
		}
	}
	matches := anyNumRe.FindAllString(title, -1)
	// Trailing dates are chapter metadata, not chapter numbers: themes publish
	// labels like "Black Clover 1 - 2024" or "Capítulo 66 outubro 1, 2026", and
	// reading the last number made every chapter a year (P23 hit this on
	// 108read.com, P24 on mangastep.com: "Only chapters 2024 and up are
	// listed"). Drop a year-looking number only when another number survives,
	// so titles that legitimately end in a number keep their old reading.
	droppedYear := false
	if len(matches) > 1 {
		kept := matches[:0]
		for _, m := range matches {
			if n, err := strconv.ParseFloat(m, 64); err == nil && n >= 1970 && n <= 2100 {
				droppedYear = true
				continue
			}
			kept = append(kept, m)
		}
		if len(kept) > 0 {
			matches = kept
		} else {
			droppedYear = false
		}
	}
	if droppedYear && len(matches) > 0 {
		// With the date gone the label leads: "Capítulo 66 outubro 1, 2026"
		// must read as chapter 66, not as the leftover day/month number.
		if n, err := strconv.ParseFloat(matches[0], 64); err == nil {
			return n, true
		}
	}
	if len(matches) > 0 {
		if n, err := strconv.ParseFloat(matches[len(matches)-1], 64); err == nil {
			return n, true
		}
	}
	return 0, false
}

func (a *ProfileAdapter) parseChapters(doc *goquery.Document) Filterables {
	items := doc.Find(a.spec.chapterSel)
	if items.Length() == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out Filterables
	items.EachWithBreak(func(i int, s *goquery.Selection) bool {
		if len(out) >= a.prof.Limits.MaxChapters {
			return false
		}
		link := s.Find(a.spec.linkSel).First()
		href, ok := link.Attr("href")
		if !ok {
			href = strings.TrimSpace(link.Text())
		}
		u, err := resolveSafeURL(href, a.URL, a.prof.Limits.AllowPrivateHosts)
		if err != nil || seen[u] {
			return true
		}
		seen[u] = true
		title := collapseSpace(strings.TrimSpace(link.Text()))
		if title == "" {
			title = collapseSpace(strings.TrimSpace(s.Text()))
		}
		num, found := parseProfileChapterNumber(title)
		if !found {
			num = float64(i + 1)
		}
		out = append(out, &ProfileChapter{
			Chapter: Chapter{Title: title, Number: num, SortOrder: float64(i)},
			URL:     u,
		})
		return true
	})
	return out
}

var imageAttrs = []string{"data-src", "data-lazy-src", "data-original", "data-cfsrc", "data-url", "src"}

// imageAttr returns the real image URL. Lazy-loading themes put a data: or
// blank placeholder in src and the real URL in a data-* attribute; a naive
// first-non-empty read would download a 1x1 placeholder for every page.
func imageAttr(s *goquery.Selection) string {
	for _, attr := range imageAttrs {
		v := strings.TrimSpace(s.AttrOr(attr, ""))
		if v == "" || isPlaceholderImageURL(v) {
			continue
		}
		return v
	}
	for _, attr := range []string{"data-srcset", "srcset"} {
		v := strings.TrimSpace(s.AttrOr(attr, ""))
		if v == "" {
			continue
		}
		first := strings.TrimSpace(strings.Split(v, ",")[0])
		if fields := strings.Fields(first); len(fields) > 0 && !isPlaceholderImageURL(fields[0]) {
			return fields[0]
		}
	}
	return ""
}

func isPlaceholderImageURL(v string) bool {
	l := strings.ToLower(strings.TrimSpace(v))
	return strings.HasPrefix(l, "data:") || strings.HasPrefix(l, "blob:") ||
		strings.HasPrefix(l, "about:") || strings.HasPrefix(l, "#")
}

var (
	// genericFetchAttempts bounds transient-error retries for metadata pages.
	// Page images use the downloader's own retry budget; both are bounded so a
	// flapping site cannot turn one chapter into a retry storm.
	genericFetchAttempts = 2
	genericRetryDelay    = 250 * time.Millisecond

	privateDNSCache sync.Map // host -> bool
)

func (a *ProfileAdapter) fetchDoc(rawURL, referer string) (*goquery.Document, error) {
	body, err := a.fetchDocBytes(rawURL, referer, nil)
	if err != nil {
		return nil, err
	}
	return goquery.NewDocumentFromReader(bytes.NewReader(body))
}

// fetchDocBytes is the shared bounded-retry fetch used by HTML pages and by
// FoolSlide's embedded page manifest. A non-nil form switches to POST.
func (a *ProfileAdapter) fetchDocBytes(rawURL, referer string, form url.Values) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < genericFetchAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(genericRetryDelay)
		}
		params := http.RequestParams{
			URL:          rawURL,
			Referer:      referer,
			Form:         form,
			Timeout:      time.Duration(a.prof.Limits.TimeoutSeconds) * time.Second,
			MaxRedirects: a.prof.Limits.MaxRedirects,
			// A profile that explicitly authorises loopback/RFC1918 targets (a
			// self-hosted instance or an authorised fixture) must also opt the
			// first hop in; otherwise the new policy blocks its own fixture
			// before the request is ever sent. Page content can never set this.
			AllowPrivateHosts: a.prof.Limits.AllowPrivateHosts,
			ValidateRedirect: func(u *url.URL) error {
				return checkAllowedURL(u, a.prof.Limits.AllowPrivateHosts)
			},
		}
		var body []byte
		var err error
		if form != nil {
			body, err = http.PostBytes(params, int64(a.prof.Limits.MaxBodyBytes))
		} else {
			body, err = http.GetBytes(params, int64(a.prof.Limits.MaxBodyBytes))
		}
		if err != nil {
			lastErr = err
			if !retryableFetchError(err) {
				break
			}
			continue
		}
		return body, nil
	}
	return nil, lastErr
}

// retryableFetchError retries network errors and 5xx responses only. 4xx and
// policy rejections are final: retrying them cannot help and would multiply
// load on a site that already refused the request.
func retryableFetchError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, http.ErrBodyTooLarge) {
		return false
	}
	msg := err.Error()
	for _, never := range []string{
		"received 4", "private host", "private address", "unsupported url", "invalid url",
		"timeout", "deadline exceeded",
	} {
		if strings.Contains(msg, never) {
			return false
		}
	}
	return true
}

func resolveSafeURL(raw, base string, allowPrivate bool) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("empty url")
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "data:") || strings.HasPrefix(lower, "file:") {
		return "", errors.New("unsupported url scheme")
	}
	b, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	ref, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	u := b.ResolveReference(ref)
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("unsupported url scheme")
	}
	// A local fixture page may link to other local fixture resources; a real
	// public page linking to loopback is still rejected below.
	if !allowPrivate && isLoopbackURL(b) && isLoopbackURL(u) {
		allowPrivate = true
	}
	if err := checkAllowedURL(u, allowPrivate); err != nil {
		return "", err
	}
	return u.String(), nil
}

// isLoopbackURL reports whether the URL's host is a literal loopback address.
// Hostnames (including "localhost") are deliberately not treated as fixtures:
// only an explicit 127.0.0.0/8 or ::1 literal is.
func isLoopbackURL(u *url.URL) bool {
	if u == nil {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return ip != nil && ip.IsLoopback()
}

// checkAllowedURL is the single policy used for both the initial URL and every
// redirect hop: http(s) only, no credentials, and no loopback/private targets
// unless the profile is an explicit local test fixture. Hostnames are also
// resolved, so a public name pointing at a private address is rejected too.
func checkAllowedURL(u *url.URL, allowPrivate bool) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("unsupported url scheme")
	}
	if u.User != nil || u.Hostname() == "" {
		return errors.New("invalid url")
	}
	host := strings.ToLower(u.Hostname())
	if allowPrivate {
		return nil
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return errors.New("private host rejected")
	}
	if ip := net.ParseIP(host); ip != nil {
		if privateIP(ip) {
			return errors.New("private address rejected")
		}
		return nil
	}
	if resolvesToPrivate(host) {
		return errors.New("private address rejected")
	}
	return nil
}

func privateIP(ip net.IP) bool {
	// Shared with the dialer so the URL policy and the actual connection can
	// never disagree about which ranges are internal (A24).
	return http.IsBlockedIP(ip)
}

// ValidateURL exposes the generic adapters' URL policy for callers that fetch
// page resources themselves (for example "profiles verify"). It applies the
// same scheme, credential and private-target checks, including redirect
// targets when passed to http.RequestParams.ValidateRedirect.
func ValidateURL(u *url.URL, allowPrivate bool) error {
	if u == nil {
		return errors.New("nil url")
	}
	return checkAllowedURL(u, allowPrivate)
}

// resolvesToPrivate resolves a hostname with a short timeout and caches the
// answer for the process lifetime, so a public name pointing at a private
// address is rejected before the request is built. The rebinding race between
// this lookup and the actual connection is closed at dial time by
// http.safeDialContext, which resolves once and dials the validated IP; this
// check stays as defense in depth (A24).
func resolvesToPrivate(host string) bool {
	if v, ok := privateDNSCache.Load(host); ok {
		return v.(bool)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
	private := false
	if err == nil {
		for _, ip := range ips {
			if privateIP(ip) {
				private = true
				break
			}
		}
	}
	privateDNSCache.Store(host, private)
	return private
}

func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
