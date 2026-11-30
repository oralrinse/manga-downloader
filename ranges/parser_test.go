// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package ranges

import (
	"math"
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

func TestRangesParsing(t *testing.T) {
	rngs, err := Parse("1-20,23,55-1059")
	if err != nil {
		t.Error(err)
	}
	if len(rngs) != 3 {
		t.Error("Expected 3 ranges")
	}
	if rngs[0].Begin != 1 || rngs[0].End != 20 {
		t.Error("Expected range 1-20")
	}
	if rngs[1].Begin != 23 || rngs[1].End != 23 {
		t.Error("Expected range 23-23")
	}
	if rngs[2].Begin != 55 || rngs[2].End != 1059 {
		t.Error("Expected range 55-1059")
	}
}

func TestParseNormalises(t *testing.T) {
	tests := []struct {
		in   string
		want []Range
	}{
		{"", nil},
		{"   ", nil},
		{"5", []Range{{5, 5}}},
		{"1-3", []Range{{1, 3}}},
		// a reversed range selects the chapters in between instead of only
		// the first bound (the old parser silently returned {10,10} for 10-5)
		{"10-5", []Range{{5, 10}}},
		// empty items are tolerated
		{"1,,3", []Range{{1, 1}, {3, 3}}},
		{"1-3,", []Range{{1, 3}}},
		// whitespace is not part of the number
		{" 1 - 3 , 7 ", []Range{{1, 3}, {7, 7}}},
		// duplicates and overlaps collapse
		{"1,1", []Range{{1, 1}}},
		{"1-3,2-4", []Range{{1, 4}}},
		{"1-3,3-5,2", []Range{{1, 5}}},
		// ranges are returned sorted, whatever the input order
		{"9,1-2", []Range{{1, 2}, {9, 9}}},
		// fractional numbers are chapter numbers too (2.5 exists)
		{"1.5-2.5", []Range{{1.5, 2.5}}},
		// touching ranges stay separate: merging them would also select 2.5
		{"1-2,3-4", []Range{{1, 2}, {3, 4}}},
	}

	for _, tc := range tests {
		got, err := Parse(tc.in)
		if err != nil {
			t.Errorf("Parse(%q) returned error: %v", tc.in, err)
			continue
		}
		if len(got) != len(tc.want) {
			t.Errorf("Parse(%q) = %v, want %v", tc.in, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("Parse(%q) = %v, want %v", tc.in, got, tc.want)
				break
			}
		}
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"1-2-3", "at most one"},
		{"-3", "both bounds are required"},
		{"5-", "both bounds are required"},
		{"one", "is not a number"},
		{"1-x", "is not a number"},
		{"NaN", "not a finite number"},
		{"Inf", "not a finite number"},
		{"1-Inf", "not a finite number"},
	}

	for _, tc := range tests {
		_, err := Parse(tc.in)
		if err == nil {
			t.Errorf("Parse(%q) unexpectedly succeeded", tc.in)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Parse(%q) error = %q, want it to contain %q", tc.in, err, tc.want)
		}
	}
}

// TestParseInvariants checks the properties callers rely on for every input
// shape, including ones nobody writes by hand: ranges come back sorted, never
// overlap, and every chapter the user named is inside one of them.
func TestParseInvariants(t *testing.T) {
	r := rand.New(rand.NewSource(20261130))
	for i := 0; i < 2000; i++ {
		items := make([]string, 0, 6)
		for j := 0; j < 1+r.Intn(6); j++ {
			a := r.Intn(200)
			switch r.Intn(4) {
			case 0:
				items = append(items, strconv.Itoa(a))
			case 1:
				b := r.Intn(200)
				items = append(items, strconv.Itoa(a)+"-"+strconv.Itoa(b))
			case 2:
				// deliberately noisy: spaces and an empty item
				items = append(items, " "+strconv.Itoa(a)+" ")
			case 3:
				items = append(items, "")
			}
		}
		expr := strings.Join(items, ",")

		got, err := Parse(expr)
		if err != nil {
			t.Fatalf("Parse(%q) returned error: %v", expr, err)
		}
		for k := 1; k < len(got); k++ {
			if got[k].Begin <= got[k-1].End {
				t.Fatalf("Parse(%q) = %v: ranges out of order or overlapping", expr, got)
			}
			if got[k].Begin < 0 {
				t.Fatalf("Parse(%q) = %v: negative bound", expr, got)
			}
		}
		for _, rg := range got {
			if rg.Begin > rg.End {
				t.Fatalf("Parse(%q) = %v: begin > end", expr, got)
			}
			if math.IsNaN(rg.Begin) || math.IsNaN(rg.End) {
				t.Fatalf("Parse(%q) = %v: NaN bound", expr, got)
			}
		}

		// Every explicitly named chapter must survive the normalisation.
		for _, item := range items {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			lo, hi := item, item
			if k := strings.Index(item, "-"); k >= 0 {
				lo, hi = strings.TrimSpace(item[:k]), strings.TrimSpace(item[k+1:])
			}
			a, _ := strconv.ParseFloat(lo, 64)
			b, _ := strconv.ParseFloat(hi, 64)
			if a > b {
				a, b = b, a
			}
			for _, p := range []float64{a, (a + b) / 2, b} {
				if !covered(got, p) {
					t.Fatalf("Parse(%q) = %v: chapter %g was dropped", expr, got, p)
				}
			}
		}
	}
}

func covered(rngs []Range, n float64) bool {
	for _, r := range rngs {
		if n >= r.Begin && n <= r.End {
			return true
		}
	}
	return false
}
