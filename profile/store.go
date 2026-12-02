// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package profile

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// StoreSchemaVersion is the only accepted runtime store schema.
const StoreSchemaVersion = 1

// maxStorePayload bounds the local store; a decision is a few hundred bytes, so
// anything bigger than this is corruption or abuse.
const maxStorePayload = 1 << 20

// Decision is a local, user-owned override for one embedded profile. It never
// carries code, only status changes, optional selector/limit overrides and the
// paths (plus hashes) of the evidence that justified them.
type Decision struct {
	Authorization        string     `json:"authorization_status,omitempty"`
	Verification         string     `json:"verification_status,omitempty"`
	Enabled              *bool      `json:"enabled,omitempty"`
	Evidence             string     `json:"evidence,omitempty"`
	EvidenceSHA256       string     `json:"evidence_sha256,omitempty"`
	VerificationEvidence string     `json:"verification_evidence,omitempty"`
	VerificationSHA256   string     `json:"verification_sha256,omitempty"`
	Note                 string     `json:"note,omitempty"`
	UpdatedAt            string     `json:"updated_at,omitempty"`
	BaseURL              string     `json:"base_url,omitempty"`
	Domains              []string   `json:"domains,omitempty"`
	Selectors            *Selectors `json:"selectors,omitempty"`
	Limits               *Limits    `json:"limits,omitempty"`
}

// Overlay is the local profile store. It is applied on top of the embedded
// bundle at load time, so a user can keep decisions across catalog updates and
// binary upgrades without recompiling.
type Overlay struct {
	SchemaVersion int                  `json:"schema_version"`
	UpdatedAt     string               `json:"updated_at,omitempty"`
	Profiles      map[string]*Decision `json:"profiles"`
}

// EmptyOverlay returns a valid, empty overlay.
func EmptyOverlay() *Overlay {
	return &Overlay{SchemaVersion: StoreSchemaVersion, Profiles: map[string]*Decision{}}
}

// StorePath returns the store location: MANGA_DOWNLOADER_PROFILE_STORE when
// set, otherwise the per-user config directory. The environment override is
// what lets tests and portable installs keep the store beside the binary.
func StorePath() string {
	if p := strings.TrimSpace(os.Getenv("MANGA_DOWNLOADER_PROFILE_STORE")); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(".", "manga-downloader-profiles.json")
	}
	return filepath.Join(dir, "manga-downloader", "profiles.json")
}

// LoadOverlay reads a store from disk. A missing file is an empty store, which
// keeps the default "nothing enabled" behaviour without special cases.
func LoadOverlay(path string) (*Overlay, error) {
	if path == "" {
		path = StorePath()
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return EmptyOverlay(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("profile store %s: %w", path, err)
	}
	return parseOverlay(data, path)
}

func parseOverlay(data []byte, path string) (*Overlay, error) {
	if len(data) > maxStorePayload {
		return nil, fmt.Errorf("profile store %s exceeds size limit", path)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	ov := &Overlay{}
	if err := dec.Decode(ov); err != nil {
		return nil, fmt.Errorf("profile store %s: %w", path, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("profile store %s: trailing data", path)
	}
	if ov.SchemaVersion != StoreSchemaVersion {
		return nil, fmt.Errorf("profile store %s: unsupported schema_version %d", path, ov.SchemaVersion)
	}
	if ov.Profiles == nil {
		ov.Profiles = map[string]*Decision{}
	}
	for id, d := range ov.Profiles {
		if d == nil {
			return nil, fmt.Errorf("profile store %s: null decision for %q", path, id)
		}
		if !idRe.MatchString(id) {
			return nil, fmt.Errorf("profile store %s: invalid profile_id %q", path, id)
		}
	}
	return ov, nil
}

// Set records a decision. The caller is expected to have validated the
// evidence; Apply re-validates the resulting profile through ValidateBundle.
func (o *Overlay) Set(id string, d Decision) error {
	if !idRe.MatchString(id) {
		return fmt.Errorf("invalid profile_id %q", id)
	}
	if o.Profiles == nil {
		o.Profiles = map[string]*Decision{}
	}
	if d.UpdatedAt == "" {
		d.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	o.Profiles[id] = &d
	o.UpdatedAt = d.UpdatedAt
	return nil
}

// Apply returns a validated copy of base with this overlay's decisions applied.
// Unknown profile IDs, invalid status values, domain collisions and attempts to
// enable an unverified profile are all hard errors: a broken store must fail
// closed rather than silently run with weaker checks.
func (o *Overlay) Apply(base *Set, path string) (*Set, error) {
	if base == nil {
		return nil, errors.New("profile store: nil base set")
	}
	out := &Set{
		SchemaVersion: base.SchemaVersion,
		GeneratedAt:   base.GeneratedAt,
		Digest:        base.Digest,
		OverlayPath:   path,
	}
	out.Profiles = make([]Profile, len(base.Profiles))
	copy(out.Profiles, base.Profiles)
	index := make(map[string]int, len(out.Profiles))
	for i := range out.Profiles {
		// Copy the domain slice: Validate lowercases in place, and the embedded
		// set must stay byte-for-byte untouched across calls.
		out.Profiles[i].Domains = append([]string(nil), out.Profiles[i].Domains...)
		index[out.Profiles[i].ID] = i
	}
	missingEvidence := make([]string, 0)
	for id, d := range o.Profiles {
		i, ok := index[id]
		if !ok {
			return nil, fmt.Errorf("profile store %s references unknown profile %q", path, id)
		}
		if d == nil {
			return nil, fmt.Errorf("profile store %s: null decision for %q", path, id)
		}
		p := &out.Profiles[i]
		if d.Authorization != "" {
			p.AuthorizationStatus = d.Authorization
		}
		if d.Verification != "" {
			p.VerificationStatus = d.Verification
		}
		if d.Enabled != nil {
			p.Enabled = *d.Enabled
		}
		if d.BaseURL != "" {
			p.BaseURL = d.BaseURL
		}
		if len(d.Domains) > 0 {
			p.Domains = append([]string(nil), d.Domains...)
		}
		if d.Selectors != nil {
			p.Selectors = *d.Selectors
		}
		if d.Limits != nil {
			p.Limits = *d.Limits
		}
		// Evidence is required for a profile the store itself enables: the
		// decision to turn a site on is what has to be justified locally.
		// Profiles that are already enabled by the shipped bundle (curated
		// verified records) carry their provenance in the bundle, and a store
		// that does not mention them must not be rejected.
		if p.Enabled && d.Enabled != nil && *d.Enabled && (d.Evidence == "" || d.VerificationEvidence == "") {
			missingEvidence = append(missingEvidence, id)
		}
	}
	b := Bundle{SchemaVersion: out.SchemaVersion, GeneratedAt: out.GeneratedAt, Profiles: out.Profiles}
	if err := ValidateBundle(&b); err != nil {
		return nil, fmt.Errorf("profile store %s: %w", path, err)
	}
	if len(missingEvidence) > 0 {
		sort.Strings(missingEvidence)
		return nil, fmt.Errorf("profile store %s: enabled profile %q has no evidence trail", path, missingEvidence[0])
	}
	out.Profiles = b.Profiles
	out.OverlayProfiles = len(o.Profiles)
	if len(o.Profiles) > 0 {
		data, err := json.Marshal(o)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		out.OverlayDigest = hex.EncodeToString(sum[:])
	}
	return out, nil
}

// Active returns the embedded bundle with the local store applied. It is the
// load path used by the download and search commands; Embedded alone stays the
// immutable shipped baseline used for audit output.
func Active() (*Set, error) {
	base, err := Embedded()
	if err != nil {
		return nil, err
	}
	path := StorePath()
	ov, err := LoadOverlay(path)
	if err != nil {
		return nil, err
	}
	return ov.Apply(base, path)
}

// Save writes the store atomically and keeps one backup for rollback. A short
// O_EXCL lock prevents two CLI invocations from interleaving writes; a lock
// older than two minutes is treated as stale.
func (o *Overlay) Save(path string) error {
	if path == "" {
		path = StorePath()
	}
	if o.SchemaVersion != StoreSchemaVersion {
		return fmt.Errorf("profile store: unsupported schema_version %d", o.SchemaVersion)
	}
	if o.Profiles == nil {
		o.Profiles = map[string]*Decision{}
	}
	if o.UpdatedAt == "" {
		o.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	data, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if len(data) > maxStorePayload {
		return errors.New("profile store exceeds size limit")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	unlock, err := acquireStoreLock(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	if old, err := os.ReadFile(path); err == nil {
		if err := os.WriteFile(path+".bak", old, 0600); err != nil {
			return fmt.Errorf("profile store backup: %w", err)
		}
	}
	tmp, err := os.CreateTemp(dir, ".profiles-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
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
	return os.Rename(tmpName, path)
}

func acquireStoreLock(path string) (func(), error) {
	for attempt := 0; attempt < 2; attempt++ {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			fmt.Fprintf(f, "%d\n", os.Getpid())
			f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("profile store lock: %w", err)
		}
		st, statErr := os.Stat(path)
		if statErr == nil && time.Since(st.ModTime()) > 2*time.Minute {
			_ = os.Remove(path)
			continue
		}
		return nil, fmt.Errorf("profile store is locked by %s", path)
	}
	return nil, fmt.Errorf("profile store is locked by %s", path)
}

// Evidence is the machine-readable record written by `profiles verify`. The
// enable command requires one whose profile_id, kind and result match the
// decision, so a status can never be flipped with a hand-written note alone.
type Evidence struct {
	ProfileID    string `json:"profile_id"`
	Family       string `json:"family,omitempty"`
	Kind         string `json:"kind"`
	Result       string `json:"result"`
	URL          string `json:"url,omitempty"`
	Title        string `json:"title,omitempty"`
	Chapters     int    `json:"chapters,omitempty"`
	Chapter      string `json:"chapter,omitempty"`
	Pages        int    `json:"pages,omitempty"`
	ImagesOK     int    `json:"images_ok,omitempty"`
	ImagesSHA256 string `json:"images_sha256,omitempty"`
	CheckedAt    string `json:"checked_at,omitempty"`
	Note         string `json:"note,omitempty"`
}

// ParseEvidence decodes and validates a verification record.
func ParseEvidence(data []byte) (*Evidence, error) {
	if len(data) == 0 || len(data) > 64<<10 {
		return nil, errors.New("invalid verification evidence size")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	e := &Evidence{}
	if err := dec.Decode(e); err != nil {
		return nil, fmt.Errorf("invalid verification evidence: %w", err)
	}
	if e.ProfileID == "" || !idRe.MatchString(e.ProfileID) {
		return nil, errors.New("verification evidence: missing or invalid profile_id")
	}
	if e.Result != "pass" {
		return nil, errors.New("verification evidence: result is not \"pass\"")
	}
	if e.Kind != "live" && e.Kind != "fixture" {
		return nil, fmt.Errorf("verification evidence: unsupported kind %q", e.Kind)
	}
	if e.Pages < 1 {
		return nil, errors.New("verification evidence: no page was verified")
	}
	if e.ImagesOK < 1 {
		return nil, errors.New("verification evidence: no image was downloaded")
	}
	if e.CheckedAt == "" {
		return nil, errors.New("verification evidence: checked_at is required")
	}
	if _, err := time.Parse(time.RFC3339, e.CheckedAt); err != nil {
		return nil, fmt.Errorf("verification evidence: invalid checked_at: %w", err)
	}
	return e, nil
}
