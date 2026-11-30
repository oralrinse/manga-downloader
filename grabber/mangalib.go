// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/elboletaire/manga-downloader/http"
)

// mangalibApi is the JSON api host for mangalib.me. The site itself
// (mangalib.me) is a Vue/Nuxt SPA sitting behind a passive DDoS-Guard (it
// just sets cookies, it doesn't challenge plain GETs), but both the chapters
// list and the chapter pages are served anonymously by this separate api
// host, no cloudflare/browser needed.
var mangalibApi = "https://api2.mangalib.me/api"

// mangalibSiteID is the mangalib.me site id on the api constants endpoint
// (/constants?fields[]=imageServers).
const mangalibSiteID = 1

// mangalibImageServerPreference orders the CDN entries of that endpoint.
// The endpoint still advertises "main" as https://img2.imglib.info, but on
// 2026-11-30 that host answered 403 to every shape of request we tried (bare,
// with Referer, with Referer + browser User-Agent), while "secondary"
// (https://img3.cdnrulib.link) and "compress" (https://img3.cdnlibs.org)
// served the exact same page bytes with a Referer. So working CDNs are
// preferred over the advertised "main" instead of hardcoding a single host
// that can die. Images must be requested with a Referer but *without* an
// Origin header, or the CDN 403s - see http.RequestParams.Origin, which
// mangalib deliberately never sets.
var mangalibImageServerPreference = []string{"secondary", "compress", "main", "download"}

// Mangalib is a grabber for mangalib.me
type Mangalib struct {
	*Grabber
	title string
	// imageServerURL caches the resolved page-image CDN base url
	imageServerURL string
}

func NewMangalib(g *Grabber) *Mangalib {
	return &Mangalib{Grabber: g}
}

// MangalibChapter represents a Mangalib Chapter
type MangalibChapter struct {
	Chapter
	// Volume and Num are the raw "volume"/"number" fields as returned by the
	// chapters list api, needed verbatim to requery the single chapter (the
	// parsed Number float64 isn't precise/safe enough to rebuild them, e.g.
	// leading zeros or non-numeric suffixes some series use for extras).
	Volume string
	Num    string
}

// Test returns true if the URL is a mangalib.me URL
func (m *Mangalib) Test() (bool, error) {
	re := regexp.MustCompile(`mangalib\.me`)
	return re.MatchString(m.URL), nil
}

// FetchTitle fetches and returns the manga title
func (m *Mangalib) FetchTitle() (string, error) {
	if m.title != "" {
		return m.title, nil
	}

	slug, err := m.seriesSlug()
	if err != nil {
		return "", err
	}

	body, err := http.GetText(http.RequestParams{
		URL:     mangalibApi + "/manga/" + slug,
		Referer: m.BaseUrl(),
	})
	if err != nil {
		return "", err
	}

	feed := struct {
		Data struct {
			Name    string `json:"name"`
			RusName string `json:"rus_name"`
		} `json:"data"`
	}{}
	if err = json.Unmarshal([]byte(body), &feed); err != nil {
		return "", err
	}

	title := feed.Data.RusName
	if title == "" {
		title = feed.Data.Name
	}
	m.title = sanitizeTitle(title)

	return m.title, nil
}

// FetchChapters returns the chapters of the manga
func (m Mangalib) FetchChapters() (chapters Filterables, errs []error) {
	slug, err := m.seriesSlug()
	if err != nil {
		return nil, []error{err}
	}

	body, err := http.GetText(http.RequestParams{
		URL:     mangalibApi + "/manga/" + slug + "/chapters",
		Referer: m.BaseUrl(),
	})
	if err != nil {
		return nil, []error{err}
	}

	feed := mangalibChaptersFeed{}
	if err = json.Unmarshal([]byte(body), &feed); err != nil {
		return nil, []error{err}
	}

	for _, c := range feed.Data {
		num, err := strconv.ParseFloat(c.Number, 64)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		chapters = append(chapters, &MangalibChapter{
			Chapter{
				Number:   num,
				Title:    c.Name,
				Language: "ru",
			},
			c.Volume,
			c.Number,
		})
	}

	return chapters, errs
}

// FetchChapter fetches a chapter and its pages
func (m *Mangalib) FetchChapter(f Filterable) (*Chapter, error) {
	mchap := f.(*MangalibChapter)
	slug, err := m.seriesSlug()
	if err != nil {
		return nil, err
	}

	// The api resolves a bare number+volume query to a specific
	// translation team's chapter (its "branch") when a chapter has more than
	// one; it picks the same one (the earliest/first-listed team) that the
	// site itself opens by default when a reader doesn't pick a group, so we
	// don't need to resolve/pass a branch_id ourselves.
	params := url.Values{}
	params.Add("number", mchap.Num)
	params.Add("volume", mchap.Volume)

	body, err := http.GetText(http.RequestParams{
		URL:     fmt.Sprintf("%s/manga/%s/chapter?%s", mangalibApi, slug, params.Encode()),
		Referer: m.BaseUrl(),
	})
	if err != nil {
		return nil, err
	}

	feed := struct {
		Data struct {
			Pages []struct {
				Url string `json:"url"`
			} `json:"pages"`
		} `json:"data"`
	}{}
	if err = json.Unmarshal([]byte(body), &feed); err != nil {
		return nil, err
	}

	imageServer, err := m.imageServer()
	if err != nil {
		return nil, err
	}

	chapter := &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		Language:   "ru",
		PagesCount: int64(len(feed.Data.Pages)),
	}
	for i, p := range feed.Data.Pages {
		// p.Url is a server-relative path starting with "//" (e.g.
		// "//manga/one-piece/chapters/123/abc.jpg"); it is *not* a
		// protocol-relative URL (there's no host after the "//"), so only its
		// leading slashes are trimmed before joining it to the CDN base.
		chapter.Pages = append(chapter.Pages, Page{
			Number: int64(i + 1),
			URL:    imageServer + "/" + strings.TrimLeft(p.Url, "/"),
		})
	}

	return chapter, nil
}

// seriesSlug returns the manga slug from the series URL. Both the
// "{id}--{slug}" form (https://mangalib.me/ru/manga/206--one-piece) and the
// bare slug form (https://mangalib.me/manga/one-piece) work as-is against
// the api, so it's returned verbatim.
func (m Mangalib) seriesSlug() (string, error) {
	re := regexp.MustCompile(`/manga/([^/?#]+)`)
	matches := re.FindStringSubmatch(m.URL)
	if len(matches) != 2 {
		return "", fmt.Errorf("could not find manga slug in url %s", m.URL)
	}
	return matches[1], nil
}

// mangalibChaptersFeed is the JSON feed for the chapters list. Each entry is
// one unique (volume, number) chapter - translation-team alternatives are
// nested under "branches" and not exposed here, since the plain chapter
// endpoint already resolves to a sensible default (see FetchChapter).
type mangalibChaptersFeed struct {
	Data []struct {
		Volume string `json:"volume"`
		Number string `json:"number"`
		Name   string `json:"name"`
	} `json:"data"`
}

// mangalibConstantsFeed mirrors /constants?fields[]=imageServers
type mangalibConstantsFeed struct {
	Data struct {
		ImageServers []struct {
			Id      string `json:"id"`
			Url     string `json:"url"`
			SiteIds []int  `json:"site_ids"`
		} `json:"imageServers"`
	} `json:"data"`
}

// imageServer returns (and caches) the CDN base url used to build page image
// urls, resolved from the api server list (see
// mangalibImageServerPreference for the ordering rationale).
func (m *Mangalib) imageServer() (string, error) {
	if m.imageServerURL != "" {
		return m.imageServerURL, nil
	}

	body, err := http.GetText(http.RequestParams{
		URL:     mangalibApi + "/constants?fields[]=imageServers",
		Referer: m.BaseUrl(),
	})
	if err != nil {
		return "", err
	}

	feed := mangalibConstantsFeed{}
	if err = json.Unmarshal([]byte(body), &feed); err != nil {
		return "", err
	}

	for _, id := range mangalibImageServerPreference {
		for _, srv := range feed.Data.ImageServers {
			if srv.Id != id || srv.Url == "" {
				continue
			}
			if !mangalibServesSite(srv.SiteIds) {
				continue
			}
			m.imageServerURL = strings.TrimSuffix(srv.Url, "/")
			return m.imageServerURL, nil
		}
	}

	return "", fmt.Errorf("mangalib: no usable image server in /constants for site id %d", mangalibSiteID)
}

// mangalibServesSite reports whether a constants entry applies to mangalib.me
func mangalibServesSite(siteIds []int) bool {
	for _, id := range siteIds {
		if id == mangalibSiteID {
			return true
		}
	}
	return false
}
