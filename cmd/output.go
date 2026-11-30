// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import "strings"

// cleanText strips C0/C1 control characters (including ESC/ANSI sequences) from
// text that came from the network or from a third-party catalog, so terminal
// output cannot be rewritten by a hostile site title.
func cleanText(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' || r == ' ' || r >= 0x20 && r != 0x7f && (r < 0x80 || r > 0x9f) {
			return r
		}
		return -1
	}, s)
}
