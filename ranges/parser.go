// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package ranges

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Range represents an inclusive range of chapter numbers.
type Range struct {
	Begin float64
	End   float64
}

// Parse parses a chapter selection such as "1,3-5,7".
//
// Semantics (deliberately explicit, because silently dropping a chapter the user
// asked for is worse than refusing the input):
//
//   - A bare number is a one-chapter range ("5" == "5-5").
//   - "a-b" is inclusive. "a-b" with a > b is normalised to "b-a"
//     ("10-5" selects 5 through 10) instead of selecting only chapter 10.
//   - Whitespace around numbers is ignored; empty items are ignored, so
//     "1,,3" and "1-3," are accepted.
//   - Duplicates and overlapping ranges are merged, so "1-3,2-4" becomes
//     "1-4" and "1,1" becomes "1". Ranges that merely touch ("1-2,3-4") are
//     NOT merged: with fractional chapter numbers (2.5) merging them would
//     select a chapter the user did not ask for.
//   - An empty selection ("") yields no ranges and no error; callers decide
//     what "nothing selected" means.
//   - Anything else is an error naming the offending item: "1-2-3" (too many
//     hyphens), "-3" / "5-" (missing bound), non-numeric text, NaN/Inf.
//
// The returned ranges are sorted by Begin and never overlap.
func Parse(rnge string) ([]Range, error) {
	parts := strings.Split(rnge, ",")
	rngs := make([]Range, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		r, err := parseOne(part)
		if err != nil {
			return nil, err
		}
		rngs = append(rngs, r)
	}
	return merge(rngs), nil
}

// parseOne parses a single "a" or "a-b" item. The hyphen may appear only once
// and only between two bounds, so "1-2-3", "-3" and "5-" are rejected rather
// than silently reinterpreted.
func parseOne(s string) (Range, error) {
	lo, hi := s, s
	if i := strings.Index(s, "-"); i >= 0 {
		if strings.Contains(s[i+1:], "-") {
			return Range{}, fmt.Errorf("invalid range %q: expected at most one \"-\"", s)
		}
		lo, hi = strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:])
		if lo == "" || hi == "" {
			return Range{}, fmt.Errorf("invalid range %q: both bounds are required", s)
		}
	}
	begin, err := parseNumber(lo)
	if err != nil {
		return Range{}, fmt.Errorf("invalid range %q: %w", s, err)
	}
	end, err := parseNumber(hi)
	if err != nil {
		return Range{}, fmt.Errorf("invalid range %q: %w", s, err)
	}
	if begin > end {
		begin, end = end, begin
	}
	return Range{Begin: begin, End: end}, nil
}

func parseNumber(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", s)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%q is not a finite number", s)
	}
	return v, nil
}

// merge sorts ranges by Begin and coalesces any that overlap.
func merge(rngs []Range) []Range {
	if len(rngs) == 0 {
		return nil
	}
	sort.Slice(rngs, func(i, j int) bool { return rngs[i].Begin < rngs[j].Begin })
	out := []Range{rngs[0]}
	for _, r := range rngs[1:] {
		last := &out[len(out)-1]
		if r.Begin <= last.End {
			if r.End > last.End {
				last.End = r.End
			}
			continue
		}
		out = append(out, r)
	}
	return out
}
