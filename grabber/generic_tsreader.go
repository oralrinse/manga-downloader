// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Some manga sites, notably those running the MangaThemesia theme, do not put
// the chapter pages in the DOM. Instead they pass a JavaScript object literal
// to ts_reader.run(...) which the theme's own script expands into <img> tags at
// runtime. We do not execute JavaScript, so we read that object literal as
// JSON: it is the same data the theme itself consumes, and JSON decoding takes
// care of the escaped slashes (\/) these sites commonly emit.

const tsReaderCall = "ts_reader.run("

var (
	errTSReaderNotFound     = errors.New("ts_reader payload not found")
	errTSReaderUnterminated = errors.New("unterminated ts_reader payload")
	errTSReaderNoImages     = errors.New("ts_reader payload has no images")
)

// tsReaderSource is one entry of the sources array. Sites have shipped both
// spellings over time, so both are accepted.
type tsReaderSource struct {
	Images    []string `json:"images"`
	ImageURLs []string `json:"imageUrls"`
}

// tsReaderPayload is the subset of the ts_reader configuration we need.
type tsReaderPayload struct {
	Sources   []tsReaderSource `json:"sources"`
	Images    []string         `json:"images"`
	ImageURLs []string         `json:"imageUrls"`
}

// imageLists returns the first non-empty image list of the payload. Sources are
// never merged: the first source with images is the one the site would have
// displayed by default. Root-level image lists are only a fallback for themes
// that do not emit a sources array at all.
func (p tsReaderPayload) imageLists() []string {
	for _, s := range p.Sources {
		if len(s.Images) > 0 {
			return s.Images
		}
	}
	for _, s := range p.Sources {
		if len(s.ImageURLs) > 0 {
			return s.ImageURLs
		}
	}
	if len(p.Images) > 0 {
		return p.Images
	}
	return p.ImageURLs
}

// tsReaderObject returns the balanced {...} argument of the first
// ts_reader.run(...) call found in htmlText.
func tsReaderObject(htmlText string) (string, error) {
	objects, scanErr := tsReaderObjects(htmlText)
	if len(objects) > 0 {
		return objects[0], nil
	}
	if scanErr != nil {
		return "", scanErr
	}
	return "", errTSReaderNotFound
}

// tsReaderObjects returns every balanced {...} argument following a
// ts_reader.run( call, in document order. Calls whose argument is not an object
// literal are ignored. A single unterminated object stops the scan (there is no
// way to know where it would end) and is reported as scanErr.
func tsReaderObjects(htmlText string) ([]string, error) {
	var objects []string
	var scanErr error
	for off := 0; ; {
		i := strings.Index(htmlText[off:], tsReaderCall)
		if i < 0 {
			break
		}
		start := off + i + len(tsReaderCall)
		for start < len(htmlText) && isTSReaderSpace(htmlText[start]) {
			start++
		}
		if start >= len(htmlText) || htmlText[start] != '{' {
			off = start
			continue
		}
		obj, err := tsReaderBalanced(htmlText, start)
		if err != nil {
			scanErr = err
			break
		}
		objects = append(objects, obj)
		off = start + len(obj)
	}
	return objects, scanErr
}

func isTSReaderSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

// tsReaderBalanced scans the object literal starting at start, honouring string
// literals so that braces and brackets inside them cannot end the object early.
func tsReaderBalanced(s string, start int) (string, error) {
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(s); i++ {
		c := s[i]
		if inString {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1], nil
			}
		}
	}
	return "", errTSReaderUnterminated
}

// tsReaderImages extracts the page image URLs from every ts_reader payload on
// the page, returning the first payload that carries any. Malformed payloads
// are skipped in favour of later calls, but are reported when nothing usable is
// found so a broken page does not look like a page without images.
func tsReaderImages(htmlText string) ([]string, error) {
	objects, scanErr := tsReaderObjects(htmlText)
	var parseErr error
	sawPayload := false
	for _, obj := range objects {
		var payload tsReaderPayload
		if err := json.Unmarshal([]byte(obj), &payload); err != nil {
			if parseErr == nil {
				parseErr = fmt.Errorf("invalid ts_reader payload: %w", err)
			}
			continue
		}
		sawPayload = true
		if images := payload.imageLists(); len(images) > 0 {
			return images, nil
		}
	}
	switch {
	case parseErr != nil:
		return nil, parseErr
	case scanErr != nil:
		return nil, scanErr
	case sawPayload:
		return nil, errTSReaderNoImages
	default:
		return nil, errTSReaderNotFound
	}
}

// fetchTSReaderPages turns a ts_reader payload into page URLs, applying exactly
// the same filtering the DOM path applies in appendImages: URLs are resolved
// against the page they were read from, private targets are only allowed when
// the profile allows them, duplicates are dropped and the result is capped at
// the profile's MaxImages.
func (a *ProfileAdapter) fetchTSReaderPages(body []byte, pageBase string) ([]string, error) {
	raw, err := tsReaderImages(string(body))
	if err != nil {
		return nil, err
	}
	urls := make([]string, 0, len(raw))
	seen := map[string]bool{}
	for _, candidate := range raw {
		if len(urls) >= a.prof.Limits.MaxImages {
			break
		}
		u, err := resolveSafeURL(candidate, pageBase, a.prof.Limits.AllowPrivateHosts)
		if err != nil || seen[u] {
			continue
		}
		seen[u] = true
		urls = append(urls, u)
	}
	if len(urls) == 0 {
		return nil, errTSReaderNoImages
	}
	return urls, nil
}
