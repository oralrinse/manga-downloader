// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

const (
	inmangaBaseURL = "https://inmanga.com"
	inmangaCDNBase = "https://cdn1.intomanga.com"
)

// inmangaUUIDRe matches the canonical 8-4-4-4-12 hexadecimal UUID form InManga
// uses for manga, chapter and page identifiers. It is anchored on purpose: a
// lookalike host or a non-UUID path segment must not pass for a series URL, and
// a page option that is not a UUID would build a broken CDN URL.
var inmangaUUIDRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// inmangaError is a diagnosable InManga failure. Endpoint names the request (or
// the InManga URL path) and Detail carries the HTTP status plus what was wrong
// with the payload; Err is the underlying cause, kept for errors.Is/errors.As.
type inmangaError struct {
	Endpoint string
	Detail   string
	Err      error
}

func (e *inmangaError) Error() string {
	var b strings.Builder
	b.WriteString("inmanga: ")
	if e.Endpoint != "" {
		b.WriteString(e.Endpoint)
		b.WriteString(": ")
	}
	b.WriteString(e.Detail)
	if e.Err != nil {
		b.WriteString(": ")
		b.WriteString(e.Err.Error())
	}
	return b.String()
}

func (e *inmangaError) Unwrap() error { return e.Err }

// Inmanga is a grabber for inmanga.com
type Inmanga struct {
	*Grabber
	title string
	// baseURL and cdnBase override the production hosts. Empty means the
	// constants above; tests point them at an httptest server.
	baseURL string
	cdnBase string
}

func NewInmanga(g *Grabber) *Inmanga {
	return &Inmanga{Grabber: g}
}

// InmangaChapter is a chapter representation from InManga
type InmangaChapter struct {
	Chapter
	Id string
}

// apiBase returns the InManga site base URL without a trailing slash.
func (i *Inmanga) apiBase() string {
	if base := strings.TrimRight(strings.TrimSpace(i.baseURL), "/"); base != "" {
		return base
	}
	return inmangaBaseURL
}

// cdnBaseURL returns the image CDN base URL without a trailing slash.
func (i *Inmanga) cdnBaseURL() string {
	if base := strings.TrimRight(strings.TrimSpace(i.cdnBase), "/"); base != "" {
		return base
	}
	return inmangaCDNBase
}

// Test checks if the site is InManga. It only inspects i.URL, so it performs no
// network I/O. Accepted form: http(s)://inmanga.com/ver/manga/<slug>/<uuid>
// (www. allowed, trailing slash allowed); the chapter reader URL, bare roots,
// lookalike hosts and non-UUID identifiers are rejected.
func (i *Inmanga) Test() (bool, error) {
	u, err := url.Parse(strings.TrimSpace(i.URL))
	if err != nil {
		return false, nil
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return false, nil
	}
	switch strings.ToLower(u.Hostname()) {
	case "inmanga.com", "www.inmanga.com":
	default:
		return false, nil
	}

	// A series URL is exactly /ver/manga/<slug>/<uuid>. The chapter reader
	// appends two more segments and must not be mistaken for a series.
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "ver" || parts[1] != "manga" || parts[2] == "" {
		return false, nil
	}
	return inmangaUUIDRe.MatchString(parts[3]), nil
}

// FetchTitle fetches the manga title
func (i *Inmanga) FetchTitle() (string, error) {
	if i.title != "" {
		return i.title, nil
	}

	body, err := http.Get(http.RequestParams{
		URL: i.URL,
	})
	if err != nil {
		return "", err
	}
	defer body.Close()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return "", &inmangaError{Endpoint: i.URL, Detail: "malformed HTML", Err: err}
	}

	i.title = strings.TrimSpace(doc.Find("h1").First().Text())
	if i.title == "" {
		return "", &inmangaError{Endpoint: i.URL, Detail: "HTTP 200 but no h1 title found"}
	}

	return i.title, nil
}

// FetchChapters returns the chapters of the manga, oldest first. The feed is
// double-encoded: the outer object holds the real payload as an escaped JSON
// string in "data".
func (i *Inmanga) FetchChapters() (Filterables, []error) {
	mid := strings.ToLower(getUuid(i.URL))
	if mid == "" {
		return nil, []error{fmt.Errorf("inmanga: no manga UUID found in URL %q", i.URL)}
	}

	endpoint := i.apiBase() + "/chapter/getall?mangaIdentification=" + mid
	body, err := http.GetText(http.RequestParams{
		URL: endpoint,
	})
	if err != nil {
		return nil, []error{fmt.Errorf("inmanga: GET %s: %w", endpoint, err)}
	}

	feed, err := decodeInmangaChapterFeed([]byte(body))
	if err != nil {
		return nil, []error{err}
	}

	chapters := make(Filterables, 0, len(feed.Result))
	for _, c := range feed.Result {
		chapters = append(chapters, newInmangaChapter(c))
	}
	chapters.SortByNumber()

	return chapters, nil
}

// decodeInmangaChapterFeed decodes the double-encoded /chapter/getall payload.
// An unsuccessful or empty feed is an error: silently returning zero chapters
// would report the series as complete with nothing downloaded.
func decodeInmangaChapterFeed(body []byte) (inmangaChapterFeed, error) {
	const endpoint = "GET /chapter/getall"

	var outer struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(body, &outer); err != nil {
		return inmangaChapterFeed{}, &inmangaError{
			Endpoint: endpoint,
			Detail:   "HTTP 200: malformed outer response",
			Err:      err,
		}
	}
	if strings.TrimSpace(outer.Data) == "" {
		return inmangaChapterFeed{}, &inmangaError{
			Endpoint: endpoint,
			Detail:   "HTTP 200: outer response has no data",
		}
	}

	feed := inmangaChapterFeed{}
	if err := json.Unmarshal([]byte(outer.Data), &feed); err != nil {
		return inmangaChapterFeed{}, &inmangaError{
			Endpoint: endpoint,
			Detail:   "HTTP 200: malformed inner feed",
			Err:      err,
		}
	}
	if !feed.Success {
		return inmangaChapterFeed{}, &inmangaError{
			Endpoint: endpoint,
			Detail:   fmt.Sprintf("HTTP 200: feed reported success=false (message %q)", feed.Message),
		}
	}
	if len(feed.Result) == 0 {
		return inmangaChapterFeed{}, &inmangaError{
			Endpoint: endpoint,
			Detail:   "HTTP 200: feed returned no chapters",
		}
	}

	return feed, nil
}

// FetchChapter fetches the chapter with its pages
func (i *Inmanga) FetchChapter(chap Filterable) (*Chapter, error) {
	ichap, ok := chap.(*InmangaChapter)
	if !ok {
		return nil, fmt.Errorf("inmanga: expected *InmangaChapter, got %T", chap)
	}

	mid := strings.ToLower(getUuid(i.URL))
	if mid == "" {
		return nil, fmt.Errorf("inmanga: no manga UUID found in URL %q", i.URL)
	}
	cid := strings.ToLower(strings.TrimSpace(ichap.Id))
	if !inmangaUUIDRe.MatchString(cid) {
		return nil, fmt.Errorf("inmanga: chapter %q has invalid identification %q", ichap.GetTitle(), ichap.Id)
	}

	endpoint := i.apiBase() + "/chapter/chapterIndexControls?identification=" + cid
	body, err := http.Get(http.RequestParams{
		URL: endpoint,
	})
	if err != nil {
		return nil, fmt.Errorf("inmanga: GET %s: %w", endpoint, err)
	}
	defer body.Close()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, &inmangaError{Endpoint: endpoint, Detail: "HTTP 200: malformed HTML", Err: err}
	}

	options, err := parseInmangaPageList(doc)
	if err != nil {
		return nil, err
	}
	if len(options) == 0 {
		return nil, &inmangaError{
			Endpoint: endpoint,
			Detail:   fmt.Sprintf("HTTP 200: no page list for chapter %s", cid),
		}
	}

	chapter := &Chapter{
		Title:      chap.GetTitle(),
		Number:     chap.GetNumber(),
		PagesCount: int64(len(options)),
		// Inmanga only hosts spanish mangas
		Language: "es",
	}
	for _, opt := range options {
		chapter.Pages = append(chapter.Pages, Page{
			Number: opt.number,
			URL:    buildInmangaPageURL(i.cdnBaseURL(), mid, cid, opt.id),
		})
	}

	return chapter, nil
}

// inmangaPageOption is one page entry of the chapterIndexControls page list.
type inmangaPageOption struct {
	id     string
	number int64
}

// parseInmangaPageList reads the first select.PageListClass of a
// chapterIndexControls document. The select is rendered twice (top and bottom
// navigation); only the first copy is authoritative. Duplicate page ids are
// collapsed, keeping document order and the first number seen.
func parseInmangaPageList(doc *goquery.Document) ([]inmangaPageOption, error) {
	const endpoint = "GET /chapter/chapterIndexControls"

	options := make([]inmangaPageOption, 0, 32)
	seen := make(map[string]struct{})
	var parseErr error

	doc.Find("select.PageListClass").First().Find("option").EachWithBreak(func(idx int, s *goquery.Selection) bool {
		raw := strings.TrimSpace(s.AttrOr("value", ""))
		if raw == "" {
			return true
		}
		id := strings.ToLower(raw)
		if !inmangaUUIDRe.MatchString(id) {
			parseErr = &inmangaError{
				Endpoint: endpoint,
				Detail:   fmt.Sprintf("HTTP 200: page option %d has a non-UUID value %q", idx+1, raw),
			}
			return false
		}
		if _, ok := seen[id]; ok {
			return true
		}
		seen[id] = struct{}{}

		number, err := strconv.ParseInt(strings.TrimSpace(s.Text()), 10, 64)
		if err != nil || number < 1 {
			// The live page always renders "1".."N" as option text; fall back
			// to the 1-based position if a page ever omits it.
			number = int64(idx) + 1
		}
		options = append(options, inmangaPageOption{id: id, number: number})
		return true
	})
	if parseErr != nil {
		return nil, parseErr
	}

	return options, nil
}

// buildInmangaPageURL builds the CDN URL of a page. The CDN is case-sensitive:
// every identifier must be lower-cased or the request answers 404.
func buildInmangaPageURL(cdnBase, mid, cid, pageID string) string {
	if strings.TrimSpace(cdnBase) == "" {
		cdnBase = inmangaCDNBase
	}
	return strings.TrimRight(cdnBase, "/") +
		"/i/m/" + strings.ToLower(mid) +
		"/c/" + strings.ToLower(cid) +
		"/o/" + strings.ToLower(pageID) + ".jpg"
}

// newInmangaChapter creates an InMangaChapter from an InMangaChapterFeedResult
func newInmangaChapter(c inmangaChapterFeedResult) *InmangaChapter {
	title := strings.TrimSpace(c.FriendlyChapterNumber)
	if title != "" {
		title = "Capítulo " + title
	} else {
		title = fmt.Sprintf("Capítulo %04d", int64(c.Number))
	}

	return &InmangaChapter{
		Chapter: Chapter{
			Number:     c.Number,
			PagesCount: int64(c.PagesCount),
			Title:      title,
		},
		Id: c.Id,
	}
}

// inmangaChapterFeed is the inner JSON feed for the chapters list
type inmangaChapterFeed struct {
	Message string                     `json:"message"`
	Success bool                       `json:"success"`
	Result  []inmangaChapterFeedResult `json:"result"`
}

// inmangaChapterFeedResult is the JSON feed for a single chapter result
type inmangaChapterFeedResult struct {
	Id                    string  `json:"identification"`
	Number                float64 `json:"number"`
	PagesCount            float64 `json:"pagesCount"`
	FriendlyChapterNumber string  `json:"friendlyChapterNumber"`
}
