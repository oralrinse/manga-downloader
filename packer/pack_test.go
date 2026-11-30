// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/elboletaire/manga-downloader/downloader"
	"github.com/elboletaire/manga-downloader/grabber"
)

// chapterWithPages builds a DownloadedChapter whose pages carry opaque bytes:
// the packer never decodes page data (downloader.FetchFile already validated
// it), so the bytes only need to be distinct and non-empty.
func chapterWithPages(number float64, title string, pages int) *DownloadedChapter {
	files := make([]*downloader.File, pages)
	for i := range files {
		files[i] = &downloader.File{Data: []byte(fmt.Sprintf("page-%d", i))}
	}
	return &DownloadedChapter{
		Chapter: &grabber.Chapter{Number: number, Title: title},
		Files:   files,
	}
}

// TestPackFailsFastWithoutVersionPlaceholder pins T5: a template that cannot
// express a version must fail immediately when the target name is taken,
// instead of spinning forever in pack()'s dedup loop. The goroutine + deadline
// is deliberate: the bug this guards against is a hang, which a plain call
// would turn into a test timeout with no useful message.
func TestPackFailsFastWithoutVersionPlaceholder(t *testing.T) {
	dir := t.TempDir()
	site := &fakeSite{title: "Test Series", template: "{{.Series}} {{.Number}}"}
	chapter := chapterWithPages(1, "One", 1)

	stem, err := NewFilenameFromTemplate(site.template, NewChapterFileTemplateParts("Test Series", chapter.Chapter))
	if err != nil {
		t.Fatalf("rendering the fixture filename: %v", err)
	}
	const original = "already here"
	target := filepath.Join(dir, stem+".cbz")
	if err := os.WriteFile(target, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}

	type result struct {
		name string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		name, err := PackSingle(context.Background(), dir, site, chapter, func(int, int) {})
		done <- result{name, err}
	}()

	select {
	case r := <-done:
		if r.err == nil {
			t.Fatalf("PackSingle succeeded and created %q despite the taken filename", r.name)
		}
		msg := r.err.Error()
		if !strings.Contains(msg, "{{.Version}}") {
			t.Errorf("error does not tell the user to add {{.Version}}: %q", msg)
		}
		if !strings.Contains(msg, stem) {
			t.Errorf("error does not name the taken target %q: %q", stem, msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("PackSingle did not return within 2s: the version-bump loop is unbounded")
	}

	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("pre-existing file disappeared: %v", err)
	}
	if string(data) != original {
		t.Errorf("pre-existing file was modified: %q", data)
	}
	if leftover := partFiles(t, dir); len(leftover) != 0 {
		t.Errorf("temp files left behind: %v", leftover)
	}
}

// TestPackBumpsVersionPlaceholder proves the existing behaviour is kept when
// the template does contain {{.Version}}: an existing v1 archive yields v2.
func TestPackBumpsVersionPlaceholder(t *testing.T) {
	dir := t.TempDir()
	site := &fakeSite{title: "Test Series", template: FilenameTemplateDefault}
	chapter := chapterWithPages(1, "One", 2)

	parts := NewChapterFileTemplateParts("Test Series", chapter.Chapter)
	v1, err := NewFilenameFromTemplate(site.template, parts)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, v1+".cbz"), []byte("v1"), 0644); err != nil {
		t.Fatal(err)
	}
	parts.Version = 2
	v2, err := NewFilenameFromTemplate(site.template, parts)
	if err != nil {
		t.Fatal(err)
	}

	got, err := PackSingle(context.Background(), dir, site, chapter, func(int, int) {})
	if err != nil {
		t.Fatalf("PackSingle: %v", err)
	}
	if got != v2+".cbz" {
		t.Errorf("packed as %q, want %q", got, v2+".cbz")
	}
	if names := entryNames(t, filepath.Join(dir, got)); len(names) != 2 {
		t.Errorf("archive has %d entries, want 2: %v", len(names), names)
	}
}

// TestPackCancelledBeforeStartCreatesNothing checks the first ctx gate: a
// cancelled run must not create any file, not even a temp one.
func TestPackCancelledBeforeStartCreatesNothing(t *testing.T) {
	dir := t.TempDir()
	site := &fakeSite{title: "Test Series", template: FilenameTemplateDefault}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := PackSingle(ctx, dir, site, chapterWithPages(1, "One", 1), func(int, int) {})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("output dir is not empty after a cancelled pack: %v", entries)
	}
}

// TestPackCancelledDuringPackingPublishesNothing cancels from the progress
// callback, i.e. mid-archive, and asserts the final artifact never appears and
// the temp file is cleaned up.
func TestPackCancelledDuringPackingPublishesNothing(t *testing.T) {
	dir := t.TempDir()
	site := &fakeSite{title: "Test Series", template: FilenameTemplateDefault}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pages := 0
	progress := func(page, _ int) {
		pages += page
		if pages >= 1 {
			cancel()
		}
	}

	_, err := PackSingle(ctx, dir, site, chapterWithPages(1, "One", 3), progress)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		t.Fatal(readErr)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".cbz") || strings.Contains(e.Name(), ".part-") {
			t.Errorf("cancelled pack left %q behind", e.Name())
		}
	}
}

// writeTestZip writes a plain (unverified) zip with the given entries. It is
// the fixture generator for the verifier tests, which need to hand
// verifyArchive a deliberately damaged archive.
func writeTestZip(t *testing.T, filename string, files []File) {
	t.Helper()
	buf := &bytes.Buffer{}
	w := zip.NewWriter(buf)
	for _, file := range files {
		// Store (not Deflate): the CRC-mismatch test needs the reader to
		// reach the CRC check rather than fail earlier in the decompressor.
		fw, err := w.CreateHeader(&zip.FileHeader{Name: file.Name, Method: zip.Store})
		if err != nil {
			t.Fatalf("creating entry %q: %v", file.Name, err)
		}
		if _, err := fw.Write(file.Data); err != nil {
			t.Fatalf("writing entry %q: %v", file.Name, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("closing zip: %v", err)
	}
	if err := os.WriteFile(filename, buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
}

// TestVerifyArchiveAcceptsGoodArchive pins the happy path, so the rejection
// tests below cannot pass by rejecting everything.
func TestVerifyArchiveAcceptsGoodArchive(t *testing.T) {
	files := []File{
		{Name: "000.jpg", Data: []byte("first page")},
		{Name: "Chapter 0001/001.png", Data: []byte("second page")},
	}
	path := filepath.Join(t.TempDir(), "good.cbz")
	writeTestZip(t, path, files)
	if err := verifyArchive(path, files); err != nil {
		t.Fatalf("verifyArchive rejected a valid archive: %v", err)
	}
}

// TestVerifyArchiveRejectsWrongSize damages the recorded uncompressed size in
// the zip central directory. ArchiveCBZ's publish gate must notice the
// mismatch and refuse to publish, so a truncated/rewritten temp can never
// become a final .cbz.
func TestVerifyArchiveRejectsWrongSize(t *testing.T) {
	files := []File{{Name: "000.jpg", Data: []byte("0123456789")}}
	path := filepath.Join(t.TempDir(), "bad-size.cbz")
	writeTestZip(t, path, files)

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	idx := bytes.LastIndex(raw, []byte("PK\x01\x02"))
	if idx < 0 {
		t.Fatal("no central directory header in the fixture")
	}
	// Central file header: signature(4) version(2) flags(2) method(2)
	// time(2) date(2) crc(4) compressed(4) uncompressed(4)...
	binary.LittleEndian.PutUint32(raw[idx+24:idx+28], 4)
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatal(err)
	}

	err = verifyArchive(path, files)
	if err == nil {
		t.Fatal("verifyArchive accepted an archive with a wrong uncompressed size")
	}
	if !strings.Contains(err.Error(), "uncompressed") {
		t.Errorf("error = %q, want it to mention the uncompressed size mismatch", err)
	}
}

// TestVerifyArchiveRejectsBadCRC flips one payload byte so the stored CRC32 no
// longer matches. Reading the entry to EOF is what detects it; this is the
// property that makes a silently corrupted temp unpublishable.
func TestVerifyArchiveRejectsBadCRC(t *testing.T) {
	files := []File{{Name: "000.jpg", Data: []byte("some page bytes")}}
	path := filepath.Join(t.TempDir(), "bad-crc.cbz")
	writeTestZip(t, path, files)

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	nameLen := int(binary.LittleEndian.Uint16(raw[26:28]))
	extraLen := int(binary.LittleEndian.Uint16(raw[28:30]))
	dataOffset := 30 + nameLen + extraLen
	raw[dataOffset] ^= 0xff
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatal(err)
	}

	err = verifyArchive(path, files)
	if err == nil {
		t.Fatal("verifyArchive accepted an archive with a corrupted entry CRC")
	}
	if !strings.Contains(err.Error(), "checksum") {
		t.Errorf("error = %q, want a checksum failure", err)
	}
}
