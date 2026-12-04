package packer

import (
	"strings"
	"testing"
)

// The Windows acceptance run proved that a template's *literal* text bypassed
// sanitisation: `-t '{{.Series}} 😀 :*? {{.Number}}'` reached file creation
// with a colon and a question mark and failed there, leaving a zero-byte
// residue. Only the substituted parts used to be sanitised.
func TestFilenameTemplateSanitisesLiteralText(t *testing.T) {
	parts := FilenameTemplateParts{Series: "One Piece", Number: "1", Title: "Romance Dawn"}
	got, err := NewFilenameFromTemplate(`{{.Series}} 😀 :*? {{.Number}}`, parts)
	if err != nil {
		t.Fatalf("template must render: %v", err)
	}
	for _, illegal := range []string{":", "*", "?", "<", ">", "|", `"`, `\`} {
		if strings.Contains(got, illegal) {
			t.Fatalf("rendered name %q still contains %q", got, illegal)
		}
	}
	if strings.Contains(got, "..") {
		t.Fatalf("rendered name must not contain a parent reference: %q", got)
	}
	if !strings.HasPrefix(got, "One Piece") {
		t.Fatalf("the substituted series must survive sanitisation: %q", got)
	}
}

func TestSanitizeFilenamePathKeepsSubdirectories(t *testing.T) {
	got := SanitizeFilenamePath("Series: Sub/Chapter 1: Start")
	if got != "Series; Sub/Chapter 1; Start" {
		t.Fatalf("subdirectory template mangled: %q", got)
	}
}

func TestSanitizeFilenamePathDropsEscapes(t *testing.T) {
	for _, rendered := range []string{"../../etc/passwd", `..\..\windows\system32`, "..", "."} {
		got := SanitizeFilenamePath(rendered)
		if strings.HasPrefix(got, "/") || strings.Contains(got, "..") {
			t.Fatalf("%q escaped the output directory as %q", rendered, got)
		}
		if got == "" {
			t.Fatalf("%q produced an empty name", rendered)
		}
	}
}

func TestSanitizeFilenamePathFallsBackWhenEverythingIsIllegal(t *testing.T) {
	if got := SanitizeFilenamePath("::::"); got == "" {
		t.Fatal("an all-illegal template must still produce a name")
	}
}
