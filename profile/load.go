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
		embeddedSet, embeddedErr = Parse(data)
	})
	return embeddedSet, embeddedErr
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
