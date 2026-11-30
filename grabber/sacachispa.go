// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/elboletaire/manga-downloader/http"
)

// Sacachispa is a grabber for sacachispa.site. The site dropped its Next.js
// frontend in 2026-11 and is now a SvelteKit app whose pages are rendered from
// a JSON API at api.sacachispa.site: series live at /manga/<uuid>/<slug>,
// chapters are "releases" (<uuid> per chapter) and each release has its own
// /pages endpoint. Nothing is embedded in the HTML, so every piece is fetched
// from the API directly.
type Sacachispa struct {
	*Grabber
	apiURL  string
	mangaID string
	title   string
}

func NewSacachispa(g *Grabber) *Sacachispa {
	return &Sacachispa{Grabber: g}
}

// SacachispaChapter represents a sacachispa.site chapter (a "release" in the
// site's own vocabulary). Locked marks releases flagged patreonOnly (or
// patreonForever) by the API: their pages endpoint answers 403.
type SacachispaChapter struct {
	Chapter
	ReleaseID string
	Locked    bool
}

// sacachispaAPIBase is the JSON API serving the SvelteKit frontend.
const sacachispaAPIBase = "https://api.sacachispa.site"

var (
	// sacachispaMangaRe matches a series URL: /manga/<uuid>/<slug>.
	sacachispaMangaRe = regexp.MustCompile(`(?i)/manga/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)
	// sacachispaReadRe matches a reader URL: /read/<release-uuid>. The release
	// payload carries its manga id, so reader URLs are supported too.
	sacachispaReadRe = regexp.MustCompile(`(?i)/read/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)
)

// Test returns true if the URL is a sacachispa.site URL
func (s *Sacachispa) Test() (bool, error) {
	re := regexp.MustCompile(`sacachispa\.site`)
	return re.MatchString(s.URL), nil
}

// apiBase returns the API origin, overridable in tests.
func (s *Sacachispa) apiBase() string {
	if s.apiURL != "" {
		return strings.TrimSuffix(s.apiURL, "/")
	}
	return sacachispaAPIBase
}

// mangaUUID resolves the series UUID from a /manga/<uuid>/<slug> URL, or from
// a /read/<release-uuid> URL via the release API.
func (s *Sacachispa) mangaUUID() (string, error) {
	if s.mangaID != "" {
		return s.mangaID, nil
	}

	if m := sacachispaMangaRe.FindStringSubmatch(s.URL); len(m) == 2 {
		s.mangaID = m[1]
		return s.mangaID, nil
	}

	if m := sacachispaReadRe.FindStringSubmatch(s.URL); len(m) == 2 {
		var rel sacachispaRelease
		if err := s.getJSON(fmt.Sprintf("%s/api/releases/%s", s.apiBase(), m[1]), &rel); err != nil {
			return "", err
		}
		if rel.Data.Manga.ID == "" {
			return "", fmt.Errorf("could not find manga id for release %s", m[1])
		}
		s.mangaID = rel.Data.Manga.ID
		return s.mangaID, nil
	}

	return "", fmt.Errorf("could not find manga uuid in url %s", s.URL)
}

// FetchTitle fetches and returns the manga title
func (s *Sacachispa) FetchTitle() (string, error) {
	if s.title != "" {
		return s.title, nil
	}

	id, err := s.mangaUUID()
	if err != nil {
		return "", err
	}

	var manga sacachispaManga
	if err := s.getJSON(fmt.Sprintf("%s/api/manga/%s", s.apiBase(), id), &manga); err != nil {
		return "", err
	}
	if strings.TrimSpace(manga.Data.Title) == "" {
		return "", fmt.Errorf("no title found for manga %s", id)
	}

	s.title = sanitizeTitle(manga.Data.Title)

	return s.title, nil
}

// FetchChapters returns the chapters (releases) of the manga, sorted by
// chapter number.
func (s *Sacachispa) FetchChapters() (Filterables, []error) {
	id, err := s.mangaUUID()
	if err != nil {
		return nil, []error{err}
	}

	var feed sacachispaReleases
	if err := s.getJSON(fmt.Sprintf("%s/api/releases/manga/%s", s.apiBase(), id), &feed); err != nil {
		return nil, []error{err}
	}

	chapters, err := buildSacachispaChapters(feed)
	if err != nil {
		return nil, []error{err}
	}

	return chapters, nil
}

// buildSacachispaChapters converts a releases feed into the chapter list.
func buildSacachispaChapters(feed sacachispaReleases) (Filterables, error) {
	chapters := make(Filterables, 0, len(feed.Data))
	for _, rel := range feed.Data {
		number, err := strconv.ParseFloat(strings.TrimSpace(rel.Chapter.Chapter), 64)
		if err != nil {
			return nil, fmt.Errorf("invalid chapter number %q for release %s", rel.Chapter.Chapter, rel.ID)
		}

		title := "Chapter " + formatChapterNumber(number)
		if rel.Chapter.Title != nil {
			if t := strings.TrimSpace(*rel.Chapter.Title); t != "" {
				title += " - " + t
			}
		}

		lang := rel.Language
		if lang == "" {
			lang = "en"
		}

		chapters = append(chapters, &SacachispaChapter{
			Chapter: Chapter{
				Number:     number,
				Title:      title,
				PagesCount: int64(rel.Pages),
				Language:   lang,
			},
			ReleaseID: rel.ID,
			Locked:    rel.Chapter.PatreonOnly || rel.Chapter.PatreonForever,
		})
	}

	sort.SliceStable(chapters, func(i, j int) bool {
		return chapters[i].GetNumber() < chapters[j].GetNumber()
	})

	return chapters, nil
}

// FetchChapter returns the chapter and its pages from the release pages API.
func (s *Sacachispa) FetchChapter(f Filterable) (*Chapter, error) {
	schap, ok := f.(*SacachispaChapter)
	if !ok {
		return nil, errors.New("invalid chapter type")
	}

	if schap.Locked {
		return nil, fmt.Errorf("chapter %s is locked (Patreon/paywall)", formatChapterNumber(f.GetNumber()))
	}

	var pagesFeed sacachispaPages
	uri := fmt.Sprintf("%s/api/releases/%s/pages", s.apiBase(), schap.ReleaseID)
	if err := s.getJSON(uri, &pagesFeed); err != nil {
		var statusErr *http.HTTPStatusError
		if errors.As(err, &statusErr) && (statusErr.Code == 401 || statusErr.Code == 402 || statusErr.Code == 403) {
			return nil, fmt.Errorf("chapter %s is locked (Patreon/paywall): %w", formatChapterNumber(f.GetNumber()), err)
		}
		return nil, err
	}

	items := pagesFeed.Data.Items
	sort.SliceStable(items, func(i, j int) bool { return items[i].Page < items[j].Page })

	pages := buildSacachispaPages(items)
	if len(pages) == 0 {
		return nil, fmt.Errorf("no pages found for chapter %s", formatChapterNumber(f.GetNumber()))
	}

	return &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		Language:   schap.Language,
		Pages:      pages,
		PagesCount: int64(len(pages)),
	}, nil
}

// buildSacachispaPages turns the pages endpoint items into reader pages. Items
// arrive ordered by their `page` field, but the numbering is renumbered 1..N
// so a gap in the API never produces a hole in the archive.
//
// The endpoint also returns site-wide promo cards hosted under /banners/ (seen
// on 2026-11-29: release 29 shipped 26 items where 3 were Discord/credits
// banners while its `pages` metadata said 23). They are not chapter pages, so
// they are dropped instead of being packed into the CBZ.
func buildSacachispaPages(items []sacachispaPageItem) []Page {
	pages := make([]Page, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item.URL) == "" {
			continue
		}
		if strings.Contains(item.URL, "/banners/") {
			continue
		}
		pages = append(pages, Page{
			Number: int64(len(pages) + 1),
			URL:    item.URL,
		})
	}
	return pages
}

// getJSON fetches and decodes an API response.
func (s *Sacachispa) getJSON(uri string, out any) error {
	body, err := http.GetText(http.RequestParams{
		URL:     uri,
		Referer: s.BaseUrl(),
	})
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(body), &out)
}

// sacachispaManga is GET /api/manga/<uuid>
type sacachispaManga struct {
	Success bool `json:"success"`
	Data    struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Slug  string `json:"slug"`
	} `json:"data"`
}

// sacachispaReleases is GET /api/releases/manga/<uuid>
type sacachispaReleases struct {
	Success bool                    `json:"success"`
	Data    []sacachispaReleaseData `json:"data"`
}

type sacachispaReleaseData struct {
	ID       string `json:"id"`
	Language string `json:"language"`
	Pages    int    `json:"pages"`
	Chapter  struct {
		ID             string  `json:"id"`
		Chapter        string  `json:"chapter"`
		Title          *string `json:"title"`
		PatreonOnly    bool    `json:"patreonOnly"`
		PatreonForever bool    `json:"patreonForever"`
	} `json:"chapter"`
	Group struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"group"`
}

// sacachispaRelease is GET /api/releases/<uuid>
type sacachispaRelease struct {
	Success bool `json:"success"`
	Data    struct {
		ID      string `json:"id"`
		Chapter struct {
			Chapter string `json:"chapter"`
		} `json:"chapter"`
		Manga struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			Slug  string `json:"slug"`
		} `json:"manga"`
	} `json:"data"`
}

// sacachispaPageItem is one item of GET /api/releases/<uuid>/pages
type sacachispaPageItem struct {
	ID   string `json:"id"`
	Page int    `json:"page"`
	URL  string `json:"url"`
}

// sacachispaPages is GET /api/releases/<uuid>/pages
type sacachispaPages struct {
	Success bool `json:"success"`
	Data    struct {
		Items []sacachispaPageItem `json:"items"`
	} `json:"data"`
}
