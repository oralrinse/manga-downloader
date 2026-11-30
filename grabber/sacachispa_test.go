// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"testing"
)

// The fixtures below are trimmed copies of the live JSON API responses fetched
// on 2026-11-29 from https://api.sacachispa.site for the series
// "Boku no Seito wa Otona Gal" (manga ae6ecebb-6d0b-442b-9ffa-0713a15b2264).
func TestSacachispaReleases(t *testing.T) {
	body := `{"success":true,"message":"OK","data":[
		{"id":"8801b9ed-4a4c-472f-bdba-c4edc070c792","chapterId":"6a6f00af","groupId":"36e5b1f6","language":"en","pages":10,"publishedAt":"2026-11-25T05:44:23.096Z","protectedPages":false,"chapter":{"id":"6a6f00af","chapter":"30","volume":null,"title":null,"manga_id":"ae6ecebb-6d0b-442b-9ffa-0713a15b2264","patreonOnly":true,"patreonForever":false,"freeAt":null},"group":{"id":"36e5b1f6","name":"SACACHISPA"}},
		{"id":"fd1138bc-6dd4-457a-8237-4fbde7de0fc0","chapterId":"cbafddf6","groupId":"36e5b1f6","language":"en","pages":23,"publishedAt":"2026-11-18T05:08:54.049Z","protectedPages":false,"chapter":{"id":"cbafddf6","chapter":"29","volume":null,"title":null,"manga_id":"ae6ecebb-6d0b-442b-9ffa-0713a15b2264","patreonOnly":false,"patreonForever":false,"freeAt":null},"group":{"id":"36e5b1f6","name":"SACACHISPA"}},
		{"id":"7a0f4c62-0c1b-4b0e-9d21-5a1b1c0d9e11","chapterId":"x","groupId":"36e5b1f6","language":"en","pages":11,"protectedPages":false,"chapter":{"id":"x","chapter":"8.5","volume":null,"title":"Extra","manga_id":"ae6ecebb-6d0b-442b-9ffa-0713a15b2264","patreonOnly":true,"patreonForever":false,"freeAt":null},"group":{"id":"36e5b1f6","name":"SACACHISPA"}}
	]}`

	var feed sacachispaReleases
	if err := json.Unmarshal([]byte(body), &feed); err != nil {
		t.Fatalf("unmarshal releases: %v", err)
	}
	if len(feed.Data) != 3 {
		t.Fatalf("got %d releases, want 3", len(feed.Data))
	}

	chapters, err := buildSacachispaChapters(feed)
	if err != nil {
		t.Fatalf("buildSacachispaChapters() error = %v", err)
	}
	if len(chapters) != 3 {
		t.Fatalf("got %d chapters, want 3", len(chapters))
	}

	// decimal chapter numbers must survive and the list must come out ordered
	gotNumbers := []float64{chapters[0].GetNumber(), chapters[1].GetNumber(), chapters[2].GetNumber()}
	wantNumbers := []float64{8.5, 29, 30}
	for i := range wantNumbers {
		if gotNumbers[i] != wantNumbers[i] {
			t.Errorf("chapter %d number = %v, want %v", i, gotNumbers[i], wantNumbers[i])
		}
	}

	if got := chapters[0].GetTitle(); got != "Chapter 8.5 - Extra" {
		t.Errorf("chapter 8.5 title = %q, want %q", got, "Chapter 8.5 - Extra")
	}
	// null titles fall back to "Chapter N"; 23 pages come from the release
	if got := chapters[1].GetTitle(); got != "Chapter 29" {
		t.Errorf("chapter 29 title = %q, want %q", got, "Chapter 29")
	}
	if got := chapters[1].(*SacachispaChapter).PagesCount; got != 23 {
		t.Errorf("chapter 29 pages = %d, want 23", got)
	}
	if got := chapters[1].(*SacachispaChapter).Language; got != "en" {
		t.Errorf("chapter 29 language = %q, want en", got)
	}

	// patreonOnly releases are marked locked but still listed
	c0 := chapters[0].(*SacachispaChapter)
	if !c0.Locked || c0.ReleaseID != "7a0f4c62-0c1b-4b0e-9d21-5a1b1c0d9e11" {
		t.Errorf("chapter 8.5 = %+v, want locked with its release id", c0)
	}
	c1 := chapters[1].(*SacachispaChapter)
	if c1.Locked || c1.ReleaseID != "fd1138bc-6dd4-457a-8237-4fbde7de0fc0" {
		t.Errorf("chapter 29 = %+v, want unlocked with its release id", c1)
	}
	c2 := chapters[2].(*SacachispaChapter)
	if !c2.Locked {
		t.Errorf("chapter 30 = %+v, want locked", c2)
	}
}

func TestSacachispaPages(t *testing.T) {
	body := `{"success":true,"message":"OK","data":{"items":[
		{"id":"387052ce","page":1,"url":"https://cdn.sacachispa.site/banners/91eff156.webp","width":null,"height":null},
		{"id":"d4f1326c","page":3,"url":"https://cdn.sacachispa.site/mangas/ae6ecebb/chapters/cbafddf6/releases/fd1138bc/d4f1326c.webp","width":850,"height":1280},
		{"id":"00e28ab5","page":2,"url":"https://cdn.sacachispa.site/mangas/ae6ecebb/chapters/cbafddf6/releases/fd1138bc/00e28ab5.webp","width":850,"height":1280}
	]}}`

	var feed sacachispaPages
	if err := json.Unmarshal([]byte(body), &feed); err != nil {
		t.Fatalf("unmarshal pages: %v", err)
	}
	if len(feed.Data.Items) != 3 {
		t.Fatalf("got %d items, want 3", len(feed.Data.Items))
	}

	// FetchChapter sorts by the API `page` field before building the reader
	// pages; emulate that here.
	items := feed.Data.Items
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].Page < items[i].Page {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	pages := buildSacachispaPages(items)
	if len(pages) != 2 {
		t.Fatalf("got %d pages, want 2 (the /banners/ card must be dropped)", len(pages))
	}
	if pages[0].URL != "https://cdn.sacachispa.site/mangas/ae6ecebb/chapters/cbafddf6/releases/fd1138bc/00e28ab5.webp" {
		t.Errorf("page 1 = %q, want 00e28ab5", pages[0].URL)
	}
	if pages[1].URL != "https://cdn.sacachispa.site/mangas/ae6ecebb/chapters/cbafddf6/releases/fd1138bc/d4f1326c.webp" {
		t.Errorf("page 2 = %q, want d4f1326c", pages[1].URL)
	}
	for i, p := range pages {
		if p.Number != int64(i+1) {
			t.Errorf("page %d Number = %d, want %d", i+1, p.Number, i+1)
		}
	}

	if got := buildSacachispaPages(nil); len(got) != 0 {
		t.Errorf("buildSacachispaPages(nil) = %d pages, want 0", len(got))
	}
}

func TestSacachispaManga(t *testing.T) {
	body := `{"success":true,"message":"OK","data":{"id":"ae6ecebb-6d0b-442b-9ffa-0713a15b2264","title":"Boku no Seito wa Otona Gal","slug":"boku-no-seito-wa-otona-gal","status":"ONGOING","originalLanguage":"ja","contentRating":"SAFE","is_published":true}}`
	var manga sacachispaManga
	if err := json.Unmarshal([]byte(body), &manga); err != nil {
		t.Fatalf("unmarshal manga: %v", err)
	}
	if manga.Data.Title != "Boku no Seito wa Otona Gal" {
		t.Errorf("title = %q", manga.Data.Title)
	}
	if manga.Data.ID != "ae6ecebb-6d0b-442b-9ffa-0713a15b2264" {
		t.Errorf("id = %q", manga.Data.ID)
	}
}

func TestSacachispaRelease(t *testing.T) {
	// a /read/<release> URL only carries the release id, so the release
	// payload is what supplies the manga id used for the title/chapter APIs.
	body := `{"success":true,"message":"OK","data":{"id":"fd1138bc-6dd4-457a-8237-4fbde7de0fc0","language":"en","pages":23,"chapter":{"id":"cbafddf6","chapter":"29","patreonOnly":false},"manga":{"id":"ae6ecebb-6d0b-442b-9ffa-0713a15b2264","title":"Boku no Seito wa Otona Gal","slug":"boku-no-seito-wa-otona-gal"}}}`
	var rel sacachispaRelease
	if err := json.Unmarshal([]byte(body), &rel); err != nil {
		t.Fatalf("unmarshal release: %v", err)
	}
	if rel.Data.Manga.ID != "ae6ecebb-6d0b-442b-9ffa-0713a15b2264" {
		t.Errorf("manga id = %q", rel.Data.Manga.ID)
	}
}

func TestSacachispaMangaUUID(t *testing.T) {
	s := Sacachispa{Grabber: &Grabber{URL: "https://sacachispa.site/manga/ae6ecebb-6d0b-442b-9ffa-0713a15b2264/boku-no-seito-wa-otona-gal"}}
	got, err := s.mangaUUID()
	if err != nil || got != "ae6ecebb-6d0b-442b-9ffa-0713a15b2264" {
		t.Errorf("mangaUUID() = (%q, %v)", got, err)
	}

	// reader URLs are recognised by the release regex (the id itself is
	// resolved through the release API, which needs the network)
	m := sacachispaReadRe.FindStringSubmatch("https://sacachispa.site/read/fd1138bc-6dd4-457a-8237-4fbde7de0fc0")
	if len(m) != 2 || m[1] != "fd1138bc-6dd4-457a-8237-4fbde7de0fc0" {
		t.Errorf("read regex did not match a reader URL")
	}

	s = Sacachispa{Grabber: &Grabber{URL: "https://sacachispa.site/browse"}}
	if _, err := s.mangaUUID(); err == nil {
		t.Error("mangaUUID() on a non-series URL should error")
	}
}

func TestSacachispaTest(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://sacachispa.site/manga/ae6ecebb-6d0b-442b-9ffa-0713a15b2264/boku-no-seito-wa-otona-gal", true},
		{"https://sacachispa.site/read/fd1138bc-6dd4-457a-8237-4fbde7de0fc0", true},
		{"https://example.com/manga/ae6ecebb-6d0b-442b-9ffa-0713a15b2264/x", false},
	}

	for _, c := range cases {
		s := Sacachispa{Grabber: &Grabber{URL: c.url}}
		got, err := s.Test()
		if err != nil {
			t.Errorf("Test(%q) error = %v", c.url, err)
			continue
		}
		if got != c.want {
			t.Errorf("Test(%q) = %v, want %v", c.url, got, c.want)
		}
	}
}
