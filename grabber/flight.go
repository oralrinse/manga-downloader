// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// nextFPushRe matches the string literal argument of every
// `self.__next_f.push([1,"..."])` call in a Next.js App Router page: the
// site streams its rendered page (including all fetched data) as a series
// of these escaped JSON string chunks. Consume escape pairs so an embedded
// quote followed by a bracket and parenthesis cannot end a chunk early.
var nextFPushRe = regexp.MustCompile(`(?s)self\.__next_f\.push\(\[1,"((?:[^"\\]|\\.)*)"\]\)`)

// nextFlightStream concatenates every `self.__next_f.push([1,"..."])` chunk
// of a Next.js App Router page back into the single RSC stream they encode.
// The payload of interest is regularly split across chunks, so it can only be
// searched once they're joined.
func nextFlightStream(html string) (string, error) {
	matches := nextFPushRe.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return "", errors.New("no __next_f payload found in the page (is the URL a series page?)")
	}

	var stream strings.Builder
	for _, m := range matches {
		var chunk string
		// each captured group is a JSON-escaped string (Next.js serializes
		// it with JSON.stringify), so wrapping it back in quotes and
		// decoding it as a JSON string unescapes \", \\, \/, \n, \uXXXX...
		if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &chunk); err != nil {
			continue
		}
		stream.WriteString(chunk)
	}

	return stream.String(), nil
}

// extractBalancedJSON finds the given key marker in s and returns the JSON
// object or array that follows it, matching delimiters while respecting
// quoted strings (the marker sits inside a much larger, non-JSON RSC stream,
// so a naive "find the last }" wouldn't work)
func extractBalancedJSON(s, marker string) (string, error) {
	idx := strings.Index(s, marker)
	if idx == -1 {
		return "", fmt.Errorf("marker %q not found in the page data", marker)
	}

	return extractBalancedJSONAt(s, idx+len(marker))
}

// extractBalancedJSONAt returns the JSON object or array that starts at or
// after start. It exists so a caller that already located the exact offset (for
// example a flight row id) does not have to search the whole stream again.
func extractBalancedJSONAt(s string, start int) (string, error) {
	for start < len(s) && s[start] != '{' && s[start] != '[' {
		start++
	}
	if start >= len(s) {
		return "", errors.New("no JSON object found after the marker")
	}

	open, close := byte('{'), byte('}')
	if s[start] == '[' {
		open, close = '[', ']'
	}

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
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return s[start : i+1], nil
			}
		}
	}

	return "", errors.New("unbalanced JSON in the page data")
}

// flightImagesRefRe matches the `"images":"$<id>"` indirection Next.js App
// Router readers use to keep the page list out of the render tree: the actual
// URLs sit in a sibling `<id>:[...]` row of the same stream.
var flightImagesRefRe = regexp.MustCompile(`"images":"\$([A-Za-z0-9]+)"`)

// FlightImages returns the ordered page image URLs a Next.js App Router reader
// embeds in its RSC flight payload. Two shapes are accepted: an inline
// `"images":[...]` array, and the indirection the React tree emits when the
// array is hoisted into its own stream row (`"images":"$2b"` plus
// `2b:["https://…",…]`). The array order is the page order, so it is preserved
// verbatim; URLs are never synthesised.
func FlightImages(stream string) ([]string, error) {
	if m := flightImagesRefRe.FindStringSubmatchIndex(stream); m != nil {
		ref := stream[m[2]:m[3]]
		// flight rows are newline separated: "\n<id>:<json>"
		idx := strings.Index(stream, "\n"+ref+":")
		if idx == -1 {
			return nil, fmt.Errorf("flight payload references images row %q but the row is missing", ref)
		}
		raw, err := extractBalancedJSONAt(stream, idx+len(ref)+2)
		if err != nil {
			return nil, err
		}
		return unmarshalFlightImages(raw)
	}

	raw, err := extractBalancedJSON(stream, `"images":`)
	if err != nil {
		return nil, err
	}
	return unmarshalFlightImages(raw)
}

func unmarshalFlightImages(raw string) ([]string, error) {
	var urls []string
	if err := json.Unmarshal([]byte(raw), &urls); err != nil {
		return nil, fmt.Errorf("chapter images are not a URL array: %w", err)
	}
	out := make([]string, 0, len(urls))
	for _, u := range urls {
		if u = strings.TrimSpace(u); u != "" {
			out = append(out, u)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("the chapter payload lists no images")
	}
	return out, nil
}

// FlightChapter is a chapter as listed by the series payload. Number keeps
// the site's original spelling, including fractional and named chapters.
type FlightChapter struct {
	Number string
	Title  string
	URL    string
	ID     string
}

type flightChapterEntry struct {
	FlightChapter
	slug      string
	pageCount int
	locked    bool
}

var (
	errFlightTruncated  = errors.New("Flight payload declares chaptersTruncated")
	errNoFlightChapters = errors.New("no chapters found in the Flight payload")
	flightChapterKeys   = []string{"chapters", "initialChapters", "episodes", "capitulos", "hasPart"}
	flightJSONToken     = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|[{}\[\]]`)
	flightChapterNumber = regexp.MustCompile(`\d+(?:\.\d+)?`)
)

// FlightChapters decodes a chapter list from RSC rows or a JSON payload.
func FlightChapters(stream string) ([]FlightChapter, error) {
	entries, err := decodeFlightChapters(stream)
	if err != nil {
		return nil, err
	}
	chapters := make([]FlightChapter, 0, len(entries))
	for _, entry := range entries {
		chapters = append(chapters, entry.FlightChapter)
	}
	return chapters, nil
}

func flightPagePayload(doc *goquery.Document, html string) string {
	stream, _ := nextFlightStream(html)
	var payload strings.Builder
	payload.WriteString(stream)
	doc.Find("script#__NEXT_DATA__, script[type='application/ld+json']").Each(func(_ int, script *goquery.Selection) {
		if raw := script.Text(); json.Valid([]byte(raw)) {
			payload.WriteByte('\n')
			payload.WriteString(raw)
		}
	})
	return payload.String()
}

type flightField struct {
	value  int
	object int
}

// Index property positions without treating string values as objects or keys.
// The containing object keeps an unrelated component's route out of the list.
func flightFields(stream string, keys ...string) map[string][]flightField {
	fields := make(map[string][]flightField, len(keys))
	for _, key := range keys {
		fields[key] = nil
	}
	var containers []int
	for _, loc := range flightJSONToken.FindAllStringIndex(stream, -1) {
		switch stream[loc[0]] {
		case '{', '[':
			containers = append(containers, loc[0])
		case '}', ']':
			if len(containers) > 0 {
				containers = containers[:len(containers)-1]
			}
		case '"':
			key := stream[loc[0]+1 : loc[1]-1]
			if _, wanted := fields[key]; !wanted || len(containers) == 0 {
				continue
			}
			object := containers[len(containers)-1]
			if stream[object] != '{' {
				continue
			}
			tail := strings.TrimLeft(stream[loc[1]:], " \t\r\n")
			if strings.HasPrefix(tail, ":") {
				value := strings.TrimLeft(tail[1:], " \t\r\n")
				fields[key] = append(fields[key], flightField{len(stream) - len(value), object})
			}
		}
	}
	return fields
}

func decodeFlightChapters(stream string) ([]flightChapterEntry, error) {
	fields := flightFields(stream, "chapters", "initialChapters", "episodes", "capitulos", "hasPart",
		"chaptersTruncated", "chapterPath", "readerPath")
	for _, field := range fields["chaptersTruncated"] {
		var truncated bool
		if json.NewDecoder(strings.NewReader(stream[field.value:])).Decode(&truncated) == nil && truncated {
			return nil, errFlightTruncated
		}
	}
	for _, key := range flightChapterKeys {
		for _, field := range fields[key] {
			if field.value == len(stream) || stream[field.value] != '[' {
				continue
			}
			var rows []json.RawMessage
			if err := json.NewDecoder(strings.NewReader(stream[field.value:])).Decode(&rows); err != nil {
				return nil, fmt.Errorf("invalid Flight %s list: %w", key, err)
			}
			route := flightChapterRoute(stream, fields, field.object)
			var chapters []flightChapterEntry
			for _, row := range rows {
				if chapter, ok := parseFlightChapter(row, route, key == "hasPart"); ok {
					chapters = append(chapters, chapter)
				}
			}
			if len(chapters) > 0 {
				return chapters, nil
			}
		}
	}
	return nil, errNoFlightChapters
}

func flightChapterRoute(stream string, fields map[string][]flightField, object int) string {
	for _, key := range []string{"chapterPath", "readerPath"} {
		for _, field := range fields[key] {
			if field.object != object {
				continue
			}
			var route string
			if json.NewDecoder(strings.NewReader(stream[field.value:])).Decode(&route) == nil && route != "" {
				return route
			}
		}
	}
	return ""
}

func parseFlightChapter(row json.RawMessage, route string, structured bool) (flightChapterEntry, bool) {
	var chapter flightChapterEntry
	if row[0] != '{' {
		// RSC references and other scalar strings are not chapter records.
		if row[0] >= '0' && row[0] <= '9' {
			chapter.ID = string(row)
			chapter.URL = expandFlightRoute(route, chapter)
		}
		return chapter, chapter.ID != ""
	}
	var item map[string]json.RawMessage
	if json.Unmarshal(row, &item) != nil {
		return chapter, false
	}
	chapter.Number = flightScalar(item, "chapterNumber", "number", "episodeNumber", "numero",
		"issueNumber", "chapter_number", "chapter_no")
	chapter.Title = flightScalar(item, "title", "name", "subtitle", "episodeName")
	chapter.ID = flightScalar(item, "id", "_id", "chapterId", "chapter_id")
	chapter.slug = flightScalar(item, "slug", "chapterSlug")
	chapter.pageCount, _ = strconv.Atoi(flightScalar(item, "pageCount", "total_paginas"))
	chapter.locked = string(item["isLocked"]) == "true" || string(item["is_locked"]) == "true" ||
		string(item["es_premium"]) == "true" || string(item["isAccessibleForFree"]) == "false"
	switch flightScalar(item, "accessType") {
	case "vip", "paid", "premium", "coin_required":
		chapter.locked = true
	}
	href := flightScalar(item, "url", "href", "chapterUrl", "readerUrl")
	parsed, err := url.Parse(href)
	if err == nil && (strings.HasPrefix(href, "/") || strings.HasPrefix(href, "./") ||
		(parsed.Host != "" && (parsed.Scheme == "https" || parsed.Scheme == "http"))) {
		chapter.URL = href
	}
	if structured && chapter.URL != "" && chapter.Number == "" {
		chapter.Number = flightChapterNumber.FindString(chapter.Title)
	}
	if chapter.URL == "" {
		chapter.URL = expandFlightRoute(route, chapter)
	}
	return chapter, chapter.Number != "" || chapter.ID != "" || (structured && chapter.URL != "")
}

func flightScalar(fields map[string]json.RawMessage, keys ...string) string {
	for _, key := range keys {
		raw := fields[key]
		if len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var value string
		if raw[0] == '"' && json.Unmarshal(raw, &value) == nil && value != "" && !strings.HasPrefix(value, "$") {
			return value
		}
		if raw[0] == '-' || (raw[0] >= '0' && raw[0] <= '9') {
			return string(raw) // preserve the original number token
		}
	}
	return ""
}

var flightRouteParameter = regexp.MustCompile(`\$?\{(id|chapterId|chapterID|number|chapterNumber|slug|chapterSlug)\}|\[(id|chapterId|chapterID|number|chapterNumber|slug|chapterSlug)\]|:(id|chapterId|chapterID|number|chapterNumber|slug|chapterSlug)\b`)

func expandFlightRoute(route string, chapter flightChapterEntry) string {
	replaced := false
	missing := false
	href := flightRouteParameter.ReplaceAllStringFunc(route, func(token string) string {
		var value string
		switch strings.Trim(token, "${}[]:") {
		case "id", "chapterId", "chapterID":
			value = chapter.ID
		case "number", "chapterNumber":
			value = chapter.Number
		case "slug", "chapterSlug":
			value = chapter.slug
		}
		replaced = true
		missing = missing || value == ""
		return url.PathEscape(value)
	})
	if missing || !replaced || strings.ContainsAny(href, "{}[]") {
		return ""
	}
	return href
}
