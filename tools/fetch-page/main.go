// Command fetch-page downloads a public page with the hardened HTTP stack and
// writes it to a file, so site fixtures can be harvested without curl (which
// would bypass the SSRF guard built in P13-M1).
//
//	go run ./tools/fetch-page -url https://example.com/series/x -out /tmp/page.html
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	mangahttp "github.com/elboletaire/manga-downloader/http"
)

func main() {
	var (
		rawURL  = flag.String("url", "", "page URL")
		out     = flag.String("out", "", "output file")
		timeout = flag.Duration("timeout", 45*time.Second, "request timeout")
		maxByte = flag.Int64("max", 16<<20, "max bytes to read")
		referer = flag.String("referer", "", "optional Referer header")
	)
	flag.Parse()
	if *rawURL == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: fetch-page -url URL -out FILE")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	body, err := mangahttp.Get(mangahttp.RequestParams{URL: *rawURL, Referer: *referer, Context: ctx, Timeout: *timeout})
	if err != nil {
		fmt.Fprintln(os.Stderr, "fetch:", err)
		os.Exit(1)
	}
	defer body.Close()

	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "create:", err)
		os.Exit(1)
	}
	defer f.Close()
	n, err := io.Copy(f, io.LimitReader(body, *maxByte))
	if err != nil {
		fmt.Fprintln(os.Stderr, "copy:", err)
		os.Exit(1)
	}
	fmt.Printf("saved %d bytes to %s\n", n, *out)
}
