// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/elboletaire/manga-downloader/http"
)

// Ezmanga implements the ezmanga.org flavour of the Keyoapp family. The site
// moved to an Angular reader (2026-11) that no longer renders a `#chapters`
// container, so the Keyoapp HTML path cannot see the chapter list. Everything
// the reader needs is served by the site's own JSON API at
// vapi.ezmanga.org/api/v1:
//
//   - GET /series/<slug>                       -> series metadata (title)
//   - GET /series/<slug>/chapters?page=N       -> 20 chapters per page
//   - GET /series/<slug>/chapters/<chapter>    -> chapter detail with images[]
//
// Paid chapters are flagged isFree=false / requiresPurchase=true and their
// detail endpoint returns an empty images array; those are reported as locked
// instead of being downloaded. Only ezmanga.org URLs take this path (see
// Keyoapp.isEzmanga), so the HTML-based Keyoapp sites are untouched.
type Ezmanga struct {
	*Grabber
	apiURL string
	slug   string
	title  string
}

// NewEzmanga creates the ezmanga.org API grabber.
func NewEzmanga(g *Grabber) *Ezmanga {
	return &Ezmanga{Grabber: g}
}

// EzmangaChapter is a chapter listed by the ezmanga.org API. Locked marks
// coin-only chapters (they have no readable images).
type EzmangaChapter struct {
	Chapter
	Slug   string
	Locked bool
}

const ezmangaAPIBase = "https://vapi.ezmanga.org"

var ezmangaSeriesRe = regexp.MustCompile(`/series/([^/?#]+)`)
var ezmangaChapterRe = regexp.MustCompile(`/series/[^/?#]+/(chapter-[^/?#]+)`)

// Test returns true for ezmanga.org URLs.
func (e *Ezmanga) Test() (bool, error) {
	u, err := url.Parse(e.URL)
	if err != nil {
		return false, err
	}
	host := strings.ToLower(u.Hostname())
	return host == "ezmanga.org" || strings.HasSuffix(host, ".ezmanga.org"), nil
}

func (e *Ezmanga) apiBase() string {
	if e.apiURL != "" {
		return strings.TrimSuffix(e.apiURL, "/")
	}
	return ezmangaAPIBase
}

// seriesSlug returns the series slug from the URL.
func (e *Ezmanga) seriesSlug() (string, error) {
	if e.slug != "" {
		return e.slug, nil
	}
	m := ezmangaSeriesRe.FindStringSubmatch(e.URL)
	if len(m) != 2 {
		return "", fmt.Errorf("could not find series slug in url %s", e.URL)
	}
	slug, err := url.PathUnescape(m[1])
	if err != nil {
		return "", err
	}
	e.slug = slug
	return e.slug, nil
}

// FetchTitle returns the series title from the API.
func (e *Ezmanga) FetchTitle() (string, error) {
	if e.title != "" {
		return e.title, nil
	}
	slug, err := e.seriesSlug()
	if err != nil {
		return "", err
	}

	var series ezmangaSeries
	if err := e.getJSON(fmt.Sprintf("%s/api/v1/series/%s", e.apiBase(), url.PathEscape(slug)), &series); err != nil {
		return "", err
	}
	if strings.TrimSpace(series.Title) == "" {
		return "", fmt.Errorf("no title found for series %s", slug)
	}
	e.title = sanitizeTitle(series.Title)
	return e.title, nil
}

// FetchChapters walks the paginated chapter list (20 chapters per page, newest
// first) and returns it ordered by chapter number.
func (e *Ezmanga) FetchChapters() (Filterables, []error) {
	slug, err := e.seriesSlug()
	if err != nil {
		return nil, []error{err}
	}

	var chapters Filterables
	page := 1
	for {
		var feed ezmangaChapterFeed
		uri := fmt.Sprintf("%s/api/v1/series/%s/chapters?page=%d", e.apiBase(), url.PathEscape(slug), page)
		if err := e.getJSON(uri, &feed); err != nil {
			return nil, []error{err}
		}
		built, err := buildEzmangaChapters(feed.Data)
		if err != nil {
			return nil, []error{err}
		}
		chapters = append(chapters, built...)

		if len(feed.Data) == 0 || page >= feed.TotalPages || page >= 500 {
			break
		}
		page++
	}

	sort.SliceStable(chapters, func(i, j int) bool {
		return chapters[i].GetNumber() < chapters[j].GetNumber()
	})

	return chapters, nil
}

// buildEzmangaChapters converts API chapter metadata into chapters.
func buildEzmangaChapters(metas []ezmangaChapterMeta) (Filterables, error) {
	chapters := make(Filterables, 0, len(metas))
	for _, m := range metas {
		if m.PublishStatus != "" && m.PublishStatus != "PUBLIC" {
			continue
		}
		title := "Chapter " + formatChapterNumber(m.Number)
		if m.Title != nil {
			if t := strings.TrimSpace(*m.Title); t != "" {
				title += " - " + t
			}
		}
		chapters = append(chapters, &EzmangaChapter{
			Chapter: Chapter{
				Number:   m.Number,
				Title:    title,
				Language: "en",
			},
			Slug:   m.Slug,
			Locked: !m.IsFree || m.RequiresPurchase || m.Price > 0,
		})
	}
	return chapters, nil
}

// FetchChapter returns a chapter's pages from the chapter detail endpoint.
// Coin-only chapters carry no images and are rejected up front.
func (e *Ezmanga) FetchChapter(f Filterable) (*Chapter, error) {
	echap, ok := f.(*EzmangaChapter)
	if !ok {
		return nil, errors.New("invalid chapter type")
	}
	if echap.Locked {
		return nil, fmt.Errorf("chapter %s is locked (coins/paywall)", formatChapterNumber(f.GetNumber()))
	}

	slug, err := e.seriesSlug()
	if err != nil {
		return nil, err
	}
	var detail ezmangaChapterDetail
	uri := fmt.Sprintf("%s/api/v1/series/%s/chapters/%s", e.apiBase(), url.PathEscape(slug), url.PathEscape(echap.Slug))
	if err := e.getJSON(uri, &detail); err != nil {
		return nil, err
	}

	pages, err := buildEzmangaPages(detail)
	if err != nil {
		return nil, fmt.Errorf("chapter %s: %w", formatChapterNumber(f.GetNumber()), err)
	}

	return &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		Language:   "en",
		Pages:      pages,
		PagesCount: int64(len(pages)),
	}, nil
}

// buildEzmangaPages orders the chapter's images by their `order` field and
// renumbers them 1..N.
func buildEzmangaPages(detail ezmangaChapterDetail) ([]Page, error) {
	if detail.RequiresPurchase || (!detail.IsFree && detail.Price > 0) {
		return nil, errors.New("locked (coins/paywall)")
	}
	images := detail.Images
	sort.SliceStable(images, func(i, j int) bool { return images[i].Order < images[j].Order })

	pages := make([]Page, 0, len(images))
	for _, img := range images {
		src := strings.TrimSpace(img.URL)
		if src == "" {
			continue
		}
		pages = append(pages, Page{Number: int64(len(pages) + 1), URL: src})
	}
	if len(pages) == 0 {
		return nil, errors.New("no pages found")
	}
	return pages, nil
}

func (e *Ezmanga) getJSON(uri string, out any) error {
	body, err := http.GetText(http.RequestParams{URL: uri, Referer: e.URL})
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(body), &out)
}

// ezmangaSeries is GET /api/v1/series/<slug>
type ezmangaSeries struct {
	ID    int    `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Stats struct {
		ChapterCount int `json:"chapterCount"`
	} `json:"stats"`
}

// ezmangaChapterFeed is GET /api/v1/series/<slug>/chapters?page=N
type ezmangaChapterFeed struct {
	Data       []ezmangaChapterMeta `json:"data"`
	TotalItems int                  `json:"totalItems"`
	TotalPages int                  `json:"totalPages"`
}

type ezmangaChapterMeta struct {
	ID               int     `json:"id"`
	Slug             string  `json:"slug"`
	Number           float64 `json:"number"`
	Title            *string `json:"title"`
	Price            float64 `json:"price"`
	IsFree           bool    `json:"isFree"`
	RequiresPurchase bool    `json:"requiresPurchase"`
	PublishStatus    string  `json:"publishStatus"`
}

// ezmangaChapterDetail is GET /api/v1/series/<slug>/chapters/<chapter>
type ezmangaChapterDetail struct {
	ID               int     `json:"id"`
	Slug             string  `json:"slug"`
	Number           float64 `json:"number"`
	Title            *string `json:"title"`
	Price            float64 `json:"price"`
	IsFree           bool    `json:"isFree"`
	RequiresPurchase bool    `json:"requiresPurchase"`
	TotalImages      int     `json:"totalImages"`
	Images           []struct {
		URL   string `json:"url"`
		Order int    `json:"order"`
	} `json:"images"`
}
