// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/elboletaire/manga-downloader/grabber"
)

func writeZipWith(t *testing.T, path string, entries map[string][]byte) {
	t.Helper()

	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("creating %s: %v", path, err)
	}
	zw := zip.NewWriter(f)
	for name, data := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("creating entry %s: %v", name, err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatalf("writing entry %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("closing zip: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("closing file: %v", err)
	}
}

func TestVerifyCBZAcceptsGoodArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ok.cbz")
	writeZipWith(t, path, map[string][]byte{
		"000.webp": []byte("first page bytes"),
		"001.webp": []byte("second page bytes"),
	})

	if err := VerifyCBZ(path); err != nil {
		t.Fatalf("VerifyCBZ(%s) = %v, want nil", path, err)
	}
}

func TestVerifyCBZRejectsTruncatedArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "truncated.cbz")
	writeZipWith(t, path, map[string][]byte{"000.webp": []byte("page bytes here")})

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if err := os.WriteFile(path, data[:len(data)/2], 0o644); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	if err := VerifyCBZ(path); err == nil {
		t.Fatal("VerifyCBZ accepted a truncated archive")
	}
}

func TestVerifyCBZRejectsEmptyArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.cbz")
	writeZipWith(t, path, map[string][]byte{})

	if err := VerifyCBZ(path); err == nil {
		t.Fatal("VerifyCBZ accepted an archive with no entries")
	}
}

func TestVerifyCBZRejectsEmptyEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "blank.cbz")
	writeZipWith(t, path, map[string][]byte{"000.webp": {}, "001.webp": []byte("data")})

	if err := VerifyCBZ(path); err == nil {
		t.Fatal("VerifyCBZ accepted an archive with an empty entry")
	}
}

func TestVerifyCBZRejectsBadCRC(t *testing.T) {
	path := filepath.Join(t.TempDir(), "badcrc.cbz")
	writeZipWith(t, path, map[string][]byte{"000.webp": []byte("page bytes that will be corrupted in place")})

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	// Flip a byte in the middle of the local file data, which leaves the
	// central-directory CRC intact: only a full read can notice.
	data[len(data)/2] ^= 0xff
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("corrupt: %v", err)
	}

	if err := VerifyCBZ(path); err == nil {
		t.Fatal("VerifyCBZ accepted an archive whose CRC does not match")
	}
}

func TestExistingChapterArchiveReportsState(t *testing.T) {
	dir := t.TempDir()
	s := &fakeSite{title: "Series", template: FilenameTemplateDefault}
	chapter := &grabber.Chapter{Number: 3, Title: "Chapter 3"}

	// Nothing on disk yet.
	if path, ok, err := ExistingChapterArchive(dir, s, chapter); ok || err != nil || path != "" {
		t.Fatalf("ExistingChapterArchive on empty dir = (%q, %v, %v), want empty", path, ok, err)
	}

	name, err := NewFilenameFromTemplate(s.GetFilenameTemplate(), NewChapterFileTemplateParts("Series", chapter))
	if err != nil {
		t.Fatalf("rendering name: %v", err)
	}
	full := filepath.Join(dir, name+".cbz")
	writeZipWith(t, full, map[string][]byte{"000.webp": []byte("page")})

	path, ok, err := ExistingChapterArchive(dir, s, chapter)
	if err != nil || !ok || path != full {
		t.Fatalf("ExistingChapterArchive = (%q, %v, %v), want (%q, true, nil)", path, ok, err, full)
	}

	// A zero-length file is "not a finished chapter".
	if err := os.Truncate(full, 0); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	if path, ok, err := ExistingChapterArchive(dir, s, chapter); ok || err != nil || path != "" {
		t.Fatalf("empty file reported as usable: (%q, %v, %v)", path, ok, err)
	}
}
