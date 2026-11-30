// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// partFiles returns every leftover temp file ArchiveCBZ may have created in dir.
func partFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if strings.Contains(e.Name(), ".part-") {
			out = append(out, e.Name())
		}
	}
	return out
}

// TestArchiveCBZAtomicPublish checks that a successful pack leaves only the
// final archive (no temp file) and that the archive is readable end to end.
func TestArchiveCBZAtomicPublish(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Chapter 1.cbz")
	files := []File{
		{Name: "001.jpg", Data: []byte("one")},
		{Name: "Chapter 1/002.jpg", Data: []byte("two")},
	}
	pages := 0
	if err := ArchiveCBZ(context.Background(), target, files, func(page, progress int) { pages += page }); err != nil {
		t.Fatalf("ArchiveCBZ: %v", err)
	}
	if pages != 2 {
		t.Errorf("progress calls = %d, want 2", pages)
	}
	if leftover := partFiles(t, dir); len(leftover) != 0 {
		t.Errorf("temp files left behind: %v", leftover)
	}

	zr, err := zip.OpenReader(target)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	defer zr.Close()
	if len(zr.File) != 2 {
		t.Fatalf("entries = %d, want 2", len(zr.File))
	}
	got := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open entry %s: %v", f.Name, err)
		}
		buf := make([]byte, 16)
		n, _ := rc.Read(buf)
		rc.Close()
		got[f.Name] = string(buf[:n])
	}
	if got["Chapter 1/002.jpg"] != "two" {
		t.Errorf("entry content = %q, want %q", got["Chapter 1/002.jpg"], "two")
	}
}

// TestArchiveCBZNoClobber is the A27 contract: an existing archive is never
// overwritten, and a failed publish leaves neither a partial archive nor a
// temp file behind.
func TestArchiveCBZNoClobber(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Chapter 1.cbz")
	const original = "already here"
	if err := os.WriteFile(target, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}

	err := ArchiveCBZ(context.Background(), target, []File{{Name: "001.jpg", Data: []byte("new")}}, func(int, int) {})
	if err == nil {
		t.Fatal("ArchiveCBZ succeeded despite an existing target")
	}
	if !os.IsExist(err) {
		t.Errorf("error = %v, want os.IsExist", err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != original {
		t.Errorf("existing archive was modified: %q", data)
	}
	if leftover := partFiles(t, dir); len(leftover) != 0 {
		t.Errorf("temp files left behind: %v", leftover)
	}
}

// TestArchiveCBZFileMode locks the published archive to 0644. Chmod does not
// honour the umask, so 0666 (the pre-M1 value) made every downloaded CBZ
// world-writable (P12 D-38). Skipped where the filesystem cannot represent
// Unix modes (e.g. a Windows DrvFs mount).
func TestArchiveCBZFileMode(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "mode.cbz")
	if err := ArchiveCBZ(context.Background(), target, []File{{Name: "001.jpg", Data: []byte("x")}}, func(int, int) {}); err != nil {
		t.Fatalf("ArchiveCBZ: %v", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() == 0o777 || info.Mode().Perm()&0o022 != 0 {
		t.Skipf("filesystem reports mode %v (no Unix permissions here)", info.Mode().Perm())
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Errorf("archive mode = %o, want 644", got)
	}
}

// TestArchiveCBZRejectsUnsafeEntryNames covers the path-traversal boundary:
// a site-provided title must not be able to escape the archive root.
func TestArchiveCBZRejectsUnsafeEntryNames(t *testing.T) {
	cases := []string{"../evil.jpg", "/etc/passwd", "a/../../b.jpg", "a//b.jpg", ""}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "out.cbz")
			err := ArchiveCBZ(context.Background(), target, []File{{Name: name, Data: []byte("x")}}, func(int, int) {})
			if err == nil {
				t.Fatalf("entry name %q accepted", name)
			}
			if _, statErr := os.Stat(target); !os.IsNotExist(statErr) {
				t.Errorf("archive %s exists after a rejected entry", target)
			}
			if leftover := partFiles(t, dir); len(leftover) != 0 {
				t.Errorf("temp files left behind: %v", leftover)
			}
		})
	}
}
