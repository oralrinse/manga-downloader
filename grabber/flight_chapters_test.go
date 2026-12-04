package grabber

import (
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestFlightChaptersArchivedPages(t *testing.T) {
	tests := []struct {
		host   string
		count  int
		number string
		id     string
	}{
		{"asuratoons.info", 52, "52", ""},
		{"oremanga.net", 60, "117.00", ""},
		{"monomanga.com.tr", 24, "128.2", ""},
		{"toon-hub.com", 8, "1", "4176"},
		{"nexusscanlation.com", 124, "122", ""},
		{"kawaiimanga.org", 12, "21", ""},
		{"hyakuro.net", 10, "1", ""},
		{"webtoonclub.com", 29, "29.00", "13506288"},
		{"yurinekoz.com", 5, "Bonus 58", ""},
		{"manhwashot.lat", 957, "", "942"},
		{"komiwa.net", 0, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.host, func(t *testing.T) {
			path := filepath.Join("..", "docs", "mvp2", "agents", "nextflight", "pages", tt.host+".html.gz")
			file, err := os.Open(path)
			if errors.Is(err, os.ErrNotExist) {
				t.Skip("local evidence archive is absent from this checkout")
			}
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			gz, err := gzip.NewReader(file)
			if err != nil {
				t.Fatal(err)
			}
			defer gz.Close()
			html, err := io.ReadAll(gz)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(html)))
			if err != nil {
				t.Fatal(err)
			}
			chapters, err := FlightChapters(flightPagePayload(doc, string(html)))
			if tt.count == 0 {
				if !errors.Is(err, errFlightTruncated) || len(chapters) != 0 {
					t.Fatalf("truncated page: got %d chapters, err %v", len(chapters), err)
				}
				return
			}
			if err != nil || len(chapters) != tt.count {
				t.Fatalf("got %d chapters, want %d, err %v", len(chapters), tt.count, err)
			}
			for _, chapter := range chapters {
				if (tt.number == "" || chapter.Number == tt.number) && (tt.id == "" || chapter.ID == tt.id) {
					return
				}
			}
			t.Fatalf("no chapter with number %q and ID %q", tt.number, tt.id)
		})
	}
}

func TestFlightChaptersPayload(t *testing.T) {
	for _, tt := range []struct {
		payload string
		want    FlightChapter
	}{
		{`1:{"readerPath":"/other/{id}"}\n2:{"chapterPath":"/read/{id}","chapters":["$1a:props:firstChapter",942]}`,
			FlightChapter{ID: "942", URL: "/read/942"}},
		{`{"readerPath":"/read/:id","chapters":[{"id":"a/b"}],"initialChapters":[{"number":4}]}`,
			FlightChapter{ID: "a/b", URL: "/read/a%2Fb"}},
		{`{"other":{"readerPath":"/other/{id}"},"chapters":[{"id":"a"}]}`,
			FlightChapter{ID: "a"}},
		{`{"initialChapters":["$1a:props:firstChapter",{"chapterNumber":"29.00","title":"Last"}]}`,
			FlightChapter{Number: "29.00", Title: "Last"}},
		{`{"episodes":[{"episodeNumber":128.2}]}`, FlightChapter{Number: "128.2"}},
		{`{"capitulos":[{"numero":"Bonus 58"}]}`, FlightChapter{Number: "Bonus 58"}},
		{`{"@context":"https://schema.org","hasPart":[{"issueNumber":52,"url":"/reader/52"}]}`,
			FlightChapter{Number: "52", URL: "/reader/52"}},
	} {
		chapters, err := FlightChapters(tt.payload)
		if err != nil || len(chapters) != 1 || chapters[0] != tt.want {
			t.Errorf("FlightChapters(%s) = %+v, %v, want %+v", tt.payload, chapters, err, tt.want)
		}
	}
	if chapters, err := FlightChapters(`{"chapters":[{"number":1}],"chaptersTruncated":true}`); len(chapters) != 0 || !errors.Is(err, errFlightTruncated) {
		t.Fatalf("truncated payload: got %+v, err %v", chapters, err)
	}
}
