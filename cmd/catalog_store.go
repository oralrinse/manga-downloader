// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/elboletaire/manga-downloader/catalog"
	"github.com/spf13/cobra"
)

var (
	storeInstallFile string
	storeInstallSHA  string
	storeDir         string
	storeJSON        bool
)

func openStore() *catalog.Store {
	if storeDir != "" {
		return catalog.NewStore(storeDir)
	}
	return catalog.NewStore(catalog.DefaultStoreDir())
}

var catalogInstallCmd = &cobra.Command{
	Use:   "install --file <snapshot.json.gz>",
	Short: "Install a MangaResources snapshot (verified, atomic, keeps 3 versions)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if storeInstallFile == "" {
			return fmt.Errorf("--file is required")
		}
		store := openStore()
		snap, err := store.Install(storeInstallFile, storeInstallSHA)
		if err != nil {
			return err
		}
		fmt.Printf("installed %s\nsites=%d rules=%d repos=%d schema=v%d\ndir=%s\n",
			snap.Digest, snap.Sites, snap.Rules, snap.Repos, snap.SchemaVersion, store.Dir)
		return nil
	},
}

var catalogRollbackCmd = &cobra.Command{
	Use:   "rollback",
	Short: "Switch back to the previously installed snapshot",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		snap, err := openStore().Rollback()
		if err != nil {
			return err
		}
		fmt.Printf("rolled back to %s (sites=%d installed %s)\n", snap.Digest, snap.Sites, snap.InstalledAt.Format("2006-01-02 15:04"))
		return nil
	},
}

var catalogHistoryCmd = &cobra.Command{
	Use:   "history",
	Short: "List retained snapshots, newest first",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		snaps, err := openStore().History()
		if err != nil {
			return err
		}
		if storeJSON {
			return json.NewEncoder(os.Stdout).Encode(snaps)
		}
		if len(snaps) == 0 {
			fmt.Println("no installed snapshots (using the embedded catalog)")
			return nil
		}
		w := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
		fmt.Fprintln(w, "INSTALLED\tSCHEMA\tSITES\tRULES\tDIGEST")
		for _, s := range snaps {
			fmt.Fprintf(w, "%s\tv%d\t%d\t%d\t%s\n", s.InstalledAt.Format("2006-01-02 15:04"), s.SchemaVersion, s.Sites, s.Rules, s.Digest)
		}
		return w.Flush()
	},
}

func init() {
	catalogInstallCmd.Flags().StringVar(&storeInstallFile, "file", "", "snapshot file (.json or .json.gz)")
	catalogInstallCmd.Flags().StringVar(&storeInstallSHA, "sha256", "", "expected decompressed SHA-256")
	catalogInstallCmd.Flags().StringVar(&storeDir, "store", "", "store directory (default: user config dir)")
	catalogRollbackCmd.Flags().StringVar(&storeDir, "store", "", "store directory (default: user config dir)")
	catalogHistoryCmd.Flags().StringVar(&storeDir, "store", "", "store directory (default: user config dir)")
	catalogHistoryCmd.Flags().BoolVar(&storeJSON, "json", false, "output JSON")
	catalogCmd.AddCommand(catalogInstallCmd, catalogRollbackCmd, catalogHistoryCmd)
}
