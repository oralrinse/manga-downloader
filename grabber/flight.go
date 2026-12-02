// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// nextFPushRe matches the string literal argument of every
// `self.__next_f.push([1,"..."])` call in a Next.js App Router page: the
// site streams its rendered page (including all fetched data) as a series
// of these escaped JSON string chunks. Since inner quotes are always
// backslash-escaped, the first unescaped `"])` is guaranteed to be the
// real end of the string literal.
var nextFPushRe = regexp.MustCompile(`(?s)self\.__next_f\.push\(\[1,"(.*?)"\]\)`)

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
