// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/elboletaire/manga-downloader/catalog"
	"github.com/spf13/cobra"
)

var catalogPath string

var catalogCmd = &cobra.Command{
	Use:   "catalog",
	Short: "Browse the offline MangaResources catalog (metadata only)",
	Long: `Browse the read-only catalog snapshot shipped with this binary.

The catalog is metadata extracted from public repositories: site names, public
home pages, languages, ecosystems and provenance. It never contains rule source
code and it never triggers a network request. Use --catalog to point at a newer
snapshot exported by MangaResources (catalog-v1.json or .json.gz).`,
}

var catalogStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show catalog size, status and ecosystem distribution",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := loadCatalog()
		if err != nil {
			return err
		}
		st := c.Stats()
		fmt.Printf("schema      v%d\n", st.SchemaVersion)
		fmt.Printf("generated   %s\n", st.GeneratedAt)
		fmt.Printf("digest      %s\n", st.Digest)
		fmt.Printf("sites       %d (general %d, adult %d, unknown %d)\n",
			st.Sites, st.ByContent[catalog.ContentGeneral], st.ByContent[catalog.ContentAdult],
			st.ByContent[catalog.ContentUnknown])
		fmt.Printf("rules       %d\n", st.Rules)
		fmt.Printf("repos       %d\n", st.Repos)
		printCounts("content", st.ByContent)
		// The snapshot is generated upstream and carries the NSFW boolean, not a
		// verified content rating, so say where these numbers come from. `sites`
		// is the other view: it reads the verification matrix instead.
		fmt.Printf("content src upstream NSFW label unless the snapshot states a rating\n")
		fmt.Printf("nsfw        %d (kept verbatim; `sites` shows the verification-matrix rating)\n", st.NSFW)
		printCounts("access", st.ByAccess)
		printCounts("age gate", st.ByAgeGate)
		printCounts("status", st.ByStatus)
		printCounts("ecosystem", st.ByEcosystem)
		printCounts("language", st.ByLanguage)
		printCounts("rule ecosystem", st.ByRuleEco)
		return nil
	},
}

var (
	searchLanguage  string
	searchEcosystem string
	searchStatus    string
	searchRatings   []string
	searchNSFW      bool
	searchUnknown   bool
	searchLimit     int
	searchJSON      bool
)

var catalogSearchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search catalog sites by name, domain or language",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := loadCatalog()
		if err != nil {
			return err
		}
		query := ""
		if len(args) == 1 {
			query = args[0]
		}
		sites := c.Search(catalog.Filter{
			Query:          query,
			Language:       searchLanguage,
			Ecosystem:      searchEcosystem,
			Status:         searchStatus,
			ContentRatings: searchRatings,
			IncludeUnknown: searchUnknown,
			IncludeNSFW:    searchNSFW,
			Limit:          searchLimit,
		})
		if searchJSON {
			return json.NewEncoder(os.Stdout).Encode(struct {
				Count int            `json:"count"`
				Sites []catalog.Site `json:"sites"`
			}{Count: len(sites), Sites: sites})
		}
		if len(sites) == 0 {
			fmt.Println("no matches")
			return nil
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tNAME\tDOMAIN\tLANG\tECOSYSTEM\tCONTENT\tACCESS\tSTATUS")
		for _, s := range sites {
			name := catalog.Sanitize(s.Name, 48)
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				s.ID, name, s.Domain, s.Language, s.PrimaryEcosystem,
				s.ContentRating, s.AccessStatus, s.Status)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
		fmt.Printf("\n%d result(s)\n", len(sites))
		return nil
	},
}

var catalogShowJSON bool

var catalogShowCmd = &cobra.Command{
	Use:   "show <id|domain|url>",
	Short: "Show one catalog site with its provenance",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := loadCatalog()
		if err != nil {
			return err
		}
		arg := strings.TrimSpace(args[0])
		var sites []catalog.Site
		if s, ok := c.ByID(arg); ok {
			sites = []catalog.Site{s}
		} else {
			sites = c.ByDomain(arg)
		}
		if len(sites) == 0 {
			return fmt.Errorf("no catalog entry for %q", arg)
		}
		if catalogShowJSON {
			return json.NewEncoder(os.Stdout).Encode(sites)
		}
		for i, s := range sites {
			if i > 0 {
				fmt.Println(strings.Repeat("-", 60))
			}
			printSite(s)
		}
		fmt.Println("\nmetadata only: no rule file was read or executed")
		return nil
	},
}

var catalogValidateSHA string

var catalogValidateCmd = &cobra.Command{
	Use:   "validate [file]",
	Short: "Validate a catalog snapshot and print its digest",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var c *catalog.Catalog
		var err error
		if len(args) == 1 {
			c, err = catalog.LoadFile(args[0])
		} else {
			c, err = loadCatalog()
		}
		if err != nil {
			return err
		}
		if catalogValidateSHA != "" && !strings.EqualFold(strings.TrimSpace(catalogValidateSHA), c.Digest) {
			return fmt.Errorf("sha256 mismatch: snapshot=%s expected=%s", c.Digest, catalogValidateSHA)
		}
		fmt.Printf("OK schema=v%d sites=%d rules=%d repos=%d\nsha256=%s\n",
			c.SchemaVersion, len(c.Sites), len(c.Rules), len(c.Repos), c.Digest)
		return nil
	},
}

func loadCatalog() (*catalog.Catalog, error) {
	if strings.TrimSpace(catalogPath) != "" {
		return catalog.LoadFile(catalogPath)
	}
	return catalog.NewStore(catalog.DefaultStoreDir()).Current()
}

func printCounts(label string, counts map[string]int) {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) == 0 {
		return
	}
	fmt.Printf("%-14s", label)
	for _, k := range keys {
		fmt.Printf(" %s=%d", catalog.Sanitize(k, 32), counts[k])
	}
	fmt.Println()
}

func printSite(s catalog.Site) {
	fmt.Printf("id           %s\n", s.ID)
	fmt.Printf("name         %s\n", catalog.Sanitize(s.Name, 200))
	fmt.Printf("url          %s\n", s.URL)
	fmt.Printf("domain       %s (base %s)\n", s.Domain, s.BaseDomain)
	fmt.Printf("language     %s %v\n", s.Language, s.Languages)
	fmt.Printf("region       %s\n", s.Region)
	fmt.Printf("category     %s\n", s.Category)
	fmt.Printf("ecosystem    %s %v\n", s.PrimaryEcosystem, s.Ecosystems)
	fmt.Printf("content      %s (upstream nsfw=%t)\n", s.ContentRating, s.NSFW)
	fmt.Printf("age gate     %s\n", s.AgeGate)
	fmt.Printf("access       %s\n", s.AccessStatus)
	status := s.Status
	if s.HTTPStatus != nil {
		status = fmt.Sprintf("%s (HTTP %d)", status, *s.HTTPStatus)
	}
	fmt.Printf("status       %s\n", status)
	if s.CheckedAt != "" {
		fmt.Printf("checked      %s\n", s.CheckedAt)
	}
	fmt.Printf("repos        %s\n", strings.Join(s.Repos, ", "))
	if len(s.Files) > 0 {
		fmt.Printf("files        %s\n", strings.Join(s.Files, ", "))
	}
	_ = tabwriter.NewWriter
}

func init() {
	catalogCmd.PersistentFlags().StringVar(&catalogPath, "catalog", "",
		"catalog snapshot to load (default: snapshot embedded in the binary)")
	catalogSearchCmd.Flags().StringVarP(&searchLanguage, "language", "l", "", "filter by language code (prefix match not supported)")
	catalogSearchCmd.Flags().StringVarP(&searchEcosystem, "ecosystem", "e", "", "filter by ecosystem (mihon, venera, kotatsu, ...)")
	catalogSearchCmd.Flags().StringVarP(&searchStatus, "status", "s", "", "filter by check status (ok, error, captcha, ...)")
	catalogSearchCmd.Flags().StringSliceVar(&searchRatings, "content-rating", nil,
		"limit results to GENERAL, TEEN, ADULT or UNKNOWN (repeatable or comma separated; default: all)")
	catalogSearchCmd.Flags().BoolVar(&searchUnknown, "include-unknown", true,
		"keep UNKNOWN-classified sites when --content-rating names concrete classes")
	catalogSearchCmd.Flags().BoolVar(&searchNSFW, "nsfw", false,
		"deprecated: adult sites are included by default; kept so old invocations keep working")
	catalogSearchCmd.Flags().IntVarP(&searchLimit, "limit", "n", 20, "maximum number of results (max 200)")
	catalogSearchCmd.Flags().BoolVar(&searchJSON, "json", false, "output JSON")
	catalogShowCmd.Flags().BoolVar(&catalogShowJSON, "json", false, "output JSON")
	catalogValidateCmd.Flags().StringVar(&catalogValidateSHA, "sha256", "", "fail unless the payload digest matches this hex digest")

	catalogCmd.AddCommand(catalogStatsCmd, catalogSearchCmd, catalogShowCmd, catalogValidateCmd)
	rootCmd.AddCommand(catalogCmd)
}
