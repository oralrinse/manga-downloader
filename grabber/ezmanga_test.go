// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"strings"
	"testing"
)

// The fixtures below are trimmed copies of live API responses fetched on
// 2026-11-29 from vapi.ezmanga.org for ezmanga.org series
// "A Despicable Marriage" (75 chapters) and "Don't Act Like We're Strangers".
func TestEzmangaSeries(t *testing.T) {
	body := `{"id":1083,"slug":"dont-act-like-were-strangers","title":"Don't Act Like We're Strangers","stats":{"chapterCount":5}}`
	var series ezmangaSeries
	if err := json.Unmarshal([]byte(body), &series); err != nil {
		t.Fatalf("unmarshal series: %v", err)
	}
	if series.Title != "Don't Act Like We're Strangers" {
		t.Errorf("title = %q", series.Title)
	}
	if series.Stats.ChapterCount != 5 {
		t.Errorf("chapterCount = %d, want 5", series.Stats.ChapterCount)
	}
}

func TestEzmangaChapters(t *testing.T) {
	// page 1 of /series/dont-act-like-were-strangers/chapters: chapter 5 is
	// coin-only (100 coins) while 4..1 are free; the API is newest first.
	body := `{"data":[
		{"id":35340,"slug":"chapter-5","number":5,"title":null,"price":100,"isFree":false,"publishStatus":"PUBLIC","requiresPurchase":true},
		{"id":35339,"slug":"chapter-4","number":4,"title":null,"price":0,"isFree":true,"publishStatus":"PUBLIC","requiresPurchase":false},
		{"id":35338,"slug":"chapter-3","number":3,"title":"A named one","price":0,"isFree":true,"publishStatus":"PUBLIC","requiresPurchase":false},
		{"id":35337,"slug":"chapter-2","number":2,"title":null,"price":0,"isFree":true,"publishStatus":"PUBLIC","requiresPurchase":false},
		{"id":35206,"slug":"chapter-1","number":1,"title":null,"price":0,"isFree":true,"publishStatus":"PUBLIC","requiresPurchase":false}
	],"totalItems":5,"totalPages":1}`

	var feed ezmangaChapterFeed
	if err := json.Unmarshal([]byte(body), &feed); err != nil {
		t.Fatalf("unmarshal chapters: %v", err)
	}
	if feed.TotalPages != 1 || feed.TotalItems != 5 {
		t.Errorf("pagination = %d pages / %d items, want 1/5", feed.TotalPages, feed.TotalItems)
	}

	chapters, err := buildEzmangaChapters(feed.Data)
	if err != nil {
		t.Fatalf("buildEzmangaChapters() error = %v", err)
	}
	if len(chapters) != 5 {
		t.Fatalf("got %d chapters, want 5", len(chapters))
	}

	byNumber := map[float64]*EzmangaChapter{}
	for _, c := range chapters {
		ec := c.(*EzmangaChapter)
		byNumber[ec.Number] = ec
	}

	last := byNumber[5]
	if last == nil || last.Slug != "chapter-5" || !last.Locked {
		t.Errorf("chapter 5 = %+v, want slug chapter-5 and locked", last)
	} else if got := last.Title; got != "Chapter 5" {
		t.Errorf("chapter 5 title = %q, want %q", got, "Chapter 5")
	}

	free := byNumber[1]
	if free == nil || free.Locked || free.Slug != "chapter-1" {
		t.Errorf("chapter 1 = %+v, want unlocked chapter-1", free)
	}
	if got := byNumber[3].Title; got != "Chapter 3 - A named one" {
		t.Errorf("chapter 3 title = %q", got)
	}
}

func TestEzmangaPages(t *testing.T) {
	// /series/a-despicable-marriage/chapters/chapter-71 returns 6 images with
	// an explicit order field (order 0 is the first page).
	body := `{"id":1,"slug":"chapter-71","number":71,"title":null,"price":0,"isFree":true,"requiresPurchase":false,"totalImages":3,"images":[
		{"url":"https://media.ezmanga.org/file/c0c7f7/upload/series/a-despicable-marriage/qNeSB7vLSj/FXmce8/02.webp","order":2,"width":800,"height":11120},
		{"url":"https://media.ezmanga.org/file/c0c7f7/upload/series/a-despicable-marriage/qNeSB7vLSj/FXmce8/00.webp","order":0,"width":800,"height":11120},
		{"url":"https://media.ezmanga.org/file/c0c7f7/upload/series/a-despicable-marriage/qNeSB7vLSj/FXmce8/01.webp","order":1,"width":800,"height":11120}
	]}`

	var detail ezmangaChapterDetail
	if err := json.Unmarshal([]byte(body), &detail); err != nil {
		t.Fatalf("unmarshal detail: %v", err)
	}

	pages, err := buildEzmangaPages(detail)
	if err != nil {
		t.Fatalf("buildEzmangaPages() error = %v", err)
	}
	if len(pages) != 3 {
		t.Fatalf("got %d pages, want 3", len(pages))
	}
	for i, want := range []string{"00.webp", "01.webp", "02.webp"} {
		if got := pages[i].URL; !strings.HasSuffix(got, want) {
			t.Errorf("page %d = %q, want suffix %s", i+1, got, want)
		}
		if pages[i].Number != int64(i+1) {
			t.Errorf("page %d Number = %d, want %d", i+1, pages[i].Number, i+1)
		}
	}

	// a coin-only chapter answers 200 with an empty images array
	locked := `{"id":35340,"slug":"chapter-5","number":5,"price":100,"isFree":false,"requiresPurchase":true,"totalImages":0,"images":[]}`
	if err := json.Unmarshal([]byte(locked), &detail); err != nil {
		t.Fatalf("unmarshal locked detail: %v", err)
	}
	if _, err := buildEzmangaPages(detail); err == nil {
		t.Error("buildEzmangaPages() on a coin-only chapter should error")
	}
}

func TestEzmangaSeriesSlug(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		{"https://ezmanga.org/series/dont-act-like-were-strangers", "dont-act-like-were-strangers"},
		{"https://ezmanga.org/series/i'm-a-villainess-devoted-to-my-favorite-character-so-what/chapter-3", "i'm-a-villainess-devoted-to-my-favorite-character-so-what"},
		{"https://ezmanga.org/series/i%27m-encoded", "i'm-encoded"},
	}
	for _, c := range cases {
		e := Ezmanga{Grabber: &Grabber{URL: c.url}}
		got, err := e.seriesSlug()
		if err != nil || got != c.want {
			t.Errorf("seriesSlug(%q) = (%q, %v), want %q", c.url, got, err, c.want)
		}
	}

	e := Ezmanga{Grabber: &Grabber{URL: "https://ezmanga.org/browse"}}
	if _, err := e.seriesSlug(); err == nil {
		t.Error("seriesSlug() on a non-series URL should error")
	}
}

// TestKeyoappEzmangaDispatch makes sure the Keyoapp HTML path stays in charge
// for the other domains while ezmanga.org is routed to the API delegate.
func TestKeyoappEzmangaDispatch(t *testing.T) {
	k := Keyoapp{Grabber: &Grabber{URL: "https://ezmanga.org/series/dont-act-like-were-strangers"}}
	if !k.isEzmanga() {
		t.Error("ezmanga.org should be detected as the Angular/API flavour")
	}
	if got := k.ezmanga().URL; got != k.URL {
		t.Errorf("delegate URL = %q, want %q", got, k.URL)
	}

	k = Keyoapp{Grabber: &Grabber{URL: "https://kewnscans.org/series/some-series"}}
	if k.isEzmanga() {
		t.Error("kewnscans.org must keep the Keyoapp HTML path")
	}
}
