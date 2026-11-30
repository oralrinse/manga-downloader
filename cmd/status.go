// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/profile"
	"github.com/spf13/cobra"
)

var statusJSON bool

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show what this build can actually do (catalog, profiles, adapters)",
	Long: `Show truthful capability counters.

A catalog site is metadata, not a supported site. A profile is a candidate until
it is verified and explicitly enabled. Only native adapters and enabled profiles
can identify and download.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := loadCatalog()
		if err != nil {
			return err
		}
		set, err := profile.Active()
		if err != nil {
			return err
		}
		adapters := grabber.Adapters()
		nativeSearchers := grabber.NativeSearchers()
		enabledProfiles := len(set.Enabled())
		searchable := len(nativeSearchers) + enabledProfiles
		out := map[string]any{
			"catalog": map[string]any{
				"schema_version": c.SchemaVersion,
				"digest":         c.Digest,
				"sites":          len(c.Sites),
				"rules":          len(c.Rules),
				"repos":          len(c.Repos),
			},
			"adapters": map[string]any{
				"total":          len(adapters),
				"native":         countMode(adapters, ""),
				"declarative":    countMode(adapters, "declarative"),
				"identification": "native adapters first, generic profiles appended last",
			},
			"profiles": map[string]any{
				"schema_version": set.SchemaVersion,
				"digest":         set.Digest,
				"total":          len(set.Profiles),
				"enabled":        enabledProfiles,
				"verified":       set.Stats().Verified,
				"overlay_path":   set.OverlayPath,
				"overlay_digest": set.OverlayDigest,
			},
			"search": map[string]any{
				"native_searchers": len(nativeSearchers),
				"enabled_profiles": enabledProfiles,
				"searchable_sites": searchable,
				"note":             "search aggregates built-in native searchers and enabled, verified profiles",
			},
		}
		if statusJSON {
			return json.NewEncoder(os.Stdout).Encode(out)
		}
		fmt.Printf("catalog      %d sites, %d rules, %d repos (schema v%d)\n",
			len(c.Sites), len(c.Rules), len(c.Repos), c.SchemaVersion)
		fmt.Printf("adapters     %d total (%d native, %d declarative families)\n",
			len(adapters), countMode(adapters, ""), countMode(adapters, "declarative"))
		fmt.Printf("profiles     %d total, %d verified, %d enabled\n",
			len(set.Profiles), set.Stats().Verified, enabledProfiles)
		fmt.Printf("search       %d site(s): %d native searcher(s), %d enabled profile(s)\n",
			searchable, len(nativeSearchers), enabledProfiles)
		fmt.Println("download     native adapters + enabled profiles only; catalog entries are not download targets")
		return nil
	},
}

func countMode(adapters []grabber.Adapter, mode string) int {
	n := 0
	for _, a := range adapters {
		if mode == "" && a.Mode != "declarative" {
			n++
		} else if mode != "" && a.Mode == mode {
			n++
		}
	}
	return n
}

func init() {
	statusCmd.Flags().BoolVar(&statusJSON, "json", false, "output JSON")
	rootCmd.AddCommand(statusCmd)
}
