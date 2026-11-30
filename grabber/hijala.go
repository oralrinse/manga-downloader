// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

// Hijala is a grabber for en-hijala.com: no Cloudflare, everything is plain
// HTTP. The site was migrated to a "vcomics" React/TanStack Start theme in
// 2026-11: series URLs stay slug-based (/series/<slug>) and chapter URLs are
// now /series/<slug>/chapter-<n>, but the numeric series key is no longer
// exposed in a Next.js RSC payload. It now appears in the TanStack dehydrated
// data as `post:{id:<n>,slug:"<slug>"` (series page), or as
// `mangaPostId:<n>` (chapter page). The paginated chapters JSON API
// (api.en-hijala.com/api/chapters) is unchanged and still keyed by that id.
//
// Reader pages continue to embed every image server-side. Two storage layouts
// coexist: older chapters use .../<series>/page-0001_...webp, newer ones use
// .../<series>/01.webp (often with a double slash after the host).
type Hijala struct {
	*Grabber
	title  string
	postID string
}

func NewHijala(g *Grabber) *Hijala {
	return &Hijala{Grabber: g}
}

// HijalaChapter represents a Hijala chapter. Locked marks coin/paywall-only
// chapters reported by the chapters API (they have no readable pages).
type HijalaChapter struct {
	Chapter
	Slug   string
	Locked bool
}

// hijalaPostIDRe matches the pre-2026-11 Next.js RSC payload, where the id was
// JSON-escaped as `postId\":39`.
var hijalaPostIDRe = regexp.MustCompile(`postId\\?":(\d+)`)

// hijalaMangaPostIDRe matches the 2026-11 vcomics chapter-page payload
// (`mangaPostId:58`).
var hijalaMangaPostIDRe = regexp.MustCompile(`mangaPostId\\?"?\s*:\s*(\d+)`)

// hijalaImageRe matches a chapter page image URL in either storage layout. The
// old layout nests page-0001_... files under a per-chapter code; the new one
// has numeric filenames. Both can carry a doubled slash after the host.
var hijalaImageRe = regexp.MustCompile(`https://storage\.en-hijala\.com//?upload/series/[^"\\ ]*\.(?:jpe?g|png|webp|gif)`)

// hijalaPageNumberRe extracts the ordinal ("page-0007") embedded in the old
// image filename layout, used to sort pages since neither the RSC payload nor
// the TanStack data guarantees reading order.
var hijalaPageNumberRe = regexp.MustCompile(`/page-(\d+)`)

// Test returns true if the URL is an en-hijala.com (or current en-hijala.to
// mirror) URL
func (h *Hijala) Test() (bool, error) {
	re := regexp.MustCompile(`en-hijala\.(?:com|to)`)
	return re.MatchString(h.URL), nil
}

// FetchTitle fetches and returns the manga title
func (h *Hijala) FetchTitle() (string, error) {
	if h.title != "" {
		return h.title, nil
	}

	body, err := http.GetText(http.RequestParams{URL: h.URL})
	if err != nil {
		return "", err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return "", err
	}

	title := strings.TrimSpace(doc.Find("title").First().Text())
	title = strings.TrimSuffix(title, " - Hijala Translations")
	title = strings.TrimSuffix(title, " Manga")
	title = strings.TrimSuffix(title, " Manhwa")
	title = strings.TrimSuffix(title, " Manhua")

	h.title = sanitizeTitle(title)

	return h.title, nil
}

// seriesPostID fetches the series page and extracts the numeric id used by the
// site's JSON API. The legacy RSC regex is kept first so cached/older pages
// keep working; the vcomics TanStack data is the live shape since 2026-11-29.
func (h *Hijala) seriesPostID() (string, error) {
	if h.postID != "" {
		return h.postID, nil
	}

	body, err := http.GetText(http.RequestParams{URL: h.URL})
	if err != nil {
		return "", err
	}

	slug, err := h.seriesSlug()
	if err != nil {
		return "", err
	}
	if id, ok := parseHijalaPostID(body, slug); ok {
		h.postID = id
		return h.postID, nil
	}

	return "", fmt.Errorf("could not find series id in %s", h.URL)
}

// parseHijalaPostID extracts the numeric series id from either payload
// generation. The legacy RSC shape is tried first so cached/older pages keep
// working; the vcomics TanStack data is the live shape since 2026-11-29.
func parseHijalaPostID(body, slug string) (string, bool) {
	if m := hijalaPostIDRe.FindStringSubmatch(body); len(m) == 2 {
		return m[1], true
	}
	if m := hijalaMangaPostIDRe.FindStringSubmatch(body); len(m) == 2 {
		return m[1], true
	}

	// Live series pages carry the series object as
	// `post:$R[50]={id:58,slug:"fog-land",...}`. Anchor the id to the slug so a
	// recommendation card for another series can never be picked up by mistake.
	postRe := regexp.MustCompile(`id:(\d+),slug:"` + regexp.QuoteMeta(slug) + `"`)
	if m := postRe.FindStringSubmatch(body); len(m) == 2 {
		return m[1], true
	}

	return "", false
}

// FetchChapters returns the chapters of the manga
func (h *Hijala) FetchChapters() (chapters Filterables, errs []error) {
	postID, err := h.seriesPostID()
	if err != nil {
		return nil, []error{err}
	}

	skip := 0
	for {
		uri := fmt.Sprintf("https://api.en-hijala.com/api/chapters?postId=%s&skip=%d", postID, skip)
		body, err := http.GetText(http.RequestParams{
			URL:     uri,
			Referer: h.URL,
		})
		if err != nil {
			errs = append(errs, err)
			return
		}

		feed := hijalaChaptersFeed{}
		if err = json.Unmarshal([]byte(body), &feed); err != nil {
			errs = append(errs, err)
			return
		}
		if len(feed.Post.Chapters) == 0 {
			return
		}

		for _, c := range feed.Post.Chapters {
			title := c.Title
			if title == "" {
				title = "Chapter " + strconv.FormatFloat(c.Number, 'f', -1, 64)
			}
			chapters = append(chapters, &HijalaChapter{
				Chapter{
					Number: c.Number,
					Title:  title,
				},
				c.Slug,
				c.IsPermanentlyLocked || c.IsLockedByCoins || !c.IsAccessible,
			})
		}

		skip += len(feed.Post.Chapters)
		if skip >= feed.TotalChapterCount {
			return
		}
	}
}

// FetchChapter fetches a chapter and its pages
func (h *Hijala) FetchChapter(f Filterable) (*Chapter, error) {
	hchap := f.(*HijalaChapter)

	if hchap.Locked {
		return nil, fmt.Errorf("chapter %s is locked (coins/paywall)", formatChapterNumber(f.GetNumber()))
	}

	seriesSlug, err := h.seriesSlug()
	if err != nil {
		return nil, err
	}

	uri, _ := url.JoinPath(h.BaseUrl(), "series", seriesSlug, hchap.Slug)
	body, err := http.GetText(http.RequestParams{
		URL:     uri,
		Referer: h.URL,
	})
	if err != nil {
		return nil, err
	}

	pages := parseHijalaPages(body, seriesSlug)
	if len(pages) == 0 {
		return nil, fmt.Errorf("no pages found for chapter %s", formatChapterNumber(f.GetNumber()))
	}

	chapter := &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		Language:   "en",
		Pages:      pages,
		PagesCount: int64(len(pages)),
	}

	return chapter, nil
}

// parseHijalaPages extracts, normalizes, dedupes and orders the image URLs of a
// chapter page. Only URLs under this series' own storage folder are accepted,
// which keeps feature images, covers and recommendation cards out.
func parseHijalaPages(body, slug string) []Page {
	seriesRe := regexp.MustCompile(
		`https://storage\.en-hijala\.com//?upload/series/` + regexp.QuoteMeta(slug) + `/[^"\\ ]*\.(?:jpe?g|png|webp|gif)`,
	)

	seen := map[string]bool{}
	type imgURL struct {
		num int
		url string
	}
	var imgs []imgURL
	for _, src := range hijalaImageRe.FindAllString(body, -1) {
		if !seriesRe.MatchString(src) {
			continue
		}
		// The live site emits a doubled slash after the host; normalize it so
		// dedupe and downloads see one canonical URL.
		src = strings.Replace(src, "storage.en-hijala.com//upload/", "storage.en-hijala.com/upload/", 1)
		if seen[src] {
			continue
		}
		seen[src] = true

		num := len(imgs) + 1
		if n, ok := hijalaPageOrdinal(src); ok {
			num = n
		}
		imgs = append(imgs, imgURL{num: num, url: src})
	}
	sort.SliceStable(imgs, func(i, j int) bool { return imgs[i].num < imgs[j].num })

	pages := make([]Page, 0, len(imgs))
	for i, img := range imgs {
		pages = append(pages, Page{
			Number: int64(i + 1),
			URL:    img.url,
		})
	}

	return pages
}

// hijalaPageOrdinal reads the page position from an image URL: `page-0007_...`
// in the old layout, a numeric basename like `07.webp` in the new one.
func hijalaPageOrdinal(src string) (int, bool) {
	if m := hijalaPageNumberRe.FindStringSubmatch(src); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return n, true
		}
	}

	base := src[strings.LastIndex(src, "/")+1:]
	if i := strings.Index(base, "."); i > 0 {
		if n, err := strconv.Atoi(base[:i]); err == nil {
			return n, true
		}
	}

	return 0, false
}

// seriesSlug returns the series slug from the URL (i.e. "double-click" for
// https://en-hijala.com/series/double-click)
func (h *Hijala) seriesSlug() (string, error) {
	re := regexp.MustCompile(`/series/([^/?#]+)`)
	matches := re.FindStringSubmatch(h.URL)
	if len(matches) != 2 {
		return "", fmt.Errorf("could not find series slug in url %s", h.URL)
	}
	return matches[1], nil
}

// hijalaChaptersFeed is the JSON feed for the paginated chapters list
type hijalaChaptersFeed struct {
	Post struct {
		Chapters []struct {
			Slug                string  `json:"slug"`
			Number              float64 `json:"number"`
			Title               string  `json:"title"`
			IsPermanentlyLocked bool    `json:"isPermanentlyLocked"`
			IsLockedByCoins     bool    `json:"isLockedByCoins"`
			IsAccessible        bool    `json:"isAccessible"`
		} `json:"chapters"`
	} `json:"post"`
	TotalChapterCount int `json:"totalChapterCount"`
}
