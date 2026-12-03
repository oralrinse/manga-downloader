// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/elboletaire/manga-downloader/profile"
	"github.com/spf13/cobra"
)

var (
	profilesFile    string
	profilesJSON    bool
	profilesFamily  string
	profilesEnabled bool
	profilesLimit   int
	profilesSHA     string
)

var profilesCmd = &cobra.Command{
	Use:   "profiles",
	Short: "Inspect declarative site profiles (candidates and enabled ones)",
	Long: `Inspect the constrained declarative profiles used by the generic family
adapters. Profiles only describe selectors and limits; they cannot execute code.

Candidates are shipped disabled: authorization and verification must be recorded
before a profile can be enabled.`,
}

var profilesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List profiles with family, authorization and verification state",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		set, err := loadProfiles()
		if err != nil {
			return err
		}
		var rows []profile.Profile
		for _, p := range set.Profiles {
			if profilesFamily != "" && p.Family != profilesFamily {
				continue
			}
			if profilesEnabled && !p.Enabled {
				continue
			}
			rows = append(rows, p)
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
		if profilesLimit > 0 && len(rows) > profilesLimit {
			rows = rows[:profilesLimit]
		}
		if profilesJSON {
			return json.NewEncoder(os.Stdout).Encode(map[string]any{
				"schema_version":   set.SchemaVersion,
				"generated_at":     set.GeneratedAt,
				"digest":           set.Digest,
				"overlay_path":     set.OverlayPath,
				"overlay_digest":   set.OverlayDigest,
				"overlay_profiles": set.OverlayProfiles,
				"count":            len(rows),
				"profiles":         rows,
			})
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tFAMILY\tENABLED\tAUTH\tVERIFY\tDOMAINS\tNAME")
		for _, p := range rows {
			fmt.Fprintf(w, "%s\t%s\t%t\t%s\t%s\t%s\t%s\n", p.ID, p.Family, p.Enabled,
				p.AuthorizationStatus, p.VerificationStatus, cleanText(strings.Join(p.Domains, ",")), cleanText(p.Metadata.Name))
		}
		w.Flush()
		st := set.Stats()
		fmt.Printf("\n%d profiles (%d enabled, %d verified) · schema v%d · %s\n",
			st.Total, st.Enabled, st.Verified, set.SchemaVersion, shortDigest(set.Digest))
		if set.OverlayProfiles > 0 {
			fmt.Printf("local store: %s (%d decisions, digest %s)\n", set.OverlayPath, set.OverlayProfiles, shortDigest(set.OverlayDigest))
		}
		return nil
	},
}

var profilesShowCmd = &cobra.Command{
	Use:   "show <profile_id>",
	Short: "Show one profile including provenance and limits",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		set, err := loadProfiles()
		if err != nil {
			return err
		}
		p, ok := set.Find(args[0])
		if !ok {
			return fmt.Errorf("profile %q not found", args[0])
		}
		if profilesJSON {
			return json.NewEncoder(os.Stdout).Encode(p)
		}
		fmt.Printf("id           %s\n", p.ID)
		fmt.Printf("family       %s\n", p.Family)
		fmt.Printf("domains      %s\n", cleanText(strings.Join(p.Domains, ", ")))
		fmt.Printf("base_url     %s\n", cleanText(p.BaseURL))
		fmt.Printf("name         %s\n", cleanText(p.Metadata.Name))
		fmt.Printf("language     %s\n", cleanText(p.Metadata.Language))
		fmt.Printf("license      %s\n", cleanText(p.License))
		fmt.Printf("auth         %s\n", p.AuthorizationStatus)
		fmt.Printf("verified     %s\n", p.VerificationStatus)
		fmt.Printf("enabled      %t\n", p.Enabled)
		fmt.Printf("limits       chapters=%d pages=%d images=%d body=%d timeout=%ds redirects=%d\n",
			p.Limits.MaxChapters, p.Limits.MaxPages, p.Limits.MaxImages, p.Limits.MaxBodyBytes, p.Limits.TimeoutSeconds, p.Limits.MaxRedirects)
		if set.OverlayProfiles > 0 {
			fmt.Printf("overlay      %s\n", set.OverlayPath)
		}
		fmt.Printf("repos        %s\n", cleanText(strings.Join(p.Provenance.Repos, ", ")))
		if len(p.Provenance.Files) > 0 {
			fmt.Printf("files        %s\n", cleanText(strings.Join(p.Provenance.Files, ", ")))
		}
		return nil
	},
}

var profilesValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate a profile bundle (schema, domains, security constraints)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		set, err := loadProfiles()
		if err != nil {
			return err
		}
		if profilesSHA != "" && !strings.EqualFold(profilesSHA, set.Digest) {
			return fmt.Errorf("digest mismatch: bundle is %s", set.Digest)
		}
		st := set.Stats()
		fmt.Printf("schema       v%d\n", set.SchemaVersion)
		fmt.Printf("generated    %s\n", set.GeneratedAt)
		fmt.Printf("digest       %s\n", set.Digest)
		fmt.Printf("profiles     %d (%d enabled, %d verified)\n", st.Total, st.Enabled, st.Verified)
		if set.OverlayProfiles > 0 {
			fmt.Printf("overlay      %s (%d decisions, digest %s)\n", set.OverlayPath, set.OverlayProfiles, set.OverlayDigest)
		}
		printCounts("family", st.ByFamily)
		printCounts("auth", st.ByAuth)
		printCounts("verified", st.ByVerify)
		return nil
	},
}

func loadProfiles() (*profile.Set, error) {
	if profilesFile != "" {
		return profile.LoadFile(profilesFile)
	}
	return profile.Active()
}

func init() {
	profilesCmd.PersistentFlags().StringVar(&profilesFile, "file", "", "profile bundle to load (default: embedded)")
	profilesCmd.PersistentFlags().BoolVar(&profilesJSON, "json", false, "output JSON")
	profilesListCmd.Flags().StringVar(&profilesFamily, "family", "", "filter by family (madara, mangareader, mangathemesia)")
	profilesListCmd.Flags().BoolVar(&profilesEnabled, "enabled", false, "only enabled profiles")
	profilesListCmd.Flags().IntVar(&profilesLimit, "limit", 0, "maximum rows (0 = all)")
	profilesValidateCmd.Flags().StringVar(&profilesSHA, "sha256", "", "fail unless the payload digest matches")
	profilesCmd.AddCommand(profilesListCmd, profilesShowCmd, profilesValidateCmd)
	rootCmd.AddCommand(profilesCmd)
}
