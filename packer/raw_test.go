// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveRaw(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "chapter")

	jpeg := append([]byte{0xff, 0xd8, 0xff}, []byte("rest-of-jpeg-data")...)
	png := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("rest-of-png-data")...)

	files := []File{
		{Name: "000.jpg", Data: jpeg},
		{Name: "001.png", Data: png},
	}

	if err := SaveRaw(context.Background(), dir, files, func(page, progress int) {}); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	expected := map[string][]byte{
		"000.jpg": jpeg,
		"001.png": png,
	}

	for name, data := range expected {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("expected file %s to exist: %s", name, err)
		}
		if string(got) != string(data) {
			t.Errorf("file %s content mismatch", name)
		}
	}
}

func TestSaveRawBundleFolders(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bundle")

	files := []File{
		{Name: "Chapter 0001/000.jpg", Data: []byte("ch1-p0")},
		{Name: "Chapter 0002/000.jpg", Data: []byte("ch2-p0")},
	}

	if err := SaveRaw(context.Background(), dir, files, func(page, progress int) {}); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	for _, file := range files {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(file.Name)))
		if err != nil {
			t.Fatalf("expected file %s to exist: %s", file.Name, err)
		}
		if string(got) != string(file.Data) {
			t.Errorf("file %s content mismatch", file.Name)
		}
	}
}

func TestSaveRawExistingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "chapter")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatalf("failed to create dir: %s", err)
	}

	files := []File{
		{Name: "000.jpg", Data: []byte{0xff, 0xd8, 0xff}},
	}

	err := SaveRaw(context.Background(), dir, files, func(page, progress int) {})
	if !os.IsExist(err) {
		t.Fatalf("expected an os.IsExist-compatible error, got: %v", err)
	}
}

func TestSaveRawNoFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "chapter")
	if err := SaveRaw(context.Background(), dir, nil, func(page, progress int) {}); err == nil {
		t.Fatal("expected an error when no files are provided")
	}
}

// TestSaveRawCancelledLeavesNoHalfDirectory cancels from the progress callback
// (mid-write) and asserts that neither the final directory nor a leftover temp
// directory exists: SaveRaw builds the tree in a sibling temp dir and publishes
// it with one rename.
func TestSaveRawCancelledLeavesNoHalfDirectory(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "chapter")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	files := []File{
		{Name: "000.jpg", Data: []byte("page-0")},
		{Name: "001.jpg", Data: []byte("page-1")},
		{Name: "Chapter 0001/002.jpg", Data: []byte("page-2")},
	}
	err := SaveRaw(ctx, dir, files, func(page, progress int) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
		t.Errorf("cancelled SaveRaw left the final directory %s behind", dir)
	}
	entries, readErr := os.ReadDir(parent)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 0 {
		t.Errorf("cancelled SaveRaw left entries in the output dir: %v", entries)
	}
}

// TestSaveRawCancelledBeforeStart checks the first gate: no directory and no
// temp directory is created at all.
func TestSaveRawCancelledBeforeStart(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "chapter")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := SaveRaw(ctx, dir, []File{{Name: "000.jpg", Data: []byte("x")}}, func(int, int) {})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	entries, readErr := os.ReadDir(parent)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 0 {
		t.Errorf("cancelled SaveRaw created entries: %v", entries)
	}
}

func TestExtFromContent(t *testing.T) {
	cases := []struct {
		data []byte
		want string
	}{
		{append([]byte{0xff, 0xd8, 0xff}, []byte("jpeg-data")...), "jpg"},
		{append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("png-data")...), "png"},
		{[]byte("GIF89a-gif-data"), "gif"},
		{append([]byte{0x00, 0x00, 0x00, 0x1c, 'f', 't', 'y', 'p', 'a', 'v', 'i', 'f'}, []byte("avif-data")...), "avif"},
		{[]byte("not a recognisable image"), "jpg"}, // unrecognised content falls back to jpg
	}

	for _, c := range cases {
		if got := extFromContent(c.data); got != c.want {
			t.Errorf("extFromContent(%q...) = %q, want %q", c.data[:4], got, c.want)
		}
	}
}
