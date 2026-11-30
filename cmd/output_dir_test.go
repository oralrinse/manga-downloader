// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureOutputDirCreatesNested(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b", "c")
	if err := ensureOutputDir(dir); err != nil {
		t.Fatalf("ensureOutputDir: %v", err)
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		t.Fatalf("expected directory %s: %v", dir, err)
	}
}

func TestEnsureOutputDirEmptyIsNoop(t *testing.T) {
	if err := ensureOutputDir(""); err != nil {
		t.Fatalf("empty output dir must be a no-op: %v", err)
	}
}

func TestEnsureOutputDirRejectsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ensureOutputDir(path); err == nil {
		t.Fatal("expected an error when the output path is a regular file")
	}
}
