// Throwaway end-to-end proof for the webtoonoku adapter (not part of the repo).
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
	dlhttp "github.com/elboletaire/manga-downloader/http"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: mdproof <series_url> <outdir> <max_chapter_number>")
		os.Exit(2)
	}
	seriesURL := os.Args[1]
	outDir := os.Args[2]
	var maxChapter float64
	fmt.Sscanf(os.Args[3], "%f", &maxChapter)
	exact := len(os.Args) > 4 && os.Args[4] == "exact"

	if err := dlhttp.SetProxy("http://127.0.0.1:10808"); err != nil {
		fmt.Fprintln(os.Stderr, "proxy:", err)
		os.Exit(1)
	}

	g := &grabber.Grabber{
		URL:      seriesURL,
		Settings: &grabber.Settings{Retry: 1, Format: "cbz"},
	}
	var site grabber.Site
	if strings.Contains(seriesURL, "tonarinoyj.jp") {
		site = grabber.NewTonarinoyj(g)
	} else {
		site = grabber.NewWebtoonoku(g)
	}

	if ok, err := site.Test(); err != nil || !ok {
		fmt.Fprintf(os.Stderr, "Test() = %v, %v (want true)\n", ok, err)
		os.Exit(1)
	}

	title, err := site.FetchTitle()
	if err != nil {
		fmt.Fprintln(os.Stderr, "FetchTitle:", err)
		os.Exit(1)
	}
	fmt.Printf("TITLE %q\n", title)

	chapters, errs := site.FetchChapters()
	for _, e := range errs {
		fmt.Fprintln(os.Stderr, "FetchChapters warning:", e)
	}
	fmt.Printf("CHAPTERS %d\n", len(chapters))

	var picked []grabber.Filterable
	for _, c := range chapters {
		if (exact && c.GetNumber() == maxChapter) || (!exact && c.GetNumber() <= maxChapter) {
			picked = append(picked, c)
		}
	}
	fmt.Printf("PICKED %d (number <= %v)\n", len(picked), maxChapter)

	totalPages, totalBytes := 0, 0
	for _, c := range picked {
		ch, err := site.FetchChapter(c)
		if err != nil {
			fmt.Fprintf(os.Stderr, "FetchChapter(%v): %v\n", c.GetNumber(), err)
			os.Exit(1)
		}
		name := fmt.Sprintf("%s_ch%03d", title, int(ch.GetNumber()*10))
		dir := filepath.Join(outDir, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "mkdir:", err)
			os.Exit(1)
		}
		referer := ""
		switch cc := c.(type) {
		case *grabber.WebtoonokuChapter:
			referer = cc.URL
		case *grabber.TonarinoyjChapter:
			referer = cc.URL
		}
		chBytes := 0
		for _, p := range ch.Pages {
			body, err := dlhttp.Get(dlhttp.RequestParams{
				URL:     p.URL,
				Referer: referer,
				Timeout: 45 * time.Second,
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "page %d %s: %v\n", p.Number, p.URL, err)
				os.Exit(1)
			}
			data := readAll(body)
			body.Close()
			if len(data) < 1024 || !isImage(data) {
				fmt.Fprintf(os.Stderr, "page %d %s: not an image (%d bytes)\n", p.Number, p.URL, len(data))
				os.Exit(1)
			}
			sum := sha256.Sum256(data)
			file := filepath.Join(dir, fmt.Sprintf("p%03d%s", p.Number, extOf(data)))
			if err := os.WriteFile(file, data, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "write:", err)
				os.Exit(1)
			}
			chBytes += len(data)
			fmt.Printf("PAGE %s %d %s %s %s\n", name, p.Number, filepath.Base(file), hex.EncodeToString(sum[:]), p.URL)
		}
		fmt.Printf("CHAPTER %s pages=%d pagesCount=%d bytes=%d lang=%s\n", name, len(ch.Pages), ch.PagesCount, chBytes, ch.Language)
		totalPages += len(ch.Pages)
		totalBytes += chBytes
	}
	fmt.Printf("TOTAL pages=%d bytes=%d\n", totalPages, totalBytes)
}

func readAll(r interface{ Read([]byte) (int, error) }) []byte {
	var out []byte
	buf := make([]byte, 64*1024)
	for {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)
		if err != nil {
			return out
		}
	}
}

func isImage(b []byte) bool {
	switch {
	case len(b) > 3 && b[0] == 0xFF && b[1] == 0xD8:
		return true
	case len(b) > 12 && strings.HasPrefix(string(b[0:4]), "RIFF") && string(b[8:12]) == "WEBP":
		return true
	case len(b) > 8 && string(b[1:4]) == "PNG":
		return true
	case len(b) > 6 && (string(b[0:3]) == "GIF"):
		return true
	}
	return false
}

func extOf(b []byte) string {
	switch {
	case b[0] == 0xFF && b[1] == 0xD8:
		return ".jpg"
	case string(b[8:12]) == "WEBP":
		return ".webp"
	case string(b[1:4]) == "PNG":
		return ".png"
	case string(b[0:3]) == "GIF":
		return ".gif"
	}
	return ".bin"
}
