// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"testing"

	"github.com/spf13/cobra"
)

// newInitFlagsCommand mirrors the flags cmd/root.go registers before it calls
// Site.InitFlags. grabber cannot import cmd (import cycle), so the flag set is
// rebuilt here with the same names and defaults.
func newInitFlagsCommand(t *testing.T) *cobra.Command {
	t.Helper()
	cmd := &cobra.Command{Use: "test"}
	flags := cmd.Flags()
	flags.Uint8("concurrency", 5, "")
	flags.Uint8("concurrency-pages", 10, "")
	flags.String("language", "", "")
	flags.String("scanlator", "", "")
	flags.String("filename-template", "", "")
	flags.Uint8("retry", 1, "")
	flags.String("format", "cbz", "")
	flags.String("convert-images", "none", "")
	return cmd
}

func setTestFlag(t *testing.T, cmd *cobra.Command, name, value string) {
	t.Helper()
	if err := cmd.Flags().Set(name, value); err != nil {
		t.Fatalf("set --%s=%s: %v", name, value, err)
	}
}

// TestInitFlagsClampsZeroConcurrency locks the M1 no-deadlock contract: a zero
// chapter/page concurrency would size the downloader's semaphore channels with
// 0 slots (unbuffered) while the launch loop fills them before any worker
// drains, so InitFlags floors them at 1. --retry 0 is left untouched because
// there 0 is a meaningful "do not retry".
func TestInitFlagsClampsZeroConcurrency(t *testing.T) {
	cases := []struct {
		name                                 string
		chapters, pages, retry               string
		wantChapters, wantPages, wantRetries uint8
	}{
		{"zero floors to one", "0", "0", "0", 1, 1, 0},
		{"in range is untouched", "3", "7", "2", 3, 7, 2},
		{"above cap clamps to cap", "9", "11", "9", 5, 10, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := &Grabber{Settings: &Settings{}}
			cmd := newInitFlagsCommand(t)
			setTestFlag(t, cmd, "concurrency", tc.chapters)
			setTestFlag(t, cmd, "concurrency-pages", tc.pages)
			setTestFlag(t, cmd, "retry", tc.retry)

			g.InitFlags(cmd)

			want := MaxConcurrency{Chapters: tc.wantChapters, Pages: tc.wantPages}
			if got := g.GetMaxConcurrency(); got != want {
				t.Fatalf("MaxConcurrency = %+v, want %+v (0 would deadlock the downloader)", got, want)
			}
			if got := g.GetRetries(); got != tc.wantRetries {
				t.Fatalf("Retries = %d, want %d (--retry 0 disables retrying)", got, tc.wantRetries)
			}
		})
	}
}
