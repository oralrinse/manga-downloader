// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"

	"github.com/elboletaire/manga-downloader/http"
)

// Vortexscans is a grabber for vortexscans.org.
//
// The site used to be an astroPlatform site, but the series page was migrated
// to TanStack Start: the totalChapterCount marker still survives in an inline
// React flight script, but there is no <astro-island> tag left holding it, and
// the rendered DOM only lists the most recent chapters (~26 of 119 for the
// largest series measured). Neither the astro hydration props nor the anchors
// are a complete chapter list any more. The site's public JSON API is:
//
//	GET <site>/api/post?postSlug=<slug>      title + post id + chapter bounds
//	GET <site>/api/chapters?postId=<id>      every chapter, locked ones included
//
// Reader pages are still plain server-rendered HTML (<img
// data-reader-page-image> tags), so FetchChapter keeps delegating the actual
// parsing to astroPlatform.FetchChapter; only the title and chapter sources
// differ from the Astro sites.
type Vortexscans struct {
	astroPlatform
	// post caches the /api/post response: FetchTitle and FetchChapters both
	// need it, and it is the only place the post id comes from
	post *vortexPost
	// postURL is kept so errors can name the request that failed even when
	// the response decoded but the fields the grabber needs are missing
	postURL string
}

func NewVortexscans(g *Grabber) *Vortexscans {
	return &Vortexscans{astroPlatform: astroPlatform{Grabber: g}}
}

// Test returns true if the URL is a vortexscans.org URL
func (v *Vortexscans) Test() (bool, error) {
	re := regexp.MustCompile(`vortexscans\.org`)
	return re.MatchString(v.URL), nil
}

// FetchTitle returns the series title as shown on the site (post.postTitle)
func (v *Vortexscans) FetchTitle() (string, error) {
	post, err := v.fetchPost()
	if err != nil {
		return "", err
	}

	title := sanitizeTitle(post.Post.PostTitle)
	if title == "" {
		return "", fmt.Errorf("vortexscans: the post at %s has an empty postTitle", v.postURL)
	}

	return title, nil
}

// FetchChapters returns every chapter of the series, ascending by number.
// Locked (coins/paid early access) chapters stay in the list: FetchChapter is
// where a locked chapter becomes a diagnosable error, while dropping it here
// would make the newest release look like it never existed.
func (v *Vortexscans) FetchChapters() (chapters Filterables, errs []error) {
	post, err := v.fetchPost()
	if err != nil {
		return nil, []error{err}
	}

	endpoint := v.BaseUrl() + "/api/chapters?" + url.Values{"postId": {strconv.Itoa(post.Post.ID)}}.Encode()
	body, err := http.GetText(http.RequestParams{
		URL:     endpoint,
		Referer: v.URL,
		Headers: map[string]string{"Accept": "application/json"},
	})
	if err != nil {
		// *http.HTTPStatusError already names the URL and the status code
		return nil, []error{err}
	}

	var resp vortexChaptersResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		return nil, []error{fmt.Errorf("vortexscans: could not decode the chapter list from %s: %w", endpoint, err)}
	}

	if len(resp.Post.Chapters) == 0 {
		return nil, []error{fmt.Errorf("vortexscans: the chapter list from %s is empty", endpoint)}
	}

	for _, c := range resp.Post.Chapters {
		if c.Slug == "" {
			return nil, []error{fmt.Errorf(
				"vortexscans: chapter %s from %s has no slug, so its reader page URL cannot be built",
				formatChapterNumber(c.Number), endpoint,
			)}
		}
		chapters = append(chapters, &VortexChapter{
			AstroChapter: AstroChapter{
				Chapter: Chapter{
					Number: c.Number,
					Title:  chapterTitleOrDefault(c.Title, c.Number),
				},
				Slug: c.Slug,
			},
			ID: c.ID,
		})
	}

	// the array is the truth, not totalChapterCount (already measured stale:
	// 5 while lastChapter.number is 6); but the bounds the post advertises
	// must be inside it, otherwise the response was truncated
	if err := assertChapterBounds(post, resp.Post.Chapters, endpoint); err != nil {
		return nil, []error{err}
	}

	chapters.SortByNumber()

	return chapters, nil
}

// FetchChapter returns a chapter and its pages. Reader pages are still server
// rendered, so the parsing (and the "no pages" diagnosis) stays in
// astroPlatform.FetchChapter; this only bridges the API chapter type to it and
// guarantees a reader page that yields zero pages never looks like a
// successful, empty download (that is what a locked chapter serves).
func (v *Vortexscans) FetchChapter(f Filterable) (*Chapter, error) {
	achap := f
	if c, ok := f.(*VortexChapter); ok {
		achap = &c.AstroChapter
	}

	chapter, err := v.astroPlatform.FetchChapter(achap)
	if err != nil {
		return nil, fmt.Errorf("vortexscans: could not fetch chapter %s: %w", f.GetTitle(), err)
	}
	if chapter == nil || len(chapter.Pages) == 0 {
		return nil, fmt.Errorf(
			"vortexscans: chapter %s has no pages: the reader page returned no page images, which is what a locked (coins/paid early access) chapter looks like",
			f.GetTitle(),
		)
	}

	return chapter, nil
}

// fetchPost retrieves and caches the post metadata (title + id) for the series
// in v.URL. The slug is required by the API, so a URL without /series/<slug>
// is an error instead of a silent fallback.
func (v *Vortexscans) fetchPost() (*vortexPost, error) {
	if v.post != nil {
		return v.post, nil
	}

	slug, err := v.seriesSlug()
	if err != nil {
		return nil, fmt.Errorf("vortexscans: %w", err)
	}

	endpoint := v.BaseUrl() + "/api/post?" + url.Values{"postSlug": {slug}}.Encode()
	body, err := http.GetText(http.RequestParams{
		URL:     endpoint,
		Referer: v.URL,
		Headers: map[string]string{"Accept": "application/json"},
	})
	if err != nil {
		return nil, err
	}

	var post vortexPost
	if err := json.Unmarshal([]byte(body), &post); err != nil {
		return nil, fmt.Errorf("vortexscans: could not decode the post from %s: %w", endpoint, err)
	}
	if post.Post.ID == 0 {
		return nil, fmt.Errorf("vortexscans: the post response from %s has no post id", endpoint)
	}

	v.post = &post
	v.postURL = endpoint

	return v.post, nil
}

// assertChapterBounds verifies the chapter array contains the firstChapter and
// lastChapter references the post advertises. totalChapterCount is not used:
// it has been measured out of sync with the array, so only the array plus its
// own bounds can prove the list was not truncated by pagination.
func assertChapterBounds(post *vortexPost, chapters []vortexChapter, endpoint string) error {
	have := make(map[string]bool, len(chapters))
	for _, c := range chapters {
		have[c.Slug] = true
	}

	for _, ref := range []*vortexChapterRef{post.FirstChapter, post.LastChapter} {
		if ref == nil || ref.Slug == "" || have[ref.Slug] {
			continue
		}
		return fmt.Errorf(
			"vortexscans: the chapter list from %s is incomplete: %s is missing from the %d chapters returned by the API",
			endpoint, ref.Slug, len(chapters),
		)
	}

	return nil
}

// vortexPost is the subset of GET /api/post?postSlug=<slug> used by the
// grabber. The live response carries ~130 post fields; only these are mapped.
type vortexPost struct {
	TotalChapterCount int               `json:"totalChapterCount"`
	FirstChapter      *vortexChapterRef `json:"firstChapter"`
	LastChapter       *vortexChapterRef `json:"lastChapter"`
	Post              struct {
		ID        int    `json:"id"`
		Slug      string `json:"slug"`
		PostTitle string `json:"postTitle"`
	} `json:"post"`
}

// vortexChapterRef is the number/slug pair /api/post uses for firstChapter and
// lastChapter
type vortexChapterRef struct {
	Number float64 `json:"number"`
	Slug   string  `json:"slug"`
}

// vortexChaptersResponse is GET /api/chapters?postId=<id>: post.chapters is
// the complete list (post.chapters from /api/post is always empty)
type vortexChaptersResponse struct {
	Post struct {
		Chapters []vortexChapter `json:"chapters"`
	} `json:"post"`
}

// vortexChapter is one entry of /api/chapters
type vortexChapter struct {
	ID     int     `json:"id"`
	Slug   string  `json:"slug"`
	Number float64 `json:"number"`
	Title  string  `json:"title"`
}

// VortexChapter is a chapter from the site JSON API: an AstroChapter (the
// reader page is still parsed by astroPlatform.FetchChapter, which needs the
// concrete *AstroChapter type) plus the API chapter id, which the DOM-based
// path never had and /api/chapter?chapterId= would need.
type VortexChapter struct {
	AstroChapter
	ID int
}
