package catalog

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// maxPayload bounds decompressed input (zip-bomb guard for local files).
const maxPayload = 64 << 20

//go:embed data/catalog-v1.json.gz
var embeddedFS embed.FS

// Embedded returns the snapshot compiled into the binary.
func Embedded() (*Catalog, error) {
	data, err := embeddedFS.ReadFile("data/catalog-v1.json.gz")
	if err != nil {
		return nil, fmt.Errorf("read embedded catalog: %w", err)
	}
	c, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("embedded catalog: %w", err)
	}
	return c, nil
}

// LoadFile reads a snapshot from disk. Both raw JSON and gzip are accepted;
// the format is detected from the magic bytes, not the extension.
func LoadFile(path string) (*Catalog, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("empty catalog path")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory", path)
	}
	if info.Size() > maxPayload {
		return nil, fmt.Errorf("catalog too large: %d bytes", info.Size())
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	c, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// Parse decodes and validates a snapshot. It never executes or fetches
// anything; all strings are sanitized during validation.
func Parse(data []byte) (*Catalog, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty catalog")
	}
	raw := data
	if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("gzip: %w", err)
		}
		defer zr.Close()
		limited := io.LimitReader(zr, maxPayload+1)
		raw, err = io.ReadAll(limited)
		if err != nil {
			return nil, fmt.Errorf("gzip: %w", err)
		}
		if len(raw) > maxPayload {
			return nil, fmt.Errorf("decompressed catalog too large")
		}
	}
	if !json.Valid(raw) {
		return nil, fmt.Errorf("catalog is not valid JSON")
	}

	var c Catalog
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	var trailing json.RawMessage
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("trailing data after catalog object")
	}

	sum := sha256.Sum256(raw)
	c.Digest = hex.EncodeToString(sum[:])
	if c.GeneratedAt == "" {
		return nil, fmt.Errorf("missing generated_at")
	}
	if err := c.validate(); err != nil {
		return nil, err
	}
	return &c, nil
}
