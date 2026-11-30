// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

// maxRoliascanPages bounds the offset pagination of the chapters endpoint. The
// endpoint echoes has_more, so a server that keeps reporting has_more=true (or
// keeps returning the same page) must not trap the client in an endless request
// loop: the page count is bounded and reaching it is an explicit error rather
// than a silent truncation.
const maxRoliascanPages = 200

// Roliascan is a grabber for roliascan.com, a WordPress site (mangapeak
// theme) that loads both the chapters list and the chapter page images from
// its own JSON endpoints. The chapters endpoint is guarded by a client-side
// "anti-scraping" token that turns out to be reproducible: it's just
// md5(unixTimestamp + "mng_ch_" + currentUTCHourYYYYMMDDHH) truncated to 16
// hex chars, computed in roliascanToken(). The chapter-content endpoint and
// the resulting page images (served from a separate roliascan.org storage
// subdomain) need no token or cookies at all.
type Roliascan struct {
	*Grabber
	title   string
	mangaId string
}

func NewRoliascan(g *Grabber) *Roliascan {
	return &Roliascan{Grabber: g}
}

// RoliascanChapter represents a Roliascan Chapter
type RoliascanChapter struct {
	Chapter
	Id  string
	URL string
}

// ErrRoliascanNovelChapter is returned when the site hands out a text (novel)
// chapter, which this adapter cannot download as page images.
var ErrRoliascanNovelChapter = errors.New("novel chapter is not supported")

// RoliascanChapterNumberError reports a chapter list entry whose chapter
// number could not be parsed. It replaces the old silent "continue", which
// turned a malformed entry into a successful download with a missing chapter.
type RoliascanChapterNumberError struct {
	ChapterID string
	Value     string
	Err       error
}

func (e *RoliascanChapterNumberError) Error() string {
	return fmt.Sprintf("roliascan: cannot parse chapter number %q for chapter id %s: %v", e.Value, e.ChapterID, e.Err)
}

// Unwrap exposes the strconv error so callers can inspect the cause.
func (e *RoliascanChapterNumberError) Unwrap() error {
	return e.Err
}

// RoliascanNoImagesError reports a chapter-content response with an empty
// images array, which must never be packaged as a zero-page chapter.
type RoliascanNoImagesError struct {
	ChapterID string
	URL       string
}

func (e *RoliascanNoImagesError) Error() string {
	return fmt.Sprintf("no page images found for chapter %s (%s)", e.ChapterID, e.URL)
}

// Test returns true if the URL is a roliascan.com URL
func (m *Roliascan) Test() (bool, error) {
	re := regexp.MustCompile(`roliascan\.com`)
	return re.MatchString(m.URL), nil
}

// FetchTitle fetches and returns the manga title
func (m *Roliascan) FetchTitle() (string, error) {
	if m.title == "" {
		if err := m.fetchSeriesPage(); err != nil {
			return "", err
		}
	}

	return m.title, nil
}

// FetchChapters returns the chapters of the manga
func (m *Roliascan) FetchChapters() (Filterables, []error) {
	if m.mangaId == "" {
		if err := m.fetchSeriesPage(); err != nil {
			return nil, []error{err}
		}
	}

	language := m.Settings.Language
	if language == "" {
		language = "en"
	}

	var chapters Filterables
	var errs []error
	seen := make(map[float64]struct{})
	offset := 0
	const limit = 500
	page := 0
	previousBody := ""

	for {
		requestOffset := offset
		if page >= maxRoliascanPages {
			return nil, []error{fmt.Errorf(
				"roliascan: chapter pagination exceeded %d pages (chapter id %s, offset %d): the server keeps reporting has_more",
				maxRoliascanPages, m.mangaId, requestOffset,
			)}
		}
		page++

		token, ts := roliascanToken()
		uri := fmt.Sprintf(
			"%s/auth/manga-chapters?manga_id=%s&offset=%d&limit=%d&order=DESC&_t=%s&_ts=%d",
			m.BaseUrl(), m.mangaId, offset, limit, token, ts,
		)
		body, err := http.GetText(http.RequestParams{
			URL:     uri,
			Referer: m.URL,
		})
		if err != nil {
			return nil, []error{err}
		}

		feed := roliascanChaptersFeed{}
		if err = json.Unmarshal([]byte(body), &feed); err != nil {
			return nil, []error{err}
		}
		if !feed.Success {
			return nil, []error{fmt.Errorf("roliascan: failed to fetch chapters for manga id %s", m.mangaId)}
		}

		// A server that ignores offset can replay the exact same page forever
		// while has_more stays true. The declared total (if any) and the hard
		// page bound are backstops, but an identical page is immediate proof
		// that pagination is not progressing.
		if page > 1 && feed.HasMore && body == previousBody {
			return nil, []error{fmt.Errorf(
				"roliascan: chapter pagination did not advance at offset %d (chapter id %s): server returned the same page again",
				requestOffset, m.mangaId,
			)}
		}
		previousBody = body

		for _, c := range feed.Chapters {
			if c.Language != "" && c.Language != language {
				continue
			}

			// A novel chapter has no page images. Fail at listing time with an
			// explicit error instead of making the user pick chapters only to
			// hit the old generic "unsupported chapter type" during download.
			if c.ChapterType == "text" {
				return nil, []error{fmt.Errorf("%w (chapter id %s)", ErrRoliascanNovelChapter, c.Id)}
			}

			num, err := strconv.ParseFloat(c.Chapter, 64)
			if err != nil {
				errs = append(errs, &RoliascanChapterNumberError{
					ChapterID: c.Id,
					Value:     c.Chapter,
					Err:       err,
				})
				continue
			}

			// The endpoint lists newest first; the same chapter number can be
			// uploaded by several groups. Keep the first (newest) occurrence.
			if _, ok := seen[num]; ok {
				continue
			}
			seen[num] = struct{}{}

			chapters = append(chapters, &RoliascanChapter{
				Chapter{
					Number:   num,
					Title:    roliascanChapterTitle(num, c.Title),
					Language: c.Language,
				},
				c.Id,
				c.URL,
			})
		}

		pageSize := len(feed.Chapters)
		if pageSize == 0 {
			// An empty page that also clears has_more is the normal end of a
			// paginated feed (the server caps at 500 rows and then answers
			// empty). Only an empty page that still claims has_more is a
			// contract violation worth failing on.
			if !feed.HasMore {
				break
			}
			return nil, []error{fmt.Errorf(
				"roliascan: chapter pagination returned 0 chapters at offset %d (chapter id %s) while still reporting has_more",
				requestOffset, m.mangaId,
			)}
		}

		offset = requestOffset + pageSize
		if !feed.HasMore {
			break
		}
		// A satisfied declared total wins over a stale has_more flag: every
		// advertised chapter has already been returned, so there is nothing
		// left to page through.
		if feed.Total > 0 && offset >= feed.Total {
			break
		}
	}

	// Never turn malformed chapter entries into a "successful" download that
	// silently lacks the affected chapters.
	if len(errs) > 0 {
		return nil, errs
	}

	return chapters, nil
}

// roliascanChapterTitle normalizes the site's chapter titles. The site returns
// literal placeholders ("N/A" in most bulk-imported series, also "-", "—" and
// "–") when a chapter has no name; those must become "Chapter <n>" instead of
// leaking into filenames (where "N/A" turns into "N_A"). Real titles keep the
// "Chapter <n>: <title>" shape.
func roliascanChapterTitle(number float64, raw string) string {
	numberStr := strconv.FormatFloat(number, 'f', -1, 64)
	title := strings.TrimSpace(raw)

	switch strings.ToLower(title) {
	case "", "n/a", "-", "—", "–":
		return "Chapter " + numberStr
	default:
		return "Chapter " + numberStr + ": " + title
	}
}

// FetchChapter fetches a chapter and its pages
func (m *Roliascan) FetchChapter(f Filterable) (*Chapter, error) {
	rchap := f.(*RoliascanChapter)

	uri := fmt.Sprintf("%s/auth/chapter-content?chapter_id=%s", m.BaseUrl(), rchap.Id)
	body, err := http.GetText(http.RequestParams{
		URL:     uri,
		Referer: m.URL,
	})
	if err != nil {
		return nil, err
	}

	feed := roliascanChapterContentFeed{}
	if err = json.Unmarshal([]byte(body), &feed); err != nil {
		return nil, err
	}
	if !feed.Success {
		return nil, fmt.Errorf("roliascan: failed to fetch chapter content for chapter id %s", rchap.Id)
	}
	if feed.ChapterType == "text" {
		return nil, fmt.Errorf("%w (chapter id %s)", ErrRoliascanNovelChapter, rchap.Id)
	}
	if feed.ChapterType != "" && feed.ChapterType != "media" {
		return nil, fmt.Errorf("roliascan: unsupported chapter type %q for chapter id %s", feed.ChapterType, rchap.Id)
	}
	if len(feed.Images) == 0 {
		pageURL := rchap.URL
		if pageURL == "" {
			pageURL = uri
		}
		return nil, &RoliascanNoImagesError{ChapterID: rchap.Id, URL: pageURL}
	}

	chapter := &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		Language:   rchap.Language,
		PagesCount: int64(len(feed.Images)),
	}
	for i, img := range feed.Images {
		chapter.Pages = append(chapter.Pages, Page{
			Number: int64(i + 1),
			URL:    img,
		})
	}

	return chapter, nil
}

// fetchSeriesPage fetches the series page and caches the title and manga id,
// which is needed to query the chapters endpoint
func (m *Roliascan) fetchSeriesPage() error {
	body, err := http.Get(http.RequestParams{
		URL: m.URL,
	})
	if err != nil {
		return err
	}
	defer body.Close()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return err
	}

	m.title = sanitizeTitle(doc.Find("h1").First().Text())
	m.mangaId, _ = doc.Find("body").Attr("data-manga-id")
	if m.mangaId == "" {
		return fmt.Errorf("roliascan: could not find manga id in %s", m.URL)
	}

	return nil
}

// roliascanToken generates the "anti-scraping" token expected by the
// /auth/manga-chapters endpoint, mirroring the site's own generateToken() JS
// function: md5(unixTimestamp + "mng_ch_" + currentUTCHourYYYYMMDDHH),
// truncated to its first 16 hex characters
func roliascanToken() (token string, timestamp int64) {
	now := time.Now()
	timestamp = now.Unix()
	hour := now.UTC().Format("2006010215")
	secret := "mng_ch_" + hour
	sum := md5.Sum([]byte(strconv.FormatInt(timestamp, 10) + secret))
	token = hex.EncodeToString(sum[:])[:16]

	return
}

// roliascanChaptersFeed is the JSON feed for the chapters list
type roliascanChaptersFeed struct {
	Success  bool `json:"success"`
	HasMore  bool `json:"has_more"`
	Total    int  `json:"total"`
	Chapters []struct {
		Id          string `json:"id"`
		Chapter     string `json:"chapter"`
		Title       string `json:"title"`
		Language    string `json:"language"`
		ChapterType string `json:"chapter_type"`
		URL         string `json:"url"`
	} `json:"chapters"`
}

// roliascanChapterContentFeed is the JSON feed for a chapter's page images
type roliascanChapterContentFeed struct {
	Success     bool     `json:"success"`
	ChapterType string   `json:"chapter_type"`
	Images      []string `json:"images"`
}
