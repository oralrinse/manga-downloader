// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"strings"
	"testing"
)

// TestSanitizeFilenameIndependent is an audit regression: titles come from
// remote HTML, so they must never be able to escape the output directory or
// break file creation.
func TestSanitizeFilenameIndependent(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"One Piece", "One Piece"},
		{"../../etc/passwd", ".._.._etc_passwd"},
		{`C:\Windows\system32`, "C;_Windows_system32"},
		{"a\x00b\x07c", "abc"},
		{"trailing...", "trailing"},
		{"trailing  ", "trailing"},
		{"chapter: 1?", "chapter; 1¿"},
		{`he said "hi"`, "he said 'hi'"},
	}
	for _, c := range cases {
		got := SanitizeFilename(c.in)
		if got != c.want {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", c.in, got, c.want)
		}
		if strings.ContainsAny(got, "/\\") {
			t.Errorf("SanitizeFilename(%q) still contains a path separator: %q", c.in, got)
		}
	}
}
