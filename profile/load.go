// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package profile

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

//go:embed data/profiles-v1.json.gz
var embeddedFS embed.FS

//go:embed data/overrides-v1.json
var embeddedOverrides []byte

//go:embed data/sites-v1.json
var embeddedSites []byte

const maxPayload = 32 << 20

var (
	embeddedOnce sync.Once
	embeddedSet  *Set
	embeddedErr  error
)

// Embedded returns the profiles compiled into the binary.
func Embedded() (*Set, error) {
	embeddedOnce.Do(func() {
		data, err := embeddedFS.ReadFile("data/profiles-v1.json.gz")
		if err != nil {
			embeddedErr = err
			return
		}
		set, err := Parse(data)
		if err != nil {
			embeddedErr = err
			return
		}
		if err := mergeCuratedSites(set, embeddedSites); err != nil {
			embeddedErr = err
			return
		}
		if err := ApplyOverrides(set, embeddedOverrides); err != nil {
			embeddedErr = err
			return
		}
		embeddedSet = set
	})
	return embeddedSet, embeddedErr
}

// OverrideBundle is a curated correction list for the generated bundle: the
// bundled profiles are produced from upstream rule repositories, so a site fix
// found during live verification cannot be written back into the generator.
// Keeping overrides in a separate, reviewable file lets a fixed selector ship
// with the binary instead of living in one machine's overlay.
type OverrideBundle struct {
	SchemaVersion int               `json:"schema_version"`
	GeneratedAt   string            `json:"generated_at,omitempty"`
	Note          string            `json:"note,omitempty"`
	Profiles      []ProfileOverride `json:"profiles"`
}

// ProfileOverride replaces the selectors and/or limits of one bundled profile.
type ProfileOverride struct {
	ID        string     `json:"profile_id"`
	Reason    string     `json:"reason,omitempty"`
	Source    string     `json:"source,omitempty"`
	Selectors *Selectors `json:"selectors,omitempty"`
	Limits    *Limits    `json:"limits,omitempty"`
}

// mergeSelectors copies only the selectors the override actually sets, so a
// curated override for one site cannot silently drop the rest of a profile's
// selectors (or the family defaults it relies on).
func mergeSelectors(dst *Selectors, src Selectors) {
	if src.Title != "" {
		dst.Title = src.Title
	}
	if src.ChapterList != "" {
		dst.ChapterList = src.ChapterList
	}
	if src.ChapterLink != "" {
		dst.ChapterLink = src.ChapterLink
	}
	if src.PageImage != "" {
		dst.PageImage = src.PageImage
	}
	if src.SearchItem != "" {
		dst.SearchItem = src.SearchItem
	}
	if src.SearchTitle != "" {
		dst.SearchTitle = src.SearchTitle
	}
	if src.SearchPath != "" {
		dst.SearchPath = src.SearchPath
	}
}

// mergeLimits copies only the limits the override sets. This matters: Limits
// carries "unset is zero" values that Active()/ValidateBundle() normalize back
// to defaults, but grabber.NewProfileAdapterForProfile (the path behind
// `profiles activate`) does not normalize, and a MaxImages of 0 there would
// reject every image URL.
func mergeLimits(dst *Limits, src Limits) {
	if src.MaxChapters != 0 {
		dst.MaxChapters = src.MaxChapters
	}
	if src.MaxPages != 0 {
		dst.MaxPages = src.MaxPages
	}
	if src.MaxImages != 0 {
		dst.MaxImages = src.MaxImages
	}
	if src.MaxBodyBytes != 0 {
		dst.MaxBodyBytes = src.MaxBodyBytes
	}
	if src.TimeoutSeconds != 0 {
		dst.TimeoutSeconds = src.TimeoutSeconds
	}
	if src.MaxRedirects != 0 {
		dst.MaxRedirects = src.MaxRedirects
	}
	if src.AllowPrivateHosts {
		dst.AllowPrivateHosts = true
	}
}

// ApplyOverrides applies the overrides in data to set. An override that names
// an unknown profile is an error rather than a silent no-op: a stale or
// misspelled profile_id would otherwise look applied while changing nothing.
// Only the fields present in an override are changed; everything else keeps the
// bundled value.
func ApplyOverrides(set *Set, data []byte) error {
	if set == nil {
		return errors.New("cannot apply profile overrides to a nil set")
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	var ob OverrideBundle
	if err := dec.Decode(&ob); err != nil {
		return fmt.Errorf("invalid profile overrides: %w", err)
	}
	index := make(map[string]int, len(set.Profiles))
	for i, p := range set.Profiles {
		index[p.ID] = i
	}
	for _, o := range ob.Profiles {
		i, ok := index[o.ID]
		if !ok {
			return fmt.Errorf("profile override names unknown profile %q", o.ID)
		}
		if o.Selectors != nil {
			mergeSelectors(&set.Profiles[i].Selectors, *o.Selectors)
		}
		if o.Limits != nil {
			mergeLimits(&set.Profiles[i].Limits, *o.Limits)
		}
	}
	return nil
}

// CuratedSites are the site profiles this project verified itself. The
// generated bundle comes from upstream rule repositories, which do not know
// about sites discovered and proven here, so a verified site would otherwise
// have to wait for an upstream release (or live in one machine's overlay).
// Keeping them in their own reviewable file makes "a new site is data, not
// code" true: the family adapters stay untouched.
type CuratedSites struct {
	SchemaVersion int       `json:"schema_version"`
	GeneratedAt   string    `json:"generated_at,omitempty"`
	Note          string    `json:"note,omitempty"`
	Profiles      []Profile `json:"profiles"`
}

// mergeCuratedSites applies the curated site records to a parsed generated
// bundle. A curated record either adds a site the upstream bundle does not know
// about, or replaces the same-id candidate the generator emitted for a site we
// have since verified. Replacing an already enabled profile is an error: that
// would silently change behaviour an operator turned on.
func mergeCuratedSites(set *Set, data []byte) error {
	if set == nil {
		return errors.New("cannot merge curated sites into a nil set")
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	var curated CuratedSites
	if err := dec.Decode(&curated); err != nil {
		return fmt.Errorf("invalid curated sites: %w", err)
	}
	if dec.More() {
		return errors.New("invalid curated sites: trailing data")
	}
	if curated.SchemaVersion != set.SchemaVersion {
		return fmt.Errorf("curated sites schema_version %d does not match bundle %d", curated.SchemaVersion, set.SchemaVersion)
	}
	index := make(map[string]int, len(set.Profiles))
	for i, p := range set.Profiles {
		index[p.ID] = i
	}
	for _, p := range curated.Profiles {
		if i, ok := index[p.ID]; ok {
			if set.Profiles[i].Enabled {
				return fmt.Errorf("curated site %q would replace an already enabled profile", p.ID)
			}
			set.Profiles[i] = p
			continue
		}
		set.Profiles = append(set.Profiles, p)
		index[p.ID] = len(set.Profiles) - 1
	}
	combined := Bundle{SchemaVersion: set.SchemaVersion, Profiles: set.Profiles}
	if err := ValidateBundle(&combined); err != nil {
		return fmt.Errorf("invalid curated sites: %w", err)
	}
	set.Profiles = combined.Profiles
	return nil
}

// LoadFile parses a profile bundle from disk.
func LoadFile(path string) (*Set, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Parse accepts either a gzip-compressed or a plain JSON bundle.
func Parse(data []byte) (*Set, error) {
	raw := data
	if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("invalid gzip: %w", err)
		}
		defer zr.Close()
		raw, err = io.ReadAll(io.LimitReader(zr, maxPayload+1))
		if err != nil {
			return nil, err
		}
		if len(raw) > maxPayload {
			return nil, errors.New("profile bundle exceeds size limit")
		}
	} else if len(data) > maxPayload {
		return nil, errors.New("profile bundle exceeds size limit")
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var b Bundle
	if err := dec.Decode(&b); err != nil {
		return nil, fmt.Errorf("invalid profile bundle: %w", err)
	}
	if dec.More() {
		return nil, errors.New("invalid profile bundle: trailing data")
	}
	if err := ValidateBundle(&b); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	return &Set{
		SchemaVersion: b.SchemaVersion,
		GeneratedAt:   b.GeneratedAt,
		Profiles:      b.Profiles,
		Digest:        hex.EncodeToString(sum[:]),
	}, nil
}
