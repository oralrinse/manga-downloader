// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import "testing"

func TestCleanText(t *testing.T) {
	cases := map[string]string{
		"plain title":           "plain title",
		"\x1b[31mred\x1b[0m":    "[31mred[0m",
		"bell\x07 and null\x00": "bell and null",
		"line\nbreak":           "linebreak",
		"tab\tkept":             "tab\tkept",
		"中文 站点":                 "中文 站点",
	}
	for in, want := range cases {
		if got := cleanText(in); got != want {
			t.Fatalf("cleanText(%q) = %q, want %q", in, got, want)
		}
	}
}
