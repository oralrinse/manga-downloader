// Command site-probe exercises the read-only half of the download chain for a
// real URL: identification, title, full chapter list and one chapter's page
// URLs. It never downloads image bytes and never writes into the project.
//
// It is a diagnostic tool for docs/site-integration: every row of the site
// matrix must be backed by a probe run. Usage:
//
//	go run ./tools/site-probe -url https://example.com/manga/foo
//	go run ./tools/site-probe -urls candidates.txt -workers 4 -out probe.jsonl
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
	mangahttp "github.com/elboletaire/manga-downloader/http"
)

type probe struct {
	URL        string   `json:"url"`
	Adapter    string   `json:"adapter,omitempty"`
	IdentifyMS int64    `json:"identify_ms"`
	Errors     []string `json:"errors,omitempty"`
	Title      string   `json:"title,omitempty"`
	TitleMS    int64    `json:"title_ms"`
	Chapters   int      `json:"chapters"`
	Duplicates int      `json:"duplicate_numbers,omitempty"`
	Unnumbered int      `json:"unnumbered,omitempty"`
	FirstNum   float64  `json:"first_num,omitempty"`
	LastNum    float64  `json:"last_num,omitempty"`
	FirstName  string   `json:"first_name,omitempty"`
	LastName   string   `json:"last_name,omitempty"`
	ChapterMS  int64    `json:"chapter_ms"`
	ChapterNum float64  `json:"probed_chapter,omitempty"`
	Pages      int      `json:"pages"`
	UniquePage int      `json:"unique_pages,omitempty"`
	PageHosts  []string `json:"page_hosts,omitempty"`
	FirstPages []string `json:"first_pages,omitempty"`
	Error      string   `json:"error,omitempty"`
	Step       string   `json:"failed_step,omitempty"`
}

// withTimeout runs fn in a goroutine and gives up after d. The Site interface
// has no context parameter; callers close the process or reuse the site, so a
// leaked goroutine on timeout is acceptable for a diagnostic binary.
func withTimeout(d time.Duration, fn func() error) error {
	done := make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case err := <-done:
		return err
	case <-time.After(d):
		return fmt.Errorf("timeout after %s", d)
	}
}

func adapterName(s grabber.Site) string {
	if s == nil {
		return ""
	}
	name := fmt.Sprintf("%T", s)
	name = strings.TrimPrefix(name, "*grabber.")
	return name
}

func probeOne(rawURL string, timeout time.Duration, identifyOnly bool) *probe {
	p := &probe{URL: rawURL}
	settings := &grabber.Settings{
		MaxConcurrency: grabber.MaxConcurrency{Chapters: 1, Pages: 1},
		Format:         "cbz",
		Retry:          1,
		Language:       "en",
	}

	var site grabber.Site
	var idErrs []error
	start := time.Now()
	_ = withTimeout(timeout, func() error {
		var err error
		site, idErrs = grabber.NewSite(rawURL, settings)
		if site == nil {
			err = fmt.Errorf("no adapter matched")
		}
		// NewSite already ran Test(); a nil site with errors means every
		// adapter rejected the URL or failed its own probe.
		return err
	})
	p.IdentifyMS = time.Since(start).Milliseconds()
	for _, e := range idErrs {
		p.Errors = append(p.Errors, e.Error())
	}
	if site == nil {
		p.Step = "identify"
		p.Error = "no adapter matched"
		if len(p.Errors) > 0 {
			p.Error = p.Errors[0]
		}
		return p
	}
	p.Adapter = adapterName(site)
	if identifyOnly {
		return p
	}

	start = time.Now()
	var title string
	if err := withTimeout(timeout, func() error {
		var err error
		title, err = site.FetchTitle()
		return err
	}); err != nil {
		p.Step, p.Error = "title", err.Error()
		return p
	}
	p.TitleMS = time.Since(start).Milliseconds()
	p.Title = title

	var chapters grabber.Filterables
	start = time.Now()
	if err := withTimeout(timeout, func() error {
		var errs []error
		chapters, errs = site.FetchChapters()
		for _, e := range errs {
			p.Errors = append(p.Errors, e.Error())
		}
		if len(chapters) == 0 {
			if len(errs) > 0 {
				return errs[0]
			}
			return fmt.Errorf("empty chapter list")
		}
		return nil
	}); err != nil {
		p.Step, p.Error = "chapters", err.Error()
		return p
	}
	p.ChapterMS = time.Since(start).Milliseconds()
	p.Chapters = len(chapters)

	seen := map[float64]int{}
	for _, c := range chapters {
		seen[c.GetNumber()]++
		if c.GetNumber() == 0 {
			p.Unnumbered++
		}
	}
	for _, n := range seen {
		if n > 1 {
			p.Duplicates += n - 1
		}
	}
	sorted := make(grabber.Filterables, len(chapters))
	copy(sorted, chapters)
	sorted = sorted.SortByNumber()
	p.FirstNum, p.LastNum = sorted[0].GetNumber(), sorted[len(sorted)-1].GetNumber()
	p.FirstName, p.LastName = sorted[0].GetTitle(), sorted[len(sorted)-1].GetTitle()

	// Probe the last chapter: sites frequently paginate or AJAX-load the
	// newest chapters differently from the oldest ones.
	target := sorted[len(sorted)-1]
	p.ChapterNum = target.GetNumber()
	var ch *grabber.Chapter
	if err := withTimeout(timeout, func() error {
		var err error
		ch, err = site.FetchChapter(target)
		return err
	}); err != nil {
		p.Step, p.Error = "chapter", err.Error()
		return p
	}
	if ch == nil {
		p.Step, p.Error = "chapter", "nil chapter"
		return p
	}
	p.Pages = len(ch.Pages)
	unique := map[string]struct{}{}
	hosts := map[string]struct{}{}
	for i, pg := range ch.Pages {
		unique[pg.URL] = struct{}{}
		if h := hostOf(pg.URL); h != "" {
			hosts[h] = struct{}{}
		}
		if i < 3 {
			p.FirstPages = append(p.FirstPages, pg.URL)
		}
	}
	p.UniquePage = len(unique)
	for h := range hosts {
		p.PageHosts = append(p.PageHosts, h)
	}
	sort.Strings(p.PageHosts)
	if ch.PagesCount > 0 && int(ch.PagesCount) != len(ch.Pages) {
		p.Errors = append(p.Errors, fmt.Sprintf("pages_count=%d len(pages)=%d", ch.PagesCount, len(ch.Pages)))
	}
	return p
}

func hostOf(raw string) string {
	if i := strings.Index(raw, "://"); i >= 0 {
		rest := raw[i+3:]
		if j := strings.IndexAny(rest, "/?#"); j >= 0 {
			rest = rest[:j]
		}
		return rest
	}
	return ""
}

func main() {
	var (
		oneURL  = flag.String("url", "", "single manga URL to probe")
		urls    = flag.String("urls", "", "file with one URL per line (# comments allowed)")
		workers = flag.Int("workers", 2, "concurrent probes")
		timeout = flag.Duration("timeout", 45*time.Second, "per-step timeout")
		out     = flag.String("out", "", "write JSONL here (default stdout)")
		quiet   = flag.Bool("quiet", false, "only print the final summary")
		idOnly  = flag.Bool("identify-only", false, "stop after identification (no title/chapters)")
		disc    = flag.Bool("discover", false, "fetch each URL and print detail-page link candidates instead of probing")
		limitN  = flag.Int("limit", 5, "max candidates per page in -discover mode")
		proxy   = flag.String("proxy", "", "route every probe through this proxy (http://host:port or socks5h://host:port)")
	)
	flag.Parse()

	if *proxy != "" {
		if err := mangahttp.SetProxy(*proxy); err != nil {
			fmt.Fprintln(os.Stderr, "invalid -proxy:", err)
			os.Exit(2)
		}
	}

	var list []string
	if *oneURL != "" {
		list = append(list, *oneURL)
	}
	if *urls != "" {
		f, err := os.Open(*urls)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			list = append(list, strings.Fields(line)[0])
		}
		f.Close()
	}
	if len(list) == 0 {
		fmt.Fprintln(os.Stderr, "usage: site-probe -url URL | -urls FILE")
		os.Exit(2)
	}

	var sink *os.File
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		defer f.Close()
		sink = f
	}

	if *disc {
		var w = io.Writer(os.Stdout)
		if sink != nil {
			w = sink
		}
		enc := json.NewEncoder(w)
		for r := range discoverParallel(list, *timeout, *limitN, *workers) {
			_ = enc.Encode(r)
		}
		return
	}

	jobs := make(chan string)
	results := make(chan *probe)
	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				results <- probeOne(u, *timeout, *idOnly)
			}
		}()
	}
	go func() {
		for _, u := range list {
			jobs <- u
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	enc := json.NewEncoder(os.Stdout)
	var ok, failed int
	for p := range results {
		if p.Error == "" {
			ok++
		} else {
			failed++
		}
		if sink != nil {
			_ = json.NewEncoder(sink).Encode(p)
		}
		if !*quiet {
			enc.Encode(p)
		}
	}
	fmt.Fprintf(os.Stderr, "probes=%d ok=%d failed=%d\n", len(list), ok, failed)
}
