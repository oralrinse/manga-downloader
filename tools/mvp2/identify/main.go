// Command identify reports which adapter identifies a series URL.
//
// It exists so that evidence ledgers can record the adapter that really served a
// download instead of guessing from the domain. Sweeps run the downloader as a
// subprocess and only keep the archive, so the adapter that matched is lost;
// re-identifying the same series URL recovers it without downloading again.
//
// Usage:
//
//	go run ./tools/mvp2/identify -url https://example.com/manga/series [-proxy URL]
//	go run ./tools/mvp2/identify -list domains+urls.csv [-proxy URL] > adapters.jsonl
//
// With -list the file must have one "domain,url" pair per line (a header row is
// skipped). One JSON object per line is written: domain, url, adapter, error.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
)

type result struct {
	Domain  string `json:"domain"`
	URL     string `json:"url"`
	Adapter string `json:"adapter,omitempty"`
	Error   string `json:"error,omitempty"`
}

func main() {
	url := flag.String("url", "", "single series URL to identify")
	list := flag.String("list", "", `CSV file of "domain,url" pairs (header row skipped)`)
	proxy := flag.String("proxy", "", "proxy URL, e.g. http://127.0.0.1:10808")
	timeout := flag.Duration("timeout", 60*time.Second, "per-URL timeout")
	flag.Parse()

	settings := &grabber.Settings{Proxy: *proxy, Retry: 1, MaxConcurrency: grabber.MaxConcurrency{Chapters: 1, Pages: 2}}

	var pairs [][2]string
	switch {
	case *url != "":
		host := *url
		if i := strings.Index(host, "://"); i >= 0 {
			host = host[i+3:]
		}
		if i := strings.IndexAny(host, "/?#"); i >= 0 {
			host = host[:i]
		}
		pairs = append(pairs, [2]string{host, *url})
	case *list != "":
		f, err := os.Open(*list)
		if err != nil {
			fmt.Fprintln(os.Stderr, "identify:", err)
			os.Exit(1)
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.Split(line, ",")
			if len(parts) < 2 || parts[0] == "domain" || !strings.HasPrefix(strings.TrimSpace(parts[1]), "http") {
				continue
			}
			pairs = append(pairs, [2]string{strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])})
		}
		if err := sc.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "identify:", err)
			os.Exit(1)
		}
	default:
		flag.Usage()
		os.Exit(2)
	}

	out := json.NewEncoder(os.Stdout)
	code := 0
	for _, p := range pairs {
		res := identify(p[0], p[1], settings, *timeout)
		_ = out.Encode(res)
		if res.Adapter == "" {
			code = 1
		}
	}
	os.Exit(code)
}

// identify runs the registry with a deadline. IdentifySite has no context of its
// own, so a URL that hangs an adapter would hang the whole scan; the goroutine is
// abandoned (the process exits right after) rather than leaked on purpose.
func identify(domain, url string, settings *grabber.Settings, timeout time.Duration) result {
	type outcome struct {
		site grabber.Site
		errs []error
	}
	done := make(chan outcome, 1)
	go func() {
		site, errs := grabber.NewSite(url, settings)
		done <- outcome{site, errs}
	}()

	select {
	case o := <-done:
		res := result{Domain: domain, URL: url}
		if o.site != nil {
			res.Adapter = adapterName(o.site)
		} else if len(o.errs) > 0 {
			res.Error = firstError(o.errs)
		} else {
			res.Error = "no adapter matched"
		}
		return res
	case <-time.After(timeout):
		return result{Domain: domain, URL: url, Error: fmt.Sprintf("identification timed out after %s", timeout)}
	}
}

// adapterName maps a Site implementation to its registry id: the concrete type
// is the exported Go name (e.g. *grabber.PlainHTML) and the registry id is the
// same name lower-cased, with the profile adapters kept hyphenated.
func adapterName(site grabber.Site) string {
	name := fmt.Sprintf("%T", site)
	name = strings.TrimPrefix(name, "*grabber.")
	name = strings.TrimPrefix(name, "*")
	switch name {
	case "PlainHTML":
		return "plain-html"
	case "PlainHTMLBrowser":
		return "plain-html-browser"
	case "ProfileAdapter":
		return "profile"
	}
	return strings.ToLower(name)
}

func firstError(errs []error) string {
	for _, err := range errs {
		if err != nil {
			return err.Error()
		}
	}
	return ""
}
