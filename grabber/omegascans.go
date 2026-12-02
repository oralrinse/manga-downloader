// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/http"
)

// Omegascans is a grabber for omegascans.org, a Next.js App Router comic
// platform. Its series pages render an empty chapter container: the chapter
// list is fetched client-side from a public JSON API, so a selector-driven
// grabber silently sees zero chapters. Reader pages likewise render no page
// images; the ordered image URLs live in the RSC flight payload behind an
// `"images":"$<id>"` indirection. The newest chapters are paid (a non-zero
// `price` with a future `free_at`), and their reader payload lists no images at
// all, so they are skipped rather than packed as empty archives.
type Omegascans struct {
	*Grabber
	seriesID string
	title    string
}

// NewOmegascans creates a new Omegascans grabber
func NewOmegascans(g *Grabber) *Omegascans {
	return &Omegascans{Grabber: g}
}

// OmegascansChapter represents an Omegascans chapter
type OmegascansChapter struct {
	Chapter
	// URL is the chapter reader page URL
	URL string
}

var (
	omegascansHostRe = regexp.MustCompile(`(?i)(^|\.)omegascans\.org$`)
	// the series id is the only stable key the chapter API accepts; slugs were
	// renamed on this site before, ids were not
	omegascansSeriesIDRe = regexp.MustCompile(`"series_id":(\d+)`)
	omegascansTitleRe    = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
)

// Test returns true if the URL is an Omega Scans URL. It only checks the
// hostname (no fetch) so it can be tried early without extra requests.
func (o *Omegascans) Test() (bool, error) {
	u, err := url.Parse(o.URL)
	if err != nil {
		return false, nil
	}
	return omegascansHostRe.MatchString(u.Hostname()), nil
}

// FetchTitle fetches and returns the manga title
func (o *Omegascans) FetchTitle() (string, error) {
	if o.title != "" {
		return o.title, nil
	}

	body, err := http.GetText(http.RequestParams{URL: o.URL, Referer: o.BaseUrl()})
	if err != nil {
		return "", err
	}

	m := omegascansTitleRe.FindStringSubmatch(body)
	if m == nil {
		return "", fmt.Errorf("no title found on %s (is it a series page?)", o.URL)
	}

	o.title = sanitizeTitle(stripTags(m[1]))
	if o.title == "" {
		return "", errors.New("series page has an empty title")
	}
	return o.title, nil
}

// FetchChapters returns the chapters of the manga from the public chapter API.
// Paid chapters (a price with a future free date) are skipped: their reader
// carries no images, so listing them would only produce empty downloads.
func (o *Omegascans) FetchChapters() (chapters Filterables, errs []error) {
	id, err := o.ensureSeriesID()
	if err != nil {
		return nil, []error{err}
	}

	apiURL := o.apiBase() + "/chapter/query?page=1&perPage=10000&series_id=" + id
	body, err := http.GetText(http.RequestParams{URL: apiURL, Referer: o.URL})
	if err != nil {
		return nil, []error{err}
	}

	chapters, paid, err := omegascansChaptersFromAPI(body, strings.TrimSuffix(o.URL, "/"), time.Now())
	if err != nil {
		return nil, []error{err}
	}
	if len(chapters) == 0 {
		return nil, []error{fmt.Errorf("no free chapter found (all %d chapters are paid)", paid)}
	}
	return chapters, nil
}

// omegascansChaptersFromAPI turns the chapter API payload into chapters,
// skipping paid ones (a non-zero price with a future free date): their reader
// payload lists no images, so listing them would only produce empty downloads.
// It is pure so it can be pinned against a captured response.
func omegascansChaptersFromAPI(body, seriesURL string, now time.Time) (chapters Filterables, paid int, err error) {
	var payload struct {
		Data []struct {
			Name  string  `json:"chapter_name"`
			Slug  string  `json:"chapter_slug"`
			Price float64 `json:"price"`
			// free_at is set for chapters that are still paid; it disappears
			// (or is in the past) once the chapter is free
			FreeAt *time.Time `json:"free_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		return nil, 0, fmt.Errorf("chapter API returned no usable data: %w", err)
	}
	if len(payload.Data) == 0 {
		return nil, 0, errors.New("chapter API returned no chapters")
	}

	for _, c := range payload.Data {
		if c.Price > 0 && (c.FreeAt == nil || c.FreeAt.After(now)) {
			paid++
			continue
		}
		slug := strings.TrimSpace(c.Slug)
		if slug == "" {
			slug = strings.TrimSpace(c.Name)
		}
		number, ok := parseChapterNumber(c.Name)
		if !ok {
			number, ok = parseChapterNumber(slug)
		}
		if !ok || slug == "" {
			continue
		}
		chapters = append(chapters, &OmegascansChapter{
			Chapter: Chapter{Number: number, Title: chapterTitleOrDefault(c.Name, number)},
			URL:     seriesURL + "/" + slug,
		})
	}

	return chapters, paid, nil
}

// FetchChapter fetches a chapter and its pages out of the reader's flight
// payload.
func (o *Omegascans) FetchChapter(f Filterable) (*Chapter, error) {
	ch, ok := f.(*OmegascansChapter)
	if !ok {
		return nil, fmt.Errorf("unexpected chapter type %T", f)
	}

	body, err := http.GetText(http.RequestParams{URL: ch.URL, Referer: o.URL})
	if err != nil {
		return nil, err
	}

	stream, err := nextFlightStream(body)
	if err != nil {
		return nil, err
	}
	urls, err := FlightImages(stream)
	if err != nil {
		return nil, fmt.Errorf("chapter %s: %w (it may be premium)", formatChapterNumber(f.GetNumber()), err)
	}

	chapter := &Chapter{
		Title:    ch.Title,
		Number:   ch.Number,
		Language: "en",
	}
	for _, src := range urls {
		src = strings.TrimSpace(src)
		if !strings.HasPrefix(src, "http") {
			src = o.BaseUrl() + "/" + strings.TrimPrefix(src, "/")
		}
		chapter.Pages = append(chapter.Pages, Page{
			Number: int64(len(chapter.Pages) + 1),
			URL:    src,
		})
	}
	chapter.PagesCount = int64(len(chapter.Pages))
	return chapter, nil
}

// ensureSeriesID fetches the series page once and caches the series id the
// chapter API needs.
func (o *Omegascans) ensureSeriesID() (string, error) {
	if o.seriesID != "" {
		return o.seriesID, nil
	}

	body, err := http.GetText(http.RequestParams{URL: o.URL, Referer: o.BaseUrl()})
	if err != nil {
		return "", err
	}
	id := omegascansSeriesID(body)
	if id == "" {
		return "", fmt.Errorf("no series id found on %s (is it a series page?)", o.URL)
	}
	o.seriesID = id
	return o.seriesID, nil
}

// omegascansSeriesID extracts the numeric series id from a series page. The id
// is rendered by React inside the RSC flight payload, where the raw HTML only
// carries it JSON-escaped (\"), so the decoded stream is tried as well.
func omegascansSeriesID(body string) string {
	if m := omegascansSeriesIDRe.FindStringSubmatch(body); m != nil {
		return m[1]
	}
	if stream, err := nextFlightStream(body); err == nil {
		if m := omegascansSeriesIDRe.FindStringSubmatch(stream); m != nil {
			return m[1]
		}
	}
	return ""
}

// apiBase is the public JSON API host. It is derived from the site host so a
// mirror served under another name still resolves to its own API.
func (o *Omegascans) apiBase() string {
	u, err := url.Parse(o.BaseUrl())
	if err != nil || u.Host == "" {
		return "https://api.omegascans.org"
	}
	host := strings.TrimPrefix(u.Hostname(), "www.")
	return "https://api." + host
}

// stripTags removes the tags a title may carry in the series heading.
func stripTags(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '<':
			depth++
		case r == '>':
			if depth > 0 {
				depth--
			}
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
