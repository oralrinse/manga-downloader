// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

// keyoappDomains are the hosts running the Keyoapp theme, taken from the
// Kotatsu KeyoappParser subclasses recorded in the resource catalog. Two of
// those sites (genzupdates.com, luacomic.org) already have a native adapter and
// are intentionally left out here so this adapter never shadows them.
var keyoappDomains = []string{
	"4uscans.com",
	"agrcomics.com",
	"anteikuscan.fr",
	"arvencomics.com",
	"astrames.fr",
	"edscanlation.fr",
	"ezmanga.org",
	"kewnscans.org",
	"laidbackscans.org",
	"necroscans.com",
	"reaper-scans.fr",
	"rezoscans.com",
	"starboundscans.com",
}

// keyoappCDNRe captures the uploads CDN host from the inline script that the
// theme uses to build the page URLs (`realUrl = `${realUrl}//${host}“). The
// visible <img> src is only the bare uploads path.
var keyoappCDNRe = regexp.MustCompile("realUrl\\s*=\\s*`[^`]+//([^/`\"']+)")

// Keyoapp is a grabber for the Keyoapp theme (Utoon-family hosting). Its
// contract was verified against the Kotatsu KeyoappParser and the Mihon
// keyoapp multisrc: chapters live on the series page, page URLs are built from
// an `uid` attribute plus a CDN host read from a script.
type Keyoapp struct {
	*Grabber
	title string
	doc   *goquery.Document
	// ez is the API-backed delegate used for ezmanga.org, which runs the
	// Angular flavour of the Keyoapp family (see ezmanga.go).
	ez *Ezmanga
}

// NewKeyoapp creates a new Keyoapp grabber
func NewKeyoapp(g *Grabber) *Keyoapp {
	return &Keyoapp{Grabber: g}
}

// isEzmanga reports whether this URL is on ezmanga.org. That site moved to an
// Angular reader in 2026-11 and no longer renders a #chapters container, so it
// is served through its JSON API instead of the HTML path below.
func (k *Keyoapp) isEzmanga() bool {
	u, err := url.Parse(k.URL)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "ezmanga.org" || strings.HasSuffix(host, ".ezmanga.org")
}

// ezmanga returns the API-backed delegate for ezmanga.org URLs.
func (k *Keyoapp) ezmanga() *Ezmanga {
	if k.ez == nil {
		k.ez = NewEzmanga(k.Grabber)
	}
	return k.ez
}

// KeyoappChapter represents a chapter of a Keyoapp site
type KeyoappChapter struct {
	Chapter
	URL string
}

// Test returns true when the URL host belongs to a known Keyoapp site.
func (k *Keyoapp) Test() (bool, error) {
	u, err := url.Parse(k.URL)
	if err != nil {
		return false, err
	}
	host := strings.ToLower(u.Hostname())
	for _, d := range keyoappDomains {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true, nil
		}
	}
	return false, nil
}

func (k *Keyoapp) page() (*goquery.Document, error) {
	if k.doc != nil {
		return k.doc, nil
	}
	// Keyoapp hosts are frequently behind Cloudflare's TLS/IP fingerprint check:
	// the plain HTTP client gets a 403 while a real browser renders the page
	// (measured on kewnscans.org). fetchHTML falls back to the shared browser
	// only for that class of failure, and images are still fetched with plain
	// HTTP from the site's CDN.
	body, err := fetchHTML(http.RequestParams{URL: k.URL}, "#chapters", 0)
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	k.doc = doc
	return doc, nil
}

// FetchTitle returns the series title (`div.grid > h1`).
func (k *Keyoapp) FetchTitle() (string, error) {
	if k.isEzmanga() {
		return k.ezmanga().FetchTitle()
	}
	if k.title != "" {
		return k.title, nil
	}
	doc, err := k.page()
	if err != nil {
		return "", err
	}
	title := strings.TrimSpace(doc.Find("div.grid > h1").First().Text())
	if title == "" {
		title = strings.TrimSpace(doc.Find("h1").First().Text())
	}
	if title == "" {
		title, _ = doc.Find(`meta[property="og:title"]`).Attr("content")
	}
	k.title = sanitizeTitle(title)
	return k.title, nil
}

// FetchChapters lists the chapters. Keyoapp renders every chapter on the
// series page (newest first). Chapters without a parseable number are numbered
// from the oldest entry, matching the reference parser; "Upcoming" placeholders
// are skipped because they carry no link.
func (k *Keyoapp) FetchChapters() (Filterables, []error) {
	if k.isEzmanga() {
		return k.ezmanga().FetchChapters()
	}
	doc, err := k.page()
	if err != nil {
		return nil, []error{err}
	}
	container := doc.Find("#chapters").First()
	if container.Length() == 0 {
		return nil, []error{errors.New("no chapter list found")}
	}

	type row struct {
		name string
		href string
	}
	var rows []row
	container.ChildrenFiltered("a, div").Each(func(_ int, s *goquery.Selection) {
		name := collapseSpace(s.Find(".text-sm").First().Text())
		if name == "" {
			name = collapseSpace(s.Text())
		}
		// Since theme v3.8 a scheduled chapter is a real link carrying an
		// "Upcoming" badge in a sibling span, so the title alone no longer
		// reveals it. Check the whole row: otherwise the placeholder is
		// numbered as a released chapter and every full-series download fails
		// on it with "no pages found" (kewnscans.org, 2026-11-30).
		if strings.Contains(strings.ToLower(collapseSpace(s.Text())), "upcoming") {
			return
		}
		href, ok := s.Attr("href")
		if !ok || href == "" {
			href, _ = s.Find("a[href]").First().Attr("href")
		}
		if href == "" {
			return
		}
		u, err := resolveSafeURL(href, k.URL, false)
		if err != nil {
			return
		}
		rows = append(rows, row{name: name, href: u})
	})

	var chapters Filterables
	for i := len(rows) - 1; i >= 0; i-- {
		r := rows[i]
		num, ok := parseProfileChapterNumber(r.name)
		if !ok {
			num = float64(len(rows) - i)
		}
		chapters = append(chapters, &KeyoappChapter{
			Chapter: Chapter{Title: chapterTitleOrDefault(r.name, num), Number: num, SortOrder: float64(len(rows) - i)},
			URL:     r.href,
		})
	}
	return chapters, nil
}

// FetchChapter resolves the page images. The real image URL is
// `https://<cdn>/uploads/<uid>`; the src attribute alone points at the uploads
// path on the series host, which 404s.
func (k *Keyoapp) FetchChapter(f Filterable) (*Chapter, error) {
	if k.isEzmanga() {
		return k.ezmanga().FetchChapter(f)
	}
	kc, ok := f.(*KeyoappChapter)
	if !ok {
		return nil, errors.New("invalid chapter type")
	}
	body, err := fetchHTML(http.RequestParams{URL: kc.URL, Referer: k.URL}, "#pages", 0)
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return nil, err
	}

	cdn := ""
	if htmlText, err := doc.Html(); err == nil {
		if m := keyoappCDNRe.FindStringSubmatch(htmlText); len(m) > 1 {
			cdn = strings.TrimSpace(m[1])
		}
	}

	var pages []Page
	doc.Find("#pages > img").Each(func(_ int, s *goquery.Selection) {
		raw := strings.TrimSpace(s.AttrOr("uid", ""))
		if raw == "" || strings.HasPrefix(raw, "data:") || strings.HasPrefix(raw, "blob:") {
			return
		}
		if strings.HasPrefix(raw, "//") {
			raw = "https:" + raw
		}
		if !strings.HasPrefix(raw, "http") {
			if cdn == "" {
				return
			}
			// Some installations expose `uid` as a bare file name and others
			// as an "uploads/..." path; normalise both against the CDN root.
			root := strings.TrimSuffix(strings.TrimRight(cdn, "/"), "/uploads")
			path := strings.TrimPrefix(strings.TrimPrefix(raw, "/"), "uploads/")
			raw = "https://" + root + "/uploads/" + path
		}
		u, err := resolveSafeURL(raw, kc.URL, false)
		if err != nil {
			return
		}
		pages = append(pages, Page{Number: int64(len(pages) + 1), URL: u})
	})
	if len(pages) == 0 {
		return nil, errors.New("no pages found")
	}
	chapter := kc.Chapter
	chapter.Pages = pages
	chapter.PagesCount = int64(len(pages))
	return &chapter, nil
}

// Search queries the site's series endpoint. Keyoapp search is single-page:
// asking for another page returns ErrSearchNoPagination rather than repeating
// page 1 (A26).
func (k *Keyoapp) Search(query string, page int) ([]SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 200 {
		return nil, errors.New("invalid search query")
	}
	if page < 1 || page > 100 {
		return nil, errors.New("invalid search page")
	}
	if page > 1 {
		return nil, ErrSearchNoPagination
	}
	searchURL := strings.TrimRight(k.BaseUrl(), "/") + "/series?q=" + url.QueryEscape(query)
	body, err := fetchHTML(http.RequestParams{URL: searchURL, Referer: k.URL}, "#searched_series_page", 0)
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return nil, err
	}

	site := strings.TrimPrefix(strings.TrimPrefix(k.BaseUrl(), "https://"), "http://")
	var out []SearchResult
	seen := map[string]bool{}
	doc.Find("#searched_series_page button, #searched_series_page a, div.grid > div.group").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if len(out) >= 50 {
			return false
		}
		link := s.Find("a[href]").First()
		href, ok := link.Attr("href")
		if !ok || href == "" {
			href, _ = s.Attr("href")
		}
		if href == "" {
			return true
		}
		u, err := resolveSafeURL(href, searchURL, false)
		if err != nil || seen[u] {
			return true
		}
		t := collapseSpace(s.Find("h3").First().Text())
		if t == "" {
			t = collapseSpace(link.AttrOr("title", ""))
		}
		if t == "" {
			return true
		}
		seen[u] = true
		out = append(out, SearchResult{Title: t, URL: u, Site: site, Family: "keyoapp"})
		return true
	})
	return out, nil
}
