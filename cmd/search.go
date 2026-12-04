// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/profile"
	"github.com/spf13/cobra"
)

var (
	searchSite    string
	searchLang    string
	searchFamily  string
	searchPage    int
	searchMax     int
	searchOutJSON bool
	searchDelay   time.Duration
	searchTimeout time.Duration
)

// searchProvider is one queryable site: either a native JSON provider or an
// enabled declarative profile. Name/Family are used by the CLI filters and by
// the JSON output.
type searchProvider struct {
	ID       string
	Name     string
	Family   string
	Language string
	Search   func(query string, page int) ([]grabber.SearchResult, error)
}

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search series across native providers and enabled profiles",
	Long: `Search series by keyword. Native JSON providers (currently 再漫画/Zaimanhua)
work without a profile; declarative profiles only participate once they are
authorized and verified in the local store.

A failing provider never aborts the aggregate: its error is reported and the
remaining providers still run. No result implies the title is downloadable;
run the normal download command on the result URL to identify and fetch it.`,
	Args: cobra.ExactArgs(1),
	// A runtime "no site available" is not a usage error.
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		query := strings.TrimSpace(args[0])
		if query == "" {
			return errors.New("empty query")
		}
		if searchPage < 1 || searchPage > 100 {
			return errors.New("page must be between 1 and 100")
		}
		if searchMax < 1 || searchMax > 200 {
			return errors.New("limit must be between 1 and 200")
		}
		if searchDelay < 0 || searchDelay > 30*time.Second {
			return errors.New("delay must be between 0 and 30s")
		}
		if searchTimeout < time.Second || searchTimeout > 5*time.Minute {
			return errors.New("timeout must be between 1s and 5m")
		}
		// The root help promises the proxy is used for all requests; search
		// makes requests, so it must honour the flag instead of ignoring it.
		if err := applyProxy(); err != nil {
			return err
		}
		set, err := profile.Active()
		if err != nil {
			return err
		}
		providers := buildSearchProviders(set)
		if len(providers) == 0 {
			msg := fmt.Sprintf("no searchable site matches; %d profiles exist but none is enabled and no native provider was selected", len(set.Profiles))
			if searchSite != "" {
				msg = fmt.Sprintf("no searchable site matches --site %q", searchSite)
			}
			if searchOutJSON {
				_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
					"query": query, "providers": []string{}, "sites": 0,
					"results": []any{}, "errors": []string{msg}, "error": msg,
				})
			}
			return errors.New(msg)
		}

		res := executeSearch(providers, query, searchPage, searchMax, searchDelay, searchTimeout)
		if searchOutJSON {
			payload := map[string]any{
				"query":         query,
				"page":          searchPage,
				"providers":     res.Providers,
				"sites":         len(providers),
				"results":       res.Results,
				"errors":        res.Errors,
				"no_pagination": res.NoPagination,
			}
			if err := json.NewEncoder(os.Stdout).Encode(payload); err != nil {
				return err
			}
		} else {
			if len(res.Results) == 0 {
				fmt.Printf("no results (%d providers searched)\n", len(providers))
			}
			for _, r := range res.Results {
				fmt.Printf("%-40s %-24s %-6s %s\n", truncate(cleanText(r.Title), 40), cleanText(r.Site), cleanText(r.Language), cleanText(r.URL))
			}
			for _, e := range res.Errors {
				fmt.Fprintf(os.Stderr, "warning: %s\n", e)
			}
		}
		if len(res.Results) == 0 && len(res.Errors)-res.NoPagination == len(providers) {
			return fmt.Errorf("all %d providers failed", len(providers))
		}
		return nil
	},
}

// searchOutcome is the aggregate of one search run. A provider error is
// recorded but never aborts the remaining providers.
type searchOutcome struct {
	Providers []string
	Results   []grabber.SearchResult
	Errors    []string
	// NoPagination counts providers that reported ErrSearchNoPagination. They
	// are surfaced as warnings but are not provider failures: asking a
	// single-page search for page 2 is expected to yield nothing new.
	NoPagination int
}

func executeSearch(providers []searchProvider, query string, page, limit int, delay, timeout time.Duration) searchOutcome {
	out := searchOutcome{Providers: make([]string, 0, len(providers))}
	seen := map[string]bool{}
	for i, p := range providers {
		if i > 0 && delay > 0 {
			time.Sleep(delay)
		}
		out.Providers = append(out.Providers, p.ID)
		results, err := searchProviderWithTimeout(p, query, page, timeout)
		if err != nil {
			if errors.Is(err, grabber.ErrSearchNoPagination) {
				out.NoPagination++
				out.Errors = append(out.Errors, fmt.Sprintf("%s: %s (page %d unavailable, only page 1 exists)", p.ID, err, page))
				continue
			}
			out.Errors = append(out.Errors, fmt.Sprintf("%s: %s", p.ID, err))
			continue
		}
		for _, r := range results {
			if seen[r.URL] {
				continue
			}
			seen[r.URL] = true
			out.Results = append(out.Results, r)
			if len(out.Results) >= limit {
				return out
			}
		}
	}
	return out
}

// buildSearchProviders combines native searchers with enabled profiles and
// applies the --site/--family/--language filters.
func buildSearchProviders(set *profile.Set) []searchProvider {
	var out []searchProvider
	for _, ns := range grabber.NativeSearchers() {
		p := searchProvider{ID: ns.ID, Name: ns.Name, Family: "native", Search: ns.SearchFunc}
		if len(ns.Languages) > 0 {
			p.Language = ns.Languages[0]
		}
		if !searchFilterMatch(p) {
			continue
		}
		out = append(out, p)
	}
	for _, prof := range set.Enabled() {
		p := searchProvider{
			ID:       prof.ID,
			Name:     prof.Metadata.Name,
			Family:   prof.Family,
			Language: prof.Metadata.Language,
			Search: func(pr profile.Profile) func(string, int) ([]grabber.SearchResult, error) {
				return func(query string, page int) ([]grabber.SearchResult, error) {
					adapter := grabber.NewProfileAdapterForProfile(&grabber.Grabber{
						URL:      pr.BaseURL,
						Settings: &grabber.Settings{},
					}, pr)
					return adapter.Search(query, page)
				}
			}(prof),
		}
		if !searchFilterMatch(p) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func searchFilterMatch(p searchProvider) bool {
	if searchSite != "" {
		s := strings.ToLower(strings.TrimSpace(searchSite))
		if !strings.EqualFold(p.ID, s) &&
			!strings.EqualFold(p.Name, searchSite) &&
			!strings.Contains(strings.ToLower(p.Name), s) {
			return false
		}
	}
	if searchFamily != "" && !strings.EqualFold(p.Family, searchFamily) {
		return false
	}
	if searchLang != "" && !strings.HasPrefix(strings.ToLower(p.Language), strings.ToLower(searchLang)) {
		return false
	}
	return true
}

func searchProviderWithTimeout(p searchProvider, query string, page int, timeout time.Duration) ([]grabber.SearchResult, error) {
	type outcome struct {
		results []grabber.SearchResult
		err     error
	}
	ch := make(chan outcome, 1)
	go func() {
		results, err := p.Search(query, page)
		ch <- outcome{results, err}
	}()
	select {
	case o := <-ch:
		return o.results, o.err
	case <-time.After(timeout):
		// The provider's own HTTP timeout is shorter than this aggregate bound,
		// so the goroutine terminates on its own; the buffered channel keeps it
		// from blocking on send.
		return nil, fmt.Errorf("timed out after %s", timeout)
	}
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func init() {
	searchCmd.Flags().StringVar(&searchSite, "site", "", "only this provider id/name or profile host")
	searchCmd.Flags().StringVar(&searchFamily, "family", "", "only providers of this family (native, madara, mangareader, mangathemesia)")
	searchCmd.Flags().StringVarP(&searchLang, "language", "l", "", "only providers whose language starts with this code")
	searchCmd.Flags().IntVar(&searchPage, "page", 1, "result page (1-100)")
	searchCmd.Flags().IntVarP(&searchMax, "limit", "n", 40, "maximum combined results")
	searchCmd.Flags().BoolVar(&searchOutJSON, "json", false, "output JSON")
	searchCmd.Flags().DurationVar(&searchDelay, "delay", time.Second, "delay between providers to respect rate limits")
	searchCmd.Flags().DurationVar(&searchTimeout, "timeout", 25*time.Second, "per-provider timeout")
	rootCmd.AddCommand(searchCmd)
}
