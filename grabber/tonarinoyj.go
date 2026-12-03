// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/elboletaire/manga-downloader/http"
)

// Tonarinoyj is a grabber for となりのヤングジャンプ (tonarinoyj.jp). The site has
// no server-rendered series page (every /series/{id} variant 404s), so the only
// catalogue source is the per-episode JSON document the reader fetches:
//
//	GET https://tonarinoyj.jp/episode/{id}.json
//
// Each document carries `readableProduct` with the episode number, title,
// `isPublic`/`hasPurchased`, its main pages (`pageStructure.pages[]` entries of
// type "main", extension-less CDN URLs), the series {id,title} and - crucially -
// `prevReadableProductUri`/`nextReadableProductUri`. The chapter list is therefore
// obtained by walking the prev chain back to the first episode (one request per
// episode), which is what the site's own viewer does; the per-series RSS feed
// (/rss/series/{id}) is accepted as a seed because it names the newest episode.
//
// Language is Japanese and the CDN (cdn-img.tonarinoyj.jp) serves pages without
// an extension over plain HTTP, so the packer sniffs each page's format.
type Tonarinoyj struct {
	*Grabber
	seedOnce sync.Once
	seed     *tonarinoyjEpisode
	seedErr  error
	episodes []*tonarinoyjEpisode
	walkErr  error
	walkOnce sync.Once
}

// NewTonarinoyj returns a new となりのヤングジャンプ grabber.
func NewTonarinoyj(g *Grabber) *Tonarinoyj {
	return &Tonarinoyj{Grabber: g}
}

// TonarinoyjChapter represents a となりのヤングジャンプ episode.
type TonarinoyjChapter struct {
	Chapter
	URL string
}

// tonarinoyjEpisodeRe matches the reader route ("/episode/{id}").
var tonarinoyjEpisodeRe = regexp.MustCompile(`^/episode/(\d+)/?$`)

// tonarinoyjFeedRe matches the per-series RSS/Atom feed ("/rss/series/{id}").
var tonarinoyjFeedRe = regexp.MustCompile(`^/(?:rss|atom)/series/(\d+)/?$`)

// tonarinoyjWalkLimit bounds the prev-chain walk. One Punch Man sits at ~320
// episodes; the limit only exists so a broken pointer cycle cannot loop forever.
const tonarinoyjWalkLimit = 5000

// tonarinoyjEpisode is the subset of the reader JSON this grabber relies on.
type tonarinoyjEpisode struct {
	ID           string   `json:"id"`
	Number       *float64 `json:"number"`
	Title        string   `json:"title"`
	IsPublic     bool     `json:"isPublic"`
	HasPurchased bool     `json:"hasPurchased"`
	Permalink    string   `json:"permalink"`
	PrevURI      *string  `json:"prevReadableProductUri"`
	NextURI      *string  `json:"nextReadableProductUri"`
	Series       struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"series"`
	PageStructure struct {
		Pages []struct {
			Type string `json:"type"`
			Src  string `json:"src"`
		} `json:"pages"`
	} `json:"pageStructure"`
}

// tonarinoyjPayload is the reader JSON envelope.
type tonarinoyjPayload struct {
	ReadableProduct tonarinoyjEpisode `json:"readableProduct"`
}

// tonarinoyjFeed is the minimal RSS shape needed to find the newest episode.
type tonarinoyjFeed struct {
	Items []struct {
		Link  string `xml:"link"`
		Title string `xml:"title"`
	} `xml:"channel>item"`
}

// Test returns true for tonarinoyj episode and per-series feed URLs. The
// hostname is matched exactly after stripping "www."; series pages do not exist
// on this site, so a listing URL is rejected instead of accepted and failing
// later.
func (t *Tonarinoyj) Test() (bool, error) {
	u, err := url.Parse(t.URL)
	if err != nil {
		return false, err
	}
	switch strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") {
	case "tonarinoyj.jp":
		if !tonarinoyjEpisodeRe.MatchString(u.Path) && !tonarinoyjFeedRe.MatchString(u.Path) {
			return false, nil
		}
		return true, nil
	}
	return false, nil
}

// fetchEpisode downloads and decodes one reader JSON document. The .json URL is
// derived from the episode URL, so both a reader link and a permalink work.
func (t *Tonarinoyj) fetchEpisode(rawURL string) (*tonarinoyjEpisode, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	m := tonarinoyjEpisodeRe.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("tonarinoyj: %q is not an /episode/ url", rawURL)
	}
	jsonURL := u.Scheme + "://" + u.Host + "/episode/" + m[1] + ".json"

	body, err := http.Get(http.RequestParams{URL: jsonURL})
	if err != nil {
		return nil, err
	}
	defer body.Close()

	var payload tonarinoyjPayload
	if err := json.NewDecoder(body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("tonarinoyj: decode %s: %w", jsonURL, err)
	}
	if payload.ReadableProduct.ID == "" {
		return nil, fmt.Errorf("tonarinoyj: %s carries no readableProduct", jsonURL)
	}
	return &payload.ReadableProduct, nil
}

// seedEpisode resolves the URL the user passed to the newest episode of the
// series: an /episode/ link is used directly, while an RSS/Atom feed is read for
// its newest item (feeds only list currently-free episodes, so they are a seed,
// not a catalogue).
func (t *Tonarinoyj) seedEpisode() (*tonarinoyjEpisode, error) {
	t.seedOnce.Do(func() {
		u, err := url.Parse(t.URL)
		if err != nil {
			t.seedErr = err
			return
		}
		if tonarinoyjEpisodeRe.MatchString(u.Path) {
			t.seed, t.seedErr = t.fetchEpisode(t.URL)
			return
		}
		if !tonarinoyjFeedRe.MatchString(u.Path) {
			t.seedErr = errors.New("tonarinoyj: not an episode or series feed url")
			return
		}

		body, err := http.Get(http.RequestParams{URL: t.URL})
		if err != nil {
			t.seedErr = err
			return
		}
		defer body.Close()

		var feed tonarinoyjFeed
		if err := xml.NewDecoder(body).Decode(&feed); err != nil {
			t.seedErr = fmt.Errorf("tonarinoyj: decode feed: %w", err)
			return
		}
		for _, item := range feed.Items {
			link := strings.TrimSpace(item.Link)
			if tonarinoyjEpisodeRe.MatchString(mustPath(link)) {
				t.seed, t.seedErr = t.fetchEpisode(link)
				return
			}
		}
		t.seedErr = errors.New("tonarinoyj: feed lists no episode")
	})
	return t.seed, t.seedErr
}

// walk collects the whole series by following prevReadableProductUri back from
// the seed episode. The chain is fetched once and cached, because both
// FetchTitle and FetchChapters need it.
func (t *Tonarinoyj) walk() ([]*tonarinoyjEpisode, error) {
	t.walkOnce.Do(func() {
		ep, err := t.seedEpisode()
		if err != nil {
			t.walkErr = err
			return
		}

		var reversed []*tonarinoyjEpisode
		seen := map[string]bool{}
		for ep != nil {
			if seen[ep.ID] || len(reversed) >= tonarinoyjWalkLimit {
				break
			}
			seen[ep.ID] = true
			reversed = append(reversed, ep)
			if ep.PrevURI == nil || *ep.PrevURI == "" {
				break
			}
			prev, err := t.fetchEpisode(*ep.PrevURI)
			if err != nil {
				// a broken prev pointer should not lose the chapters already
				// walked; keep them and let the caller see the warning
				t.walkErr = err
				break
			}
			ep = prev
		}

		for i, n := 0, len(reversed); i < n/2; i++ {
			reversed[i], reversed[n-1-i] = reversed[n-1-i], reversed[i]
		}
		t.episodes = reversed
	})
	return t.episodes, t.walkErr
}

// FetchTitle returns the series title carried by the reader JSON.
func (t *Tonarinoyj) FetchTitle() (string, error) {
	ep, err := t.seedEpisode()
	if err != nil {
		return "", err
	}
	title := sanitizeTitle(ep.Series.Title)
	if title == "" {
		return "", errors.New("tonarinoyj: no series title in the episode json")
	}
	return title, nil
}

// FetchChapters returns the series episodes in reading order. Episodes that are
// not public (locked/paid) are skipped: their pages are not downloadable without
// an account, and including them would make the downloader fail on every run.
func (t *Tonarinoyj) FetchChapters() (chapters Filterables, errs []error) {
	episodes, err := t.walk()
	if err != nil && len(episodes) == 0 {
		return nil, []error{err}
	}
	if err != nil {
		errs = append(errs, err)
	}

	for i, ep := range episodes {
		if !ep.IsPublic && !ep.HasPurchased {
			continue
		}
		number := float64(i + 1)
		if ep.Number != nil {
			number = *ep.Number
		}
		title := sanitizeTitle(ep.Title)
		if title == "" {
			title = fmt.Sprintf("Ch %v", number)
		}
		chapters = append(chapters, &TonarinoyjChapter{
			Chapter: Chapter{
				Number:    number,
				Title:     title,
				SortOrder: float64(i + 1),
			},
			URL: t.episodeURL(ep),
		})
	}
	return chapters, errs
}

// episodeURL prefers the canonical permalink and falls back to one built from
// the episode id.
func (t *Tonarinoyj) episodeURL(ep *tonarinoyjEpisode) string {
	if p := strings.TrimSpace(ep.Permalink); strings.HasPrefix(p, "http") {
		return p
	}
	return t.BaseUrl() + "/episode/" + ep.ID
}

// FetchChapter fetches one episode's pages. Only "main" pages are images; the
// reader also emits "link", "other" and "backMatter" entries (navigation and
// end-of-chapter cards) with no src, which are not pages.
func (t *Tonarinoyj) FetchChapter(f Filterable) (*Chapter, error) {
	mchap := f.(*TonarinoyjChapter)

	ep, err := t.fetchEpisode(mchap.URL)
	if err != nil {
		return nil, err
	}
	if !ep.IsPublic && !ep.HasPurchased {
		return nil, fmt.Errorf("tonarinoyj: episode %q is not public (login/purchase required)", f.GetTitle())
	}

	base, err := url.Parse(mchap.URL)
	if err != nil {
		return nil, err
	}

	pages := []Page{}
	for _, p := range ep.PageStructure.Pages {
		if p.Type != "main" {
			continue
		}
		raw := strings.TrimSpace(p.Src)
		if raw == "" {
			continue
		}
		pages = append(pages, Page{
			Number: int64(len(pages) + 1),
			URL:    tonarinoyjResolveURL(base, raw),
		})
	}

	if len(pages) == 0 {
		return nil, fmt.Errorf("tonarinoyj: episode %q has no main pages (selector drift?)", f.GetTitle())
	}

	return &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		SortOrder:  mchap.GetSortOrder(),
		PagesCount: int64(len(pages)),
		Language:   "ja",
		Pages:      pages,
	}, nil
}

// mustPath returns the path of a URL, or "" when it cannot be parsed.
func mustPath(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return u.Path
}

// tonarinoyjResolveURL turns a page reference into an absolute URL. The CDN
// always emits absolute URLs, but relative and protocol-relative forms are
// tolerated so a CDN change does not break the adapter.
func tonarinoyjResolveURL(base *url.URL, raw string) string {
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	if strings.HasPrefix(raw, "//") {
		return base.Scheme + ":" + raw
	}
	if strings.HasPrefix(raw, "/") {
		return base.Scheme + "://" + base.Host + raw
	}
	ref, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return base.ResolveReference(ref).String()
}
