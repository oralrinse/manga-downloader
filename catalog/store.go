// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Snapshot describes one installed catalog payload.
type Snapshot struct {
	File          string    `json:"file"`
	Digest        string    `json:"digest"`
	SchemaVersion int       `json:"schema_version"`
	Sites         int       `json:"sites"`
	Rules         int       `json:"rules"`
	Repos         int       `json:"repos"`
	InstalledAt   time.Time `json:"installed_at"`
}

type manifest struct {
	Current  string     `json:"current"`
	Previous string     `json:"previous,omitempty"`
	History  []Snapshot `json:"history"`
}

// Store owns installed snapshots and the current/previous pointers. It only
// ever touches files inside Dir.
type Store struct {
	Dir string
}

// NewStore returns a store rooted at dir, creating it lazily.
func NewStore(dir string) *Store { return &Store{Dir: dir} }

// DefaultStoreDir is where installed snapshots live. MANGA_DOWNLOADER_DATA
// overrides it (used by tests and portable installs).
func DefaultStoreDir() string {
	if v := os.Getenv("MANGA_DOWNLOADER_DATA"); v != "" {
		return filepath.Join(v, "catalog")
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "manga-downloader", "catalog")
}

func (s *Store) snapshotsDir() string { return filepath.Join(s.Dir, "snapshots") }
func (s *Store) manifestPath() string { return filepath.Join(s.Dir, "manifest.json") }
func (s *Store) currentPath() string  { return filepath.Join(s.Dir, "current.json.gz") }

// Current loads the installed snapshot, falling back to the embedded one.
// The manifest is the commit point: current.json.gz is only a cache, so a
// crash between the two writes can never expose a half-installed catalog.
func (s *Store) Current() (*Catalog, error) {
	if m, err := s.readManifest(); err == nil && m.Current != "" {
		for _, snap := range m.History {
			if snap.Digest == m.Current {
				return LoadFile(filepath.Join(s.snapshotsDir(), snap.File))
			}
		}
		return nil, fmt.Errorf("installed snapshot %s is missing from history", shortDigest(m.Current))
	}
	if _, err := os.Stat(s.currentPath()); err == nil {
		return LoadFile(s.currentPath())
	}
	return Embedded()
}

func shortDigest(d string) string {
	if len(d) > 16 {
		return d[:16]
	}
	return d
}

// History returns installed snapshots, newest first.
func (s *Store) History() ([]Snapshot, error) {
	m, err := s.readManifest()
	if err != nil {
		return nil, err
	}
	out := append([]Snapshot(nil), m.History...)
	sort.Slice(out, func(i, j int) bool { return out[i].InstalledAt.After(out[j].InstalledAt) })
	return out, nil
}

// Install verifies src and atomically makes it current, keeping three
// snapshots and the previous pointer for rollback.
func (s *Store) Install(src, expectedSHA string) (*Snapshot, error) {
	data, err := os.ReadFile(src)
	if err != nil {
		return nil, err
	}
	set, err := Parse(data)
	if err != nil {
		return nil, err
	}
	if expectedSHA != "" && !strings.EqualFold(expectedSHA, set.Digest) {
		return nil, fmt.Errorf("digest mismatch: payload is %s", set.Digest)
	}
	if set.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("unsupported schema version %d", set.SchemaVersion)
	}
	if err := s.lock(); err != nil {
		return nil, err
	}
	defer s.unlock()

	if err := os.MkdirAll(s.snapshotsDir(), 0o755); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("catalog-v%d-%s.json.gz", set.SchemaVersion, set.Digest[:16])
	dst := filepath.Join(s.snapshotsDir(), name)
	if err := writeAtomic(dst, data); err != nil {
		return nil, err
	}
	snap := Snapshot{
		File: name, Digest: set.Digest, SchemaVersion: set.SchemaVersion,
		Sites: len(set.Sites), Rules: len(set.Rules), Repos: len(set.Repos),
		InstalledAt: time.Now().UTC(),
	}
	m, _ := s.readManifest()
	// Re-installing the current payload is a no-op: keep one history entry.
	if m.Current == set.Digest {
		for _, snap := range m.History {
			if snap.Digest == set.Digest {
				return &snap, nil
			}
		}
	}
	m.Previous = m.Current
	m.Current = set.Digest
	m.History = append(m.History, snap)
	// Keep only the three newest snapshots on disk and in the manifest.
	sort.Slice(m.History, func(i, j int) bool { return m.History[i].InstalledAt.After(m.History[j].InstalledAt) })
	if len(m.History) > 3 {
		for _, old := range m.History[3:] {
			_ = os.Remove(filepath.Join(s.snapshotsDir(), old.File))
		}
		m.History = m.History[:3]
	}
	if err := writeAtomic(s.currentPath(), data); err != nil {
		return nil, err
	}
	if err := s.writeManifest(m); err != nil {
		return nil, err
	}
	return &snap, nil
}

// Rollback switches back to the previous snapshot.
func (s *Store) Rollback() (*Snapshot, error) {
	if err := s.lock(); err != nil {
		return nil, err
	}
	defer s.unlock()
	m, err := s.readManifest()
	if err != nil {
		return nil, err
	}
	if m.Previous == "" {
		return nil, errors.New("no previous snapshot to roll back to")
	}
	var target *Snapshot
	for i := range m.History {
		if m.History[i].Digest == m.Previous {
			target = &m.History[i]
			break
		}
	}
	if target == nil {
		return nil, errors.New("previous snapshot is no longer retained")
	}
	data, err := os.ReadFile(filepath.Join(s.snapshotsDir(), target.File))
	if err != nil {
		return nil, err
	}
	set, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("previous snapshot is corrupt: %w", err)
	}
	if err := writeAtomic(s.currentPath(), data); err != nil {
		return nil, err
	}
	m.Previous = m.Current
	m.Current = set.Digest
	if err := s.writeManifest(m); err != nil {
		return nil, err
	}
	return target, nil
}

func (s *Store) readManifest() (*manifest, error) {
	data, err := os.ReadFile(s.manifestPath())
	if err != nil {
		if os.IsNotExist(err) {
			return &manifest{}, nil
		}
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("corrupt catalog manifest: %w", err)
	}
	return &m, nil
}

func (s *Store) writeManifest(m *manifest) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(s.manifestPath(), append(data, '\n'))
}

func (s *Store) lock() error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	lock := filepath.Join(s.Dir, ".lock")
	for attempt := 0; attempt < 2; attempt++ {
		f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			_, _ = fmt.Fprintf(f, "%d\n", os.Getpid())
			return f.Close()
		}
		info, statErr := os.Stat(lock)
		if statErr != nil || time.Since(info.ModTime()) < 2*time.Minute {
			return errors.New("catalog is locked by another process")
		}
		_ = os.Remove(lock) // stale lock from an interrupted update
	}
	return errors.New("catalog is locked by another process")
}

func (s *Store) unlock() { _ = os.Remove(filepath.Join(s.Dir, ".lock")) }

func writeAtomic(dst string, data []byte) error {
	dir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, dst)
}

// VerifyFile checks a payload's decompressed digest without installing it.
func VerifyFile(path, expectedSHA string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	set, err := Parse(data)
	if err != nil {
		return "", err
	}
	if expectedSHA != "" && !strings.EqualFold(expectedSHA, set.Digest) {
		return "", fmt.Errorf("file digest mismatch: %s", set.Digest)
	}
	return set.Digest, nil
}
