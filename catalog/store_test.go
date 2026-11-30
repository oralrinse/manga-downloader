// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package catalog

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func payload(t *testing.T, id string) ([]byte, string) {
	t.Helper()
	c := Catalog{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-11-29T00:00:00Z",
		Generator:     "test",
		Source:        Source{DBSHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Sites:         []Site{{ID: id, Name: "Example", URL: "https://example.com", Domain: "example.com", Status: "ok"}},
		Rules:         []Rule{},
		Repos:         []Repo{},
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return buf.Bytes(), hex.EncodeToString(sum[:])
}

func writePayload(t *testing.T, dir, id string) (string, string) {
	t.Helper()
	data, digest := payload(t, id)
	path := filepath.Join(dir, id+".json.gz")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path, digest
}

func TestStoreInstallAndCurrent(t *testing.T) {
	dir := t.TempDir()
	srcDir := t.TempDir()
	src, digest := writePayload(t, srcDir, "w1")
	store := NewStore(dir)
	snap, err := store.Install(src, digest)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Digest != digest || snap.Sites != 1 {
		t.Fatalf("unexpected snapshot %+v", snap)
	}
	cur, err := store.Current()
	if err != nil {
		t.Fatal(err)
	}
	if cur.Digest != digest {
		t.Fatalf("current digest %s", cur.Digest)
	}
	hist, err := store.History()
	if err != nil || len(hist) != 1 {
		t.Fatalf("history %v %v", hist, err)
	}
}

func TestStoreRejectsBadInput(t *testing.T) {
	dir := t.TempDir()
	srcDir := t.TempDir()
	src, digest := writePayload(t, srcDir, "w1")
	store := NewStore(dir)
	if _, err := store.Install(src, "deadbeef"); err == nil {
		t.Fatal("expected digest mismatch")
	}
	corrupt := filepath.Join(srcDir, "bad.json.gz")
	if err := os.WriteFile(corrupt, []byte("not gzip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Install(corrupt, digest); err == nil {
		t.Fatal("expected parse error")
	}
	if _, err := store.Rollback(); err == nil {
		t.Fatal("expected no previous snapshot")
	}
}

func TestStoreRollback(t *testing.T) {
	dir := t.TempDir()
	srcDir := t.TempDir()
	a, da := writePayload(t, srcDir, "w1")
	b, db := writePayload(t, srcDir, "w2")
	store := NewStore(dir)
	if _, err := store.Install(a, da); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Install(b, db); err != nil {
		t.Fatal(err)
	}
	snap, err := store.Rollback()
	if err != nil {
		t.Fatal(err)
	}
	if snap.Digest != da {
		t.Fatalf("rolled back to %s, want %s", snap.Digest, da)
	}
	cur, err := store.Current()
	if err != nil || cur.Digest != da {
		t.Fatalf("current after rollback: %v %v", cur, err)
	}
	// A second rollback returns to the latest snapshot.
	if _, err := store.Rollback(); err != nil {
		t.Fatal(err)
	}
	cur, _ = store.Current()
	if cur.Digest != db {
		t.Fatalf("second rollback current=%s want %s", cur.Digest, db)
	}
}

func TestStoreKeepsThree(t *testing.T) {
	dir := t.TempDir()
	srcDir := t.TempDir()
	store := NewStore(dir)
	var firstFile string
	for i := 0; i < 4; i++ {
		src, sha := writePayload(t, srcDir, "w"+string(rune('1'+i)))
		snap, err := store.Install(src, sha)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			firstFile = filepath.Join(dir, "snapshots", snap.File)
		}
	}
	hist, err := store.History()
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 3 {
		t.Fatalf("history has %d entries, want 3", len(hist))
	}
	if _, err := os.Stat(firstFile); !os.IsNotExist(err) {
		t.Fatalf("oldest snapshot still on disk: %v", err)
	}
}

func TestStoreLock(t *testing.T) {
	dir := t.TempDir()
	srcDir := t.TempDir()
	src, sha := writePayload(t, srcDir, "w1")
	store := NewStore(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(dir, ".lock")
	if err := os.WriteFile(lock, []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Install(src, sha); err == nil {
		t.Fatal("expected lock error")
	}
	// A stale lock is cleaned up.
	old := time.Now().Add(-5 * time.Minute)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Install(src, sha); err != nil {
		t.Fatalf("stale lock not recovered: %v", err)
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Fatal("lock file left behind")
	}
}

func TestVerifyFile(t *testing.T) {
	dir := t.TempDir()
	src, sha := writePayload(t, dir, "w1")
	got, err := VerifyFile(src, sha)
	if err != nil || got != sha {
		t.Fatalf("verify: %s %v", got, err)
	}
	if _, err := VerifyFile(src, "deadbeef"); err == nil {
		t.Fatal("expected mismatch")
	}
}

func TestStoreReinstallIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	srcDir := t.TempDir()
	src, sha := writePayload(t, srcDir, "w1")
	store := NewStore(dir)
	first, err := store.Install(src, sha)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.Install(src, sha)
	if err != nil {
		t.Fatal(err)
	}
	if first.Digest != second.Digest {
		t.Fatalf("digest changed: %s vs %s", first.Digest, second.Digest)
	}
	hist, err := store.History()
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 1 {
		t.Fatalf("history has %d entries after reinstall, want 1", len(hist))
	}
}

// A crash between replacing current.json.gz and committing the manifest must
// leave the last committed catalog active, not the half-written one.
func TestStoreCurrentPrefersManifest(t *testing.T) {
	dir := t.TempDir()
	srcDir := t.TempDir()
	a, da := writePayload(t, srcDir, "w1")
	b, _ := writePayload(t, srcDir, "w2")
	store := NewStore(dir)
	if _, err := store.Install(a, da); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.currentPath(), data, 0o644); err != nil {
		t.Fatal(err)
	}
	cur, err := store.Current()
	if err != nil {
		t.Fatal(err)
	}
	if cur.Digest != da {
		t.Fatalf("current digest %s, want committed %s", cur.Digest, da)
	}
}

func TestStoreCurrentMissingSnapshot(t *testing.T) {
	dir := t.TempDir()
	srcDir := t.TempDir()
	a, da := writePayload(t, srcDir, "w1")
	store := NewStore(dir)
	if _, err := store.Install(a, da); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(store.snapshotsDir(), "catalog-v1-"+da[:16]+".json.gz")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Current(); err == nil {
		t.Fatal("expected an error for a missing installed snapshot")
	}
}
