// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/spf13/cobra"
)

var sitesJSON bool

var sitesCmd = &cobra.Command{
	Use:   "sites",
	Short: "List the built-in site adapters in identification order",
	Long: `List the adapters compiled into this binary, in the exact order used to
identify a URL. The list is static: it does not consult the catalog and does
not make network requests.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		adapters := grabber.Adapters()
		if sitesJSON {
			type row struct {
				Order   int      `json:"order"`
				ID      string   `json:"id"`
				Name    string   `json:"name"`
				Mode    string   `json:"mode"`
				Domains []string `json:"domains,omitempty"`
			}
			out := make([]row, 0, len(adapters))
			for i, a := range adapters {
				out = append(out, row{Order: i + 1, ID: a.ID, Name: a.Name, Mode: a.Mode, Domains: a.Domains})
			}
			return json.NewEncoder(os.Stdout).Encode(struct {
				Count    int   `json:"count"`
				Adapters []row `json:"adapters"`
			}{Count: len(out), Adapters: out})
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "#\tID\tMODE\tDOMAINS\tNAME")
		for i, a := range adapters {
			domains := strings.Join(a.Domains, ",")
			if domains == "" {
				domains = "-"
			}
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", i+1, a.ID, a.Mode, domains, a.Name)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
		fmt.Printf("\n%d adapters\n", len(adapters))
		return nil
	},
}

func init() {
	sitesCmd.Flags().BoolVar(&sitesJSON, "json", false, "output JSON")
	rootCmd.AddCommand(sitesCmd)
}
