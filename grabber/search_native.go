// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/http"
)

// Variables instead of constants so tests can point the provider at a local
// fixture server without touching the network.
var (
	zaimanhuaSearchBase = "https://v4api.zaimanhua.com/api/v1/comic2/search"
	zaimanhuaSeriesBase = "https://manhua.zaimanhua.com/details"
)

var zaimanhuaSearcher = NativeSearcher{
	ID:        "zaimanhua",
	Name:      "再漫画 (Zaimanhua)",
	Languages: []string{"zh"},
	SearchFunc: func(query string, page int) ([]SearchResult, error) {
		return searchZaimanhua(query, page)
	},
}

type zaimanhuaSearchFeed struct {
	Errno  int    `json:"errno"`
	Errmsg string `json:"errmsg"`
	Data   struct {
		ComicList []struct {
			ID                    int64  `json:"id"`
			Name                  string `json:"name"`
			Cover                 string `json:"cover"`
			Authors               string `json:"authors"`
			LastUpdateChapterName string `json:"last_update_chapter_name"`
			ComicPy               string `json:"comic_py"`
			Status                string `json:"status"`
		} `json:"comicList"`
		TotalNum int `json:"totalNum"`
	} `json:"data"`
}

func searchZaimanhua(query string, page int) ([]SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 200 {
		return nil, errors.New("invalid search query")
	}
	if page < 1 || page > 100 {
		return nil, errors.New("invalid search page")
	}
	feedURL := fmt.Sprintf("%s?keyword=%s&page=%d&size=20", zaimanhuaSearchBase, url.QueryEscape(query), page)
	body, err := http.GetBytes(http.RequestParams{
		URL:     feedURL,
		Timeout: 15 * time.Second,
		Headers: map[string]string{"Accept": "application/json"},
	}, 2<<20)
	if err != nil {
		return nil, fmt.Errorf("zaimanhua search: %w", err)
	}
	var feed zaimanhuaSearchFeed
	if err := json.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("zaimanhua search: invalid JSON: %w", err)
	}
	if feed.Errno != 0 {
		return nil, fmt.Errorf("zaimanhua search: %s (errno %d)", feed.Errmsg, feed.Errno)
	}
	out := make([]SearchResult, 0, len(feed.Data.ComicList))
	seen := map[string]bool{}
	for _, c := range feed.Data.ComicList {
		if c.ID <= 0 || strings.TrimSpace(c.Name) == "" {
			continue
		}
		seriesURL := fmt.Sprintf("%s/%d", strings.TrimRight(zaimanhuaSeriesBase, "/"), c.ID)
		if seen[seriesURL] {
			continue
		}
		seen[seriesURL] = true
		out = append(out, SearchResult{
			Title:    collapseSpace(c.Name),
			URL:      seriesURL,
			Site:     "再漫画 (Zaimanhua)",
			Family:   "native",
			Language: "zh",
			Cover:    c.Cover,
			Authors:  collapseSpace(c.Authors),
		})
		if len(out) >= 50 {
			break
		}
	}
	return out, nil
}
