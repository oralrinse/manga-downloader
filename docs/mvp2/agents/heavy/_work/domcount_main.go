package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
	dlhttp "github.com/elboletaire/manga-downloader/http"
)

func main() {
	if err := dlhttp.SetProxy("http://127.0.0.1:10808"); err != nil {
		panic(err)
	}
	body, err := dlhttp.Get(dlhttp.RequestParams{URL: os.Args[1]})
	if err != nil {
		panic(err)
	}
	defer body.Close()
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		panic(err)
	}
	n := 0
	doc.Find(`#readerImages img`).Each(func(i int, s *goquery.Selection) {
		src := strings.TrimSpace(s.AttrOr("data-src", ""))
		if src == "" {
			src = strings.TrimSpace(s.AttrOr("src", ""))
		}
		n++
		fmt.Printf("%d %q class=%q\n", i, truncate(src), s.AttrOr("class", ""))
	})
	fmt.Println("total imgs in #readerImages:", n)
	fmt.Println("lazy containers:", doc.Find(`#readerImages .lazy-image-container`).Length())
}

func truncate(s string) string {
	if len(s) > 100 {
		return s[:100]
	}
	return s
}
