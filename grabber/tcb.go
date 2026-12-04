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
	"github.com/fatih/color"
)

// Tcb is a grabber for Madara-based wordpress sites (i.e. lhtranslation.net)
type Tcb struct {
	*Grabber
	chaps      *goquery.Selection
	title      string
	chapterAPI string
}

func NewTcb(g *Grabber) *Tcb {
	return &Tcb{Grabber: g}
}

// TcbChapter is a chapter for TCBScans
type TcbChapter struct {
	Chapter
	URL string
}

// Test returns true if the URL is a compatible TCBScans URL
func (t *Tcb) Test() (bool, error) {
	// The series slug is a single path segment; the trailing slash is optional
	// because some Madara hosts serve /manga/<slug> and 308-redirect to the
	// slash-less form (zazamanga.com). Adding the optional slash and stopping
	// the segment at a separator keeps a reader URL like
	// /manga/<slug>/chapter-1/ from being read as a series called "chapter-1".
	re := regexp.MustCompile(`manga/([^/?#]+)/?$`)
	if !re.MatchString(t.URL) {
		return false, nil
	}

	mid := re.FindStringSubmatch(t.URL)[1]
	uri, _ := url.JoinPath(t.BaseUrl(), "manga", mid, "ajax", "chapters")

	// Madara publishes the same chapter list twice: through the admin-ajax
	// endpoint (one small POST, only the chapter rows) and inside the series
	// page itself. Ask ajax first, but do not treat a failure as "not a Madara
	// site": plenty of installs have the endpoint 404, reject the POST or
	// answer with an empty list while the series page still lists every
	// chapter in li.wp-manga-chapter (astramanga.org, 108read.com, ...). Those
	// sites used to fall through to PlainHTML, which then reported "no
	// chapters found" for a page that plainly shows them.
	ajaxErr := error(nil)
	if rbody, err := http.Post(http.RequestParams{
		URL:     uri,
		Referer: t.BaseUrl(),
	}); err != nil {
		ajaxErr = err
	} else {
		body, err := goquery.NewDocumentFromReader(rbody)
		if err != nil {
			ajaxErr = err
		} else {
			// Scope to actual chapter rows: some Madara themes (e.g.
			// gdscans.com) group chapters under "Volume N" <li> wrappers, and
			// a bare "li" match would pick up those volume headers (and their
			// empty list-wrapper <li>) as bogus duplicate chapters alongside
			// the real ones.
			t.chaps = body.Find("li.wp-manga-chapter, div.wp-manga-chapter")
			if t.chaps.Length() > 0 {
				return true, nil
			}
		}
	}

	// Fallback: the series page's own chapter list.
	rbody, err := http.Get(http.RequestParams{
		URL:     t.URL,
		Referer: t.BaseUrl(),
	})
	if err != nil {
		if ajaxErr != nil {
			return false, fmt.Errorf("ajax chapters: %w; series page: %w", ajaxErr, err)
		}
		return false, err
	}
	defer rbody.Close()
	body, err := goquery.NewDocumentFromReader(rbody)
	if err != nil {
		return false, err
	}
	t.chaps = body.Find("li.wp-manga-chapter, div.wp-manga-chapter")
	if t.chaps.Length() > 0 {
		return true, nil
	}
	t.chapterAPI = tcbChapterAPI(body)
	return t.chapterAPI != "", nil
}

// GetTitle fetches and returns the manga title
func (t *Tcb) FetchTitle() (string, error) {
	if t.title != "" {
		return t.title, nil
	}

	rbody, err := http.Get(http.RequestParams{
		URL: t.URL,
	})
	if err != nil {
		return "", err
	}
	defer rbody.Close()
	body, err := goquery.NewDocumentFromReader(rbody)
	if err != nil {
		return "", err
	}

	t.title = strings.TrimSpace(body.Find("h1").Text())

	return t.title, nil
}

// FetchChapters returns a slice of chapters
func (t Tcb) FetchChapters() (chapters Filterables, errs []error) {
	if t.chapterAPI != "" {
		chapters, err := t.fetchAPIChapters()
		if err != nil {
			return nil, []error{err}
		}
		return chapters, nil
	}
	t.chaps.Each(func(i int, s *goquery.Selection) {
		// fetch title (usually "Chapter N"). Themes wrap the label in a nested
		// element next to a thumbnail (e.g. <a><div><img></div><div>Capítulo
		// 66</div></a>), and stripping every child used to erase the label,
		// leaving an empty string for strconv. Keep the unstripped text as a
		// fallback instead of failing the whole series over one row.
		link := s.Find("a")
		href := resolveTcbChapterURL(t.BaseUrl(), link.AttrOr("href", ""))
		full := strings.Join(strings.Fields(link.Text()), " ")
		if len(link.Children().Nodes) > 0 {
			link.Children().Remove()
		}
		title := strings.Join(strings.Fields(link.Text()), " ")
		re := regexp.MustCompile(`(\d+\.?\d*)`)
		if re.FindString(title) == "" {
			title = full
		}
		ns := re.FindString(title)
		if ns == "" && href != "" {
			// last resort: the number usually lives in the reader URL
			if segs := strings.Split(strings.TrimRight(href, "/"), "/"); len(segs) > 0 {
				ns = re.FindString(segs[len(segs)-1])
			}
		}
		num, err := strconv.ParseFloat(ns, 64)
		switch {
		case err == nil:
		case href == "":
			// without a URL the row cannot be downloaded at all
			errs = append(errs, err)
		default:
			// A row we cannot number is still readable: keep it as chapter 0
			// rather than discarding every other chapter of the series.
			num = 0
		}
		chapter := &TcbChapter{
			Chapter{
				Title:  title,
				Number: num,
			},
			href,
		}

		chapters = append(chapters, chapter)
	})

	return
}

var tcbChapterAPIRe = regexp.MustCompile(`\bwindow\.getChaptersUrl\s*=\s*['"]([^'"]+)['"]`)

func tcbChapterAPI(doc *goquery.Document) string {
	if doc.Find(".single-wp-manga, .wp-manga-template-default, [id^='wp-manga-'], [class~='wp-manga']").Length() == 0 &&
		!strings.Contains(doc.Find("meta[name='generator']").AttrOr("content", ""), "Powered by Madara") {
		return ""
	}
	var endpoint string
	doc.Find("script").EachWithBreak(func(_ int, script *goquery.Selection) bool {
		if match := tcbChapterAPIRe.FindStringSubmatch(script.Text()); match != nil {
			endpoint = match[1]
			return false
		}
		return true
	})
	return endpoint
}

func (t Tcb) fetchAPIChapters() (Filterables, error) {
	api, err := url.Parse(resolveTcbChapterURL(t.URL, t.chapterAPI))
	if err != nil || api.Host == "" || (api.Scheme != "https" && api.Scheme != "http") {
		return nil, fmt.Errorf("invalid Madara chapter endpoint")
	}
	series, err := url.Parse(t.URL)
	if err != nil {
		return nil, err
	}
	seriesPath := strings.TrimRight(series.Path, "/")
	if strings.TrimPrefix(series.Hostname(), "www.") == "diamondfansub.com" &&
		strings.TrimPrefix(api.Hostname(), "www.") == "zinmanga.art" {
		series.Scheme, series.Host = api.Scheme, api.Host
	}
	series.RawQuery, series.Fragment = "", ""
	query := api.Query()
	var chapters Filterables
	seen := make(map[string]bool)
	lastPage, total := 1, 0
	for page := 1; page <= lastPage; page++ {
		query.Set("page", strconv.Itoa(page))
		api.RawQuery = query.Encode()
		body, err := http.GetText(http.RequestParams{
			URL:     api.String(),
			Referer: t.URL,
			Headers: map[string]string{"X-Requested-With": "XMLHttpRequest"},
		})
		if err != nil {
			return nil, fmt.Errorf("Madara chapter list page %d: %w", page, err)
		}
		var response struct {
			Success bool `json:"success"`
			Data    struct {
				Chapters []struct {
					Number json.RawMessage `json:"chapter_num"`
					Title  string          `json:"chapter_name"`
					Slug   string          `json:"chapter_slug"`
				} `json:"chapters"`
				CurrentPage int `json:"current_page"`
				LastPage    int `json:"last_page"`
				Total       int `json:"total"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(body), &response); err != nil {
			return nil, fmt.Errorf("Madara chapter list page %d: %w", page, err)
		}
		data := response.Data
		if page == 1 {
			lastPage, total = data.LastPage, data.Total
		}
		expectedRows := 10
		if page == lastPage && total > 0 {
			expectedRows = total - len(chapters)
		}
		if !response.Success || lastPage < 1 || lastPage > 10000 || data.LastPage != lastPage ||
			(data.CurrentPage != 0 && data.CurrentPage != page) || data.Total != total ||
			len(data.Chapters) == 0 || len(data.Chapters) > 10 ||
			((page < lastPage || total > 0) && len(data.Chapters) != expectedRows) {
			return nil, fmt.Errorf("Madara chapter list has inconsistent pagination at page %d", page)
		}
		for _, row := range data.Chapters {
			number := string(row.Number)
			if len(number) > 0 && number[0] == '"' {
				if err := json.Unmarshal(row.Number, &number); err != nil {
					return nil, fmt.Errorf("Madara chapter list page %d: %w", page, err)
				}
			}
			value, err := strconv.ParseFloat(number, 64)
			if err != nil || row.Slug == "" || row.Slug == "." || row.Slug == ".." || strings.ContainsAny(row.Slug, "/\\?#") || seen[row.Slug] {
				return nil, fmt.Errorf("Madara chapter list page %d contains an invalid or repeated chapter", page)
			}
			seen[row.Slug] = true
			series.Path, series.RawPath = seriesPath+"/"+row.Slug+"/", ""
			title := strings.TrimSpace(row.Title)
			if title == "" {
				title = "Chapter " + number
			}
			chapters = append(chapters, &TcbChapter{Chapter: Chapter{Title: title, Number: value}, URL: series.String()})
		}
	}
	return chapters, nil
}

// FetchChapter fetches a chapter and its pages
func (t Tcb) FetchChapter(f Filterable) (*Chapter, error) {
	tchap := f.(*TcbChapter)

	// Get first page to find all page URLs
	rbody, err := http.Get(http.RequestParams{
		URL: tchap.URL,
	})
	if err != nil {
		return nil, err
	}
	defer rbody.Close()
	body, err := goquery.NewDocumentFromReader(rbody)
	if err != nil {
		return nil, err
	}

	// Mangarama (the manhva-r2-reader plugin) deliberately keeps the native
	// Madara page images out of the DOM: it ships them through a token-gated
	// REST endpoint declared in window.MANHVA_READER_CONFIG. The only <img>
	// elements left inside div.reading-content are theme navigation arrows
	// (cursorLeft.png / cursorRight.png), so the generic Madara selector below
	// finds zero real pages. When the reader config is present it is
	// authoritative; fall back to the DOM path if the API call fails.
	if cfg, ok := manhvaReaderConfigFromDoc(body); ok {
		apiPages, apiErr := t.manhvaReaderPages(cfg, tchap.URL)
		if apiErr != nil {
			color.Yellow("manhva reader: %s", apiErr.Error())
		} else {
			return &Chapter{
				Title:      f.GetTitle(),
				Number:     f.GetNumber(),
				PagesCount: int64(len(apiPages)),
				Language:   "en",
				Pages:      apiPages,
			}, nil
		}
	}

	// Get all page URLs from the single-pager select. The pager element itself
	// matters: a multi-page chapter whose <option> list failed to parse must not
	// fall back to a single URL, because that silently turns a 20-page chapter
	// into a one-page archive with lostPages == 0 (found by the MVP-2 audit).
	pager := body.Find("#single-pager")
	pageURLs := []string{}
	pager.Find("option").Each(func(i int, s *goquery.Selection) {
		if url := s.AttrOr("data-redirect", ""); url != "" {
			pageURLs = append(pageURLs, url)
		}
	})

	if len(pageURLs) == 0 {
		if pager.Length() > 0 {
			return nil, fmt.Errorf(
				"chapter %q: the reader has a page selector but no page URL could be parsed; refusing to archive it as a single page",
				f.GetTitle(),
			)
		}
		// No selector at all: this is a genuinely single-page chapter.
		pageURLs = append(pageURLs, tchap.URL)
	}

	pages := []Page{}
	// Pages the reader listed but we could not read. Every one of them is a page
	// the archive will be missing, and the downloader cannot see the loss once
	// this function returns a smaller PagesCount: it would archive a truncated
	// chapter and report success (P25.1 residual, found by the MVP2 integrity
	// review). Report the loss instead and let the run fail loudly.
	lostPages := 0
	// Visit each page URL to get its image
	for pageNum, pageURL := range pageURLs {
		// Fetch page content
		rbody, err := http.Get(http.RequestParams{
			URL:     pageURL,
			Referer: t.BaseUrl(),
		})
		if err != nil {
			color.Yellow("error fetching page %d: %s", pageNum+1, err.Error())
			lostPages++
			continue
		}

		pageDoc, err := goquery.NewDocumentFromReader(rbody)
		rbody.Close()
		if err != nil {
			color.Yellow("error parsing page %d: %s", pageNum+1, err.Error())
			lostPages++
			continue
		}

		// Collect all images in this page
		found := 0
		pageDoc.Find("div.reading-content img").Each(func(i int, s *goquery.Selection) {
			u := strings.TrimSpace(s.AttrOr("data-src", s.AttrOr("src", "")))
			if u == "" {
				color.Yellow("page %d of %s has an image with no URL to fetch from", pageNum+1, f.GetTitle())
				return
			}
			if !strings.HasPrefix(u, "http") {
				u = t.BaseUrl() + u
			}
			found++
			pages = append(pages, Page{
				Number: int64(pageNum + 1),
				URL:    u,
			})
		})
		if found == 0 {
			// A reader page that holds no image is missing content, not a short
			// chapter: counting it as zero pages would archive the gap silently.
			color.Yellow("page %d of %s lists no image", pageNum+1, f.GetTitle())
			lostPages++
		}
	}

	if lostPages > 0 {
		return nil, fmt.Errorf(
			"chapter %q: %d of %d reader page(s) could not be read; refusing to archive a chapter with missing pages",
			f.GetTitle(), lostPages, len(pageURLs),
		)
	}

	chapter := &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		PagesCount: int64(len(pages)), // every reader page was read; see lostPages above
		Language:   "en",
		Pages:      pages,
	}

	return chapter, nil
}

// resolveTcbChapterURL turns the href found on a chapter row into an absolute
// URL. Madara themes are inconsistent here: some emit absolute links, others
// (manga1st.online among them) emit site-relative ones, and passing those
// through untouched made the downloader fail with
// `blocked URL scheme "": only http and https are allowed` for every chapter of
// an otherwise perfectly readable series.
func resolveTcbChapterURL(base, href string) string {
	href = strings.TrimSpace(href)
	if href == "" {
		return ""
	}
	ref, err := url.Parse(href)
	if err != nil {
		return href
	}
	parsedBase, err := url.Parse(strings.TrimSpace(base))
	if err != nil || parsedBase.Scheme == "" {
		return href
	}
	return parsedBase.ResolveReference(ref).String()
}

// manhvaReaderConfigMarker starts the inline reader configuration the
// manhva-r2-reader WordPress plugin (mangarama.com.ua) prints in every chapter
// page. The native Madara page image markup is intentionally not exposed to
// the browser; the real image list is returned by the REST endpoint named in
// this object.
const manhvaReaderConfigMarker = "window.MANHVA_READER_CONFIG"

// manhvaReaderConfig is the subset of window.MANHVA_READER_CONFIG this adapter
// needs. Endpoint, PostID, ChapterSlug and Token are required (a page that
// carries only some of them is not a reader page and must keep using the
// Madara DOM path); RestNonce is optional and only sent when present, because
// some chapters ship without a nonce.
type manhvaReaderConfig struct {
	Endpoint    string `json:"endpoint"`
	PostID      int64  `json:"postId"`
	ChapterSlug string `json:"chapterSlug"`
	Token       string `json:"token"`
	RestNonce   string `json:"restNonce"`
}

// manhvaReaderConfigFromDoc finds the inline reader config among the page's
// <script> elements and decodes it. The config contains nested objects (the
// scanlation team block), so the JSON object is delimited by brace counting
// rather than by a non-greedy regexp.
func manhvaReaderConfigFromDoc(doc *goquery.Document) (manhvaReaderConfig, bool) {
	var cfg manhvaReaderConfig
	found := false
	doc.Find("script").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		js := s.Text()
		idx := strings.Index(js, manhvaReaderConfigMarker)
		if idx < 0 {
			return true
		}
		raw, ok := tcbJSONObject(js[idx+len(manhvaReaderConfigMarker):])
		if !ok {
			return true
		}
		if json.Unmarshal([]byte(raw), &cfg) != nil {
			return true
		}
		found = true
		return false
	})
	if !found || cfg.Endpoint == "" || cfg.PostID == 0 || cfg.ChapterSlug == "" || cfg.Token == "" {
		return manhvaReaderConfig{}, false
	}
	return cfg, true
}

// tcbJSONObject returns the first {...} object in s, honouring quoted strings
// and backslash escapes so a nested object or a brace inside a URL does not
// end the scan early.
func tcbJSONObject(s string) (string, bool) {
	start := strings.IndexByte(s, '{')
	if start < 0 {
		return "", false
	}
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(s); i++ {
		c := s[i]
		if inString {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1], true
			}
		}
	}
	return "", false
}

// scrubSecret removes secret from s, in both its raw and query-escaped form.
// http.HTTPStatusError prints the whole request URL, so an error wrapped around
// a token-gated request would otherwise leak that token into the console.
func scrubSecret(s, secret string) string {
	if secret == "" {
		return s
	}
	s = strings.ReplaceAll(s, secret, "REDACTED")
	return strings.ReplaceAll(s, url.QueryEscape(secret), "REDACTED")
}

// manhvaReaderPages asks the reader endpoint for the chapter's real page
// list. The token is short-lived and tied to the chapter page, so the page is
// parsed and this call is made in the same fetch; a stale token simply falls
// back to the DOM path. The token is never included in error messages.
func (t Tcb) manhvaReaderPages(cfg manhvaReaderConfig, pageURL string) ([]Page, error) {
	endpoint := resolveTcbChapterURL(pageURL, cfg.Endpoint)
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("manhva reader: invalid endpoint %q", cfg.Endpoint)
	}
	q := u.Query()
	q.Set("post", strconv.FormatInt(cfg.PostID, 10))
	q.Set("chapter", cfg.ChapterSlug)
	q.Set("token", cfg.Token)
	u.RawQuery = q.Encode()

	headers := map[string]string{"Accept": "application/json"}
	if cfg.RestNonce != "" {
		headers["X-WP-Nonce"] = cfg.RestNonce
	}
	text, err := http.GetText(http.RequestParams{
		URL:     u.String(),
		Referer: pageURL,
		Headers: headers,
	})
	if err != nil {
		// The http status error prints the full request URL, which carries the
		// chapter token in its query string. Scrub it before the error can
		// reach a log line: the token is a credential for this one call, not
		// diagnostic detail.
		return nil, fmt.Errorf("manhva reader: %s", scrubSecret(err.Error(), cfg.Token))
	}

	var payload struct {
		Pages      []string `json:"pages"`
		Pagination struct {
			TotalPages int `json:"total_pages"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		return nil, fmt.Errorf("manhva reader: %s returned invalid JSON: %w", u.Host+u.Path, err)
	}

	pages := make([]Page, 0, len(payload.Pages))
	for _, raw := range payload.Pages {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		resolved := resolveTcbChapterURL(pageURL, raw)
		parsed, err := url.Parse(resolved)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			continue
		}
		pages = append(pages, Page{
			Number: int64(len(pages) + 1),
			URL:    resolved,
		})
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("manhva reader: no page URLs for chapter %q", cfg.ChapterSlug)
	}
	// The endpoint states how many pages the chapter has. Comparing against the
	// list it returned is the only independent check available here: without it a
	// truncated response is self-consistent and the archive passes every gate
	// (MVP-2 audit finding).
	if payload.Pagination.TotalPages > 0 && payload.Pagination.TotalPages != len(pages) {
		return nil, fmt.Errorf(
			"manhva reader: chapter %q declares %d page(s) but returned %d; refusing to archive a truncated chapter",
			cfg.ChapterSlug, payload.Pagination.TotalPages, len(pages),
		)
	}
	return pages, nil
}
