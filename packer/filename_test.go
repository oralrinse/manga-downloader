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

// TestSanitizeFilenameWindowsIllegal covers the characters Windows rejects but
// POSIX accepts. A title like "Re:Zero *" or "A|B" used to produce a name that
// only failed on Windows, which is the worst kind of platform-specific bug.
func TestSanitizeFilenameWindowsIllegal(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Re:Zero *", "Re;Zero _"},
		{"A|B", "A_B"},
		{"x < y > z", "x _ y _ z"},
		{"a*b*c", "a_b_c"},
	}
	for _, c := range cases {
		if got := SanitizeFilename(c.in); got != c.want {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestSanitizeFilenameReservedDeviceNames keeps the Windows device names from
// becoming a hard failure at file creation time: "CON", "NUL", "COM1" are
// devices even when they carry an extension.
func TestSanitizeFilenameReservedDeviceNames(t *testing.T) {
	cases := []struct{ in, want string }{
		{"CON", "_CON"},
		{"con", "_con"},
		{"NUL", "_NUL"},
		{"COM1", "_COM1"},
		{"LPT9", "_LPT9"},
		{"aux.", "_aux"},
		{"CONSOLE", "CONSOLE"},
		{"COM10", "COM10"},
	}
	for _, c := range cases {
		if got := SanitizeFilename(c.in); got != c.want {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestSanitizeFilenameNeverEmpty: a title that is nothing but control
// characters must still produce something the caller can write.
func TestSanitizeFilenameNeverEmpty(t *testing.T) {
	for _, in := range []string{"\x00\x01\x02", "\x7f", "   ", "..."} {
		if got := SanitizeFilename(in); got == "" {
			t.Errorf("SanitizeFilename(%q) returned an empty name", in)
		}
	}
}
