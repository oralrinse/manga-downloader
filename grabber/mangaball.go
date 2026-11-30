// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

const (
	// mangaballAPIBase is the live API root (mangaball.net 301s here).
	mangaballAPIBase = "https://mangaball.com/api/v1"
	// mangaballSiteBase is the live site root (mangaball.net 301s here).
	mangaballSiteBase = "https://mangaball.com"
	// mangaballDefaultLanguage is the language used when none is requested.
	mangaballDefaultLanguage = "en"
)

// mangaballIDRe matches the 24-char hex ObjectId used for both titles and
// chapters.
var mangaballIDRe = regexp.MustCompile(`^[0-9a-f]{24}$`)

// Mangaball is a grabber for mangaball.net / mangaball.com. The series page is
// a Next.js render whose chapters are loaded client-side from a public JSON
// API; there is no CSRF token and no cookie involved. Chapter pages come from
// a second JSON endpoint. Both bases are fields so tests can point them at an
// httptest server.
type Mangaball struct {
	*Grabber
	title    string
	apiBase  string
	siteBase string
}

func NewMangaball(g *Grabber) *Mangaball {
	return &Mangaball{Grabber: g}
}

// MangaballChapter represents a Mangaball chapter. ID is the chapter's
// internal ObjectId, used to fetch its pages.
type MangaballChapter struct {
	Chapter
	ID string
}

// Test returns true for the apex and www hosts of mangaball.net and
// mangaball.com, anchored so lookalike domains never match. No network call.
func (m *Mangaball) Test() (bool, error) {
	u, err := url.Parse(m.URL)
	if err != nil {
		return false, nil
	}
	switch strings.ToLower(u.Hostname()) {
	case "mangaball.net", "www.mangaball.net", "mangaball.com", "www.mangaball.com":
		return true, nil
	}
	return false, nil
}

// FetchTitle returns the series title from the series page. It errors instead
// of returning an empty title.
func (m *Mangaball) FetchTitle() (string, error) {
	if m.title != "" {
		return m.title, nil
	}

	body, err := http.GetText(http.RequestParams{URL: m.URL})
	if err != nil {
		return "", err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return "", err
	}

	title := sanitizeTitle(doc.Find("main h1").First().Text())
	if title == "" {
		title = sanitizeTitle(doc.Find("h1").First().Text())
	}
	if title == "" {
		return "", errors.New("could not find the manga title on the mangaball series page")
	}

	m.title = title

	return title, nil
}

// FetchChapters returns the English chapters of the series. The listing API
// answers with one row per release (language/scanlation group), so English is
// filtered client-side and duplicate numbers keep the first (server priority
// order). No page cap is applied: the API returns the whole list in one
// response.
func (m *Mangaball) FetchChapters() (chapters Filterables, errs []error) {
	tid, err := m.titleID()
	if err != nil {
		errs = append(errs, err)
		return
	}

	language := mangaballDefaultLanguage
	if m.Settings != nil && m.Settings.Language != "" {
		language = m.Settings.Language
	}

	payload, err := json.Marshal(mangaballChapterListingRequest{
		TitleID: tid,
		UserID:  "demo_user",
	})
	if err != nil {
		errs = append(errs, err)
		return
	}

	rbody, err := http.Post(http.RequestParams{
		URL:     m.apiURL() + "/chapter/chapter-listing-by-title-id",
		Referer: m.URL,
		Headers: map[string]string{"Content-Type": "application/json"},
		Body:    string(payload),
	})
	if err != nil {
		errs = append(errs, err)
		return
	}
	defer rbody.Close()

	var feed mangaballChapterListing
	if err := json.NewDecoder(rbody).Decode(&feed); err != nil {
		errs = append(errs, err)
		return
	}
	if feed.Status != "success" {
		errs = append(errs, fmt.Errorf("mangaball api returned status %q: %s", feed.Status, feed.Message))
		return
	}
	if len(feed.Data) == 0 {
		errs = append(errs, errors.New("mangaball api returned no chapters"))
		return
	}

	seen := make(map[float64]bool, len(feed.Data))
	for _, row := range feed.Data {
		if !strings.EqualFold(row.Language, language) {
			continue
		}
		if seen[row.Number] {
			continue
		}
		seen[row.Number] = true

		title := sanitizeTitle(row.Name)
		if title == "" {
			title = fmt.Sprintf("Chapter %g", row.Number)
		}

		chapters = append(chapters, &MangaballChapter{
			Chapter: Chapter{
				Title:    title,
				Number:   row.Number,
				Language: row.Language,
			},
			ID: row.ID,
		})
	}

	return chapters.SortByNumber(), nil
}

// FetchChapter returns the pages of a chapter. The page list comes from the
// chapter-detail API, in the order the API returns it. Only exact consecutive
// duplicate URLs are removed; relative URLs are resolved against the chapter
// page URL.
func (m Mangaball) FetchChapter(f Filterable) (*Chapter, error) {
	mchap, ok := f.(*MangaballChapter)
	if !ok {
		return nil, fmt.Errorf("mangaball: expected *MangaballChapter, got %T", f)
	}
	if mchap.ID == "" {
		return nil, errors.New("mangaball chapter is missing its id")
	}

	body, err := http.GetText(http.RequestParams{
		URL:     m.apiURL() + "/chapter-detail?chapter_id=" + url.QueryEscape(mchap.ID),
		Referer: m.URL,
	})
	if err != nil {
		return nil, err
	}

	var feed mangaballChapterDetail
	if err := json.Unmarshal([]byte(body), &feed); err != nil {
		return nil, err
	}
	if feed.Status != "success" {
		return nil, fmt.Errorf("mangaball api returned status %q", feed.Status)
	}
	if feed.Data == nil || feed.Data.Chapter == nil {
		return nil, fmt.Errorf("mangaball chapter %s has no details", mchap.ID)
	}

	chapterURL := m.siteURL() + "/chapter-detail/" + mchap.ID
	pages := make([]string, 0, len(feed.Data.Chapter.Pages))
	previous := ""
	for _, raw := range feed.Data.Chapter.Pages {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		resolved, err := resolveSafeURL(raw, chapterURL, false)
		if err != nil {
			return nil, fmt.Errorf("mangaball chapter %s: %w", mchap.ID, err)
		}
		if resolved == previous {
			continue
		}
		pages = append(pages, resolved)
		previous = resolved
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("mangaball chapter %s returned no pages", mchap.ID)
	}

	chapter := &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		Language:   mchap.Language,
		PagesCount: int64(len(pages)),
	}
	for i, pageURL := range pages {
		chapter.Pages = append(chapter.Pages, Page{
			Number: int64(i + 1),
			URL:    pageURL,
		})
	}

	return chapter, nil
}

// titleID extracts the 24-hex title id from /title-detail/<id>-<slug>. The
// bare-id, id-only and legacy slug-id forms are accepted too.
func (m Mangaball) titleID() (string, error) {
	u, err := url.Parse(m.URL)
	if err != nil {
		return "", fmt.Errorf("could not parse url %s: %w", m.URL, err)
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] != "title-detail" {
			continue
		}
		for _, field := range strings.Split(parts[i+1], "-") {
			if mangaballIDRe.MatchString(field) {
				return field, nil
			}
		}
	}

	return "", fmt.Errorf("could not find title id in url %s", m.URL)
}

func (m Mangaball) apiURL() string {
	base := m.apiBase
	if base == "" {
		base = mangaballAPIBase
	}
	return strings.TrimRight(base, "/")
}

func (m Mangaball) siteURL() string {
	base := m.siteBase
	if base == "" {
		base = mangaballSiteBase
	}
	return strings.TrimRight(base, "/")
}

// mangaballChapterListingRequest is the JSON body of the chapter-listing API.
type mangaballChapterListingRequest struct {
	TitleID string `json:"title_id"`
	UserID  string `json:"user_id"`
}

// mangaballChapterListing is the flat JSON feed returned by the chapter
// listing API (one row per release, all languages).
type mangaballChapterListing struct {
	Status  string                `json:"status"`
	Message string                `json:"message"`
	Data    []mangaballChapterRow `json:"data"`
}

type mangaballChapterRow struct {
	ID       string  `json:"id"`
	Language string  `json:"lang"`
	Name     string  `json:"name"`
	Number   float64 `json:"number"`
}

// mangaballChapterDetail is the JSON feed returned by the chapter-detail API.
type mangaballChapterDetail struct {
	Status string `json:"status"`
	Data   *struct {
		Chapter *struct {
			Pages []string `json:"pages"`
		} `json:"chapter"`
	} `json:"data"`
}
