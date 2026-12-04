package packer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// The Windows re-acceptance run found that a subdirectory template
// (`-t '{{.Series}}/{{.Number}}'`) failed because the parent directory was
// never created. Both packers must create it.
func TestArchiveCBZCreatesSubdirectoryFromTemplate(t *testing.T) {
	dir := t.TempDir()
	filename := filepath.Join(dir, "My Series", "1.cbz")

	files := []File{{Name: "001.jpg", Data: []byte("page one")}}
	if err := ArchiveCBZ(context.Background(), filename, files, nil); err != nil {
		t.Fatalf("subdirectory template must work: %v", err)
	}
	if _, err := os.Stat(filename); err != nil {
		t.Fatalf("archive not created: %v", err)
	}
}

func TestSaveRawCreatesSubdirectoryFromTemplate(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "My Series", "1")

	files := []File{{Name: "001.jpg", Data: []byte("page one")}}
	if err := SaveRaw(context.Background(), target, files, nil); err != nil {
		t.Fatalf("subdirectory template must work for raw output: %v", err)
	}
	entries, err := os.ReadDir(target)
	if err != nil || len(entries) != 1 {
		t.Fatalf("raw output not written: %v (entries %d)", err, len(entries))
	}
}
