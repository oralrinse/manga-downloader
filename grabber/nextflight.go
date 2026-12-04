package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

var nextFlightDomains = []string{
	"mangamori.dev", "astramanga.org", "nexusscanlation.com", "revivalscans.com",
	"oremanga.net", "asuratoons.info", "rocksmanga.com", "nuviatoon.org",
	"punkrecordz.com", "monomanga.com.tr", "toongrab.com", "yaoiflix.fit",
	"silentquill.net", "kawaiimanga.org", "katamanga.com", "philiascans.org",
	"renascans.net", "toon-hub.com", "yurinekoz.com", "platinumlilyscan.com",
}

// NextFlight reads public Next.js series and readers on the listed domains.
type NextFlight struct {
	*Grabber
	title    string
	chapters Filterables
}

type nextFlightChapter struct {
	Chapter
	url       string
	host      string
	pageCount int
	locked    bool
}

func NewNextFlight(g *Grabber) *NextFlight {
	return &NextFlight{Grabber: g}
}

var errIncompleteNextFlightList = errors.New("Flight chapter list is incomplete")

func (n *NextFlight) Test() (bool, error) {
	series, err := url.Parse(n.URL)
	if err != nil {
		return false, err
	}
	host := strings.TrimPrefix(strings.ToLower(series.Hostname()), "www.")
	matched := false
	for _, domain := range nextFlightDomains {
		matched = matched || host == domain
	}
	if !matched {
		return false, nil
	}
	body, err := http.GetText(http.RequestParams{URL: n.URL})
	if err != nil {
		return false, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return false, err
	}
	if !strings.Contains(body, "self.__next_f.push(") && doc.Find("script#__NEXT_DATA__").Length() == 0 {
		return false, nil
	}
	entries, err := decodeFlightChapters(flightPagePayload(doc, body))
	if errors.Is(err, errNoFlightChapters) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	chapters, err := nextFlightChapterList(doc, series, host, entries)
	if err != nil {
		return false, err
	}
	n.chapters = chapters
	n.title = sanitizeTitle(strings.TrimSpace(doc.Find("h1").First().Text()))
	if n.title == "" {
		n.title = sanitizeTitle(doc.Find("meta[property='og:title']").First().AttrOr("content", ""))
	}
	return true, nil
}

func (n *NextFlight) FetchTitle() (string, error) {
	if n.title == "" {
		return "", errors.New("no series title found in the Next.js page")
	}
	return n.title, nil
}

func (n *NextFlight) FetchChapters() (Filterables, []error) {
	if len(n.chapters) == 0 {
		return nil, []error{errors.New("Flight lists no chapters with a usable URL and number")}
	}
	return n.chapters, nil
}

var flightReaderSuffix = regexp.MustCompile(`^(?:(?:chapter-|bolum-|episode-|capitulo-)?\d+(?:[.-]\d+)*|chapter/(?:capitulo-)?\d+(?:[.-]\d+)*)$`)

func nextFlightChapterList(doc *goquery.Document, series *url.URL, host string, entries []flightChapterEntry) (Filterables, error) {
	seriesPath := strings.TrimRight(series.Path, "/")
	asuraPrefix := "/chapter/" + path.Base(seriesPath) + "-chapter-"
	visible := make(map[float64]string)
	visiblePaths := make(map[string]float64)
	doc.Find("a[href]").Each(func(_ int, a *goquery.Selection) {
		link, err := series.Parse(a.AttrOr("href", ""))
		if err != nil || !strings.EqualFold(link.Hostname(), series.Hostname()) {
			return
		}
		linkPath := strings.TrimRight(link.Path, "/")
		suffix, scoped := strings.CutPrefix(linkPath, seriesPath+"/")
		if !scoped && host == "asuratoons.info" {
			suffix, scoped = strings.CutPrefix(linkPath, asuraPrefix)
		}
		if !scoped || !flightReaderSuffix.MatchString(suffix) {
			return
		}
		number := flightChapterNumber.FindString(strings.ReplaceAll(suffix, "-", "."))
		if value, err := strconv.ParseFloat(number, 64); err == nil {
			visible[value] = link.String()
			visiblePaths[linkPath] = value
		}
	})
	listed := make(map[float64]bool)
	chapters := make(Filterables, 0, len(entries))
	for i, entry := range entries {
		number, err := strconv.ParseFloat(flightChapterNumber.FindString(entry.Number), 64)
		if err != nil && entry.URL == "" {
			continue
		}
		if err == nil {
			listed[number] = true
		}
		href := entry.URL
		if href == "" {
			href = visible[number]
		}
		if href == "" {
			href = nextFlightReaderPath(host, seriesPath, entry)
		}
		readerURL := resolveTcbChapterURL(series.Scheme+"://"+series.Host+"/", href)
		if readerURL == "" {
			continue
		}
		title := sanitizeTitle(entry.Title)
		if title == "" {
			label := entry.Number
			if label == "" {
				label = entry.ID
			}
			title = strings.TrimSpace("Chapter " + label)
		}
		chapters = append(chapters, &nextFlightChapter{
			Chapter: Chapter{Title: title, Number: number, SortOrder: float64(i)},
			url:     readerURL, host: host, pageCount: entry.pageCount, locked: entry.locked,
		})
	}
	missing := 0
	for _, number := range visiblePaths {
		if !listed[number] {
			missing++
		}
	}
	if len(visiblePaths) > len(entries) || (missing >= 3 && missing*5 > len(visiblePaths)) {
		return nil, fmt.Errorf("%w: %d payload entries, %d visible chapter anchors, %d unmatched",
			errIncompleteNextFlightList, len(entries), len(visiblePaths), missing)
	}
	return chapters, nil
}

// These are reader shapes observed on the archived series/reader pairs.
// A host without a known route needs a payload URL, template or series link.
func nextFlightReaderPath(host, seriesPath string, entry flightChapterEntry) string {
	switch host {
	case "mangamori.dev":
		return seriesPath + "/" + url.PathEscape(entry.Number)
	case "asuratoons.info":
		if entry.slug != "" {
			return "/chapter/" + url.PathEscape(entry.slug)
		}
	case "monomanga.com.tr", "yaoiflix.fit", "toon-hub.com":
		if entry.slug != "" {
			return seriesPath + "/" + url.PathEscape(entry.slug)
		}
	case "silentquill.net":
		if entry.slug != "" {
			return "/" + url.PathEscape(entry.slug) + "/"
		}
	case "toongrab.com":
		return seriesPath + "/chapter-" + url.PathEscape(entry.Number)
	case "revivalscans.com":
		// The reader is not under /series/<slug>/: the payload carries only
		// id+number and the site serves /read/<series-slug>/<number>.
		if entry.Number != "" {
			return "/read/" + path.Base(seriesPath) + "/" + url.PathEscape(entry.Number)
		}
	case "punkrecordz.com":
		// The series page lives under /manga/<slug>/ but the reader drops the
		// /manga prefix; the payload's slug is the chapter number.
		if entry.slug != "" {
			return "/" + path.Base(seriesPath) + "/" + url.PathEscape(entry.slug)
		}
	case "yurinekoz.com":
		// Chapter slugs are c-prefixed (cbonus-58-f78ce), so the anchor scan
		// cannot derive the reader URL and the payload is the only source.
		if entry.slug != "" {
			return seriesPath + "/" + url.PathEscape(entry.slug)
		}
	}
	return ""
}

func (n *NextFlight) FetchChapter(chapter Filterable) (*Chapter, error) {
	entry := chapter.(*nextFlightChapter)
	if entry.locked {
		return nil, fmt.Errorf("chapter %q is marked as requiring access", entry.Title)
	}
	body, err := http.GetText(http.RequestParams{URL: entry.url, Referer: n.URL})
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	urls, err := nextFlightImages(flightPagePayload(doc, body), entry.host)
	if err != nil {
		return nil, err
	}
	if len(urls) == 0 {
		urls = nextFlightDOMImages(doc, entry.host)
	}
	if len(urls) == 0 || (entry.pageCount > 0 && len(urls) < entry.pageCount) {
		return nil, fmt.Errorf("chapter %q has %d reader pages (listed count %d)", entry.Title, len(urls), entry.pageCount)
	}
	result := entry.Chapter
	for i, href := range urls {
		u, err := url.Parse(resolveTcbChapterURL(entry.url, href))
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
			return nil, fmt.Errorf("chapter %q has an invalid image URL at page %d", entry.Title, i+1)
		}
		result.Pages = append(result.Pages, Page{Number: int64(i + 1), URL: u.String()})
	}
	result.PagesCount = int64(len(result.Pages))
	return &result, nil
}

func nextFlightImages(stream, host string) ([]string, error) {
	key := "images"
	switch host {
	case "mangamori.dev", "silentquill.net", "revivalscans.com", "punkrecordz.com", "yurinekoz.com":
		key = "pages"
	case "toon-hub.com":
		key = "panels"
	}
	for _, field := range flightFields(stream, key)[key] {
		value := stream[field.value:]
		if strings.HasPrefix(value, `"$`) && key == "images" {
			return FlightImages(stream)
		}
		if !strings.HasPrefix(value, "[") {
			continue
		}
		var rows []json.RawMessage
		if err := json.NewDecoder(strings.NewReader(value)).Decode(&rows); err != nil {
			return nil, fmt.Errorf("invalid Flight %s array: %w", key, err)
		}
		if len(rows) == 0 {
			continue
		}
		if key == "images" {
			if urls, err := FlightImages(`"images":` + value); err == nil && len(urls) == len(rows) {
				return urls, nil
			}
		}
		urls := make([]string, 0, len(rows))
		for i, row := range rows {
			var img string
			if json.Unmarshal(row, &img) != nil {
				var item map[string]json.RawMessage
				if err := json.Unmarshal(row, &item); err == nil {
					img = flightScalar(item, "url", "imageUrl", "src")
				}
			}
			if strings.TrimSpace(img) == "" {
				return nil, fmt.Errorf("Flight %s array has no image URL at position %d", key, i+1)
			}
			urls = append(urls, strings.TrimSpace(img))
		}
		return urls, nil
	}
	return nil, nil
}

func nextFlightDOMImages(doc *goquery.Document, host string) []string {
	var urls []string
	seen := make(map[string]bool)
	selector := ".reading-content img, #readerarea img, #reader img, [data-page] img, img[data-page]"
	if host == "monomanga.com.tr" {
		selector = "img"
	}
	doc.Find(selector).Each(func(_ int, img *goquery.Selection) {
		href := strings.TrimSpace(img.AttrOr("data-src", ""))
		if href == "" {
			href = strings.TrimSpace(img.AttrOr("src", ""))
		}
		u, err := url.Parse(href)
		if err != nil || href == "" || strings.HasPrefix(href, "data:") {
			return
		}
		if host == "monomanga.com.tr" && !(u.Hostname() == "cdn.monomanga.com.tr" &&
			strings.HasPrefix(u.Path, "/chapters/")) {
			return
		}
		if !seen[href] {
			seen[href] = true
			urls = append(urls, href)
		}
	})
	return urls
}
