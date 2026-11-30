// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/elboletaire/manga-downloader/ranges"
)

// stubChapter is the smallest Filterable: a number and a title.
type stubChapter struct {
	number float64
	title  string
}

func (c stubChapter) GetNumber() float64 { return c.number }
func (c stubChapter) GetTitle() string   { return c.title }

func chaptersOf(numbers ...float64) Filterables {
	f := make(Filterables, 0, len(numbers))
	for _, n := range numbers {
		f = append(f, stubChapter{number: n, title: fmt.Sprintf("chapter %g", n)})
	}
	return f
}

func numbersOf(f Filterables) []float64 {
	out := make([]float64, 0, len(f))
	for _, c := range f {
		out = append(out, c.GetNumber())
	}
	return out
}

func TestFilterRangesKeepsSourceOrder(t *testing.T) {
	chapters := chaptersOf(1, 2, 3, 4, 10, 11, 12)

	// A list written out of order must not reshuffle the chapters: the site's
	// listing order decides folder suffixes and file names.
	got := numbersOf(chapters.FilterRanges([]ranges.Range{{Begin: 10, End: 12}, {Begin: 1, End: 2}}))
	want := []float64{1, 2, 10, 11, 12}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("FilterRanges = %v, want %v", got, want)
	}
}

func TestFilterRangesDeduplicatesOverlaps(t *testing.T) {
	chapters := chaptersOf(1, 2, 3, 4, 5)

	// "1-3,2-5" used to append the 2 and 3 chapters twice, which downloaded
	// them twice ("v1"/"v2" suffixes) and double-counted them in progress.
	got := numbersOf(chapters.FilterRanges([]ranges.Range{{Begin: 1, End: 3}, {Begin: 2, End: 5}}))
	want := []float64{1, 2, 3, 4, 5}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("FilterRanges = %v, want %v", got, want)
	}

	got = numbersOf(chapters.FilterRanges([]ranges.Range{{Begin: 2, End: 2}, {Begin: 2, End: 2}}))
	if fmt.Sprint(got) != "[2]" {
		t.Fatalf("duplicate identical ranges = %v, want [2]", got)
	}
}

func TestFilterRangesEmpty(t *testing.T) {
	chapters := chaptersOf(1, 2, 3)
	if got := chapters.FilterRanges(nil); len(got) != 0 {
		t.Fatalf("FilterRanges(nil) = %v, want empty", numbersOf(got))
	}
	if got := chapters.FilterRanges([]ranges.Range{}); len(got) != 0 {
		t.Fatalf("FilterRanges(empty) = %v, want empty", numbersOf(got))
	}
}

// TestFilterRangesMatchesRequestedSet is the property the CLI depends on:
// whatever the user typed, the filtered list is exactly the chapters inside the
// parsed ranges, in ascending order, each once.
func TestFilterRangesMatchesRequestedSet(t *testing.T) {
	r := rand.New(rand.NewSource(20261130))
	universe := make([]float64, 0, 101)
	for i := 0; i <= 100; i++ {
		universe = append(universe, float64(i))
	}

	for i := 0; i < 500; i++ {
		items := make([]string, 0, 4)
		for j := 0; j < 1+r.Intn(4); j++ {
			a, b := r.Intn(101), r.Intn(101)
			if r.Intn(2) == 0 {
				items = append(items, fmt.Sprintf("%d", a))
			} else {
				items = append(items, fmt.Sprintf("%d-%d", a, b))
			}
		}
		expr := ""
		for k, it := range items {
			if k > 0 {
				expr += ","
			}
			expr += it
		}

		rngs, err := ranges.Parse(expr)
		if err != nil {
			t.Fatalf("Parse(%q): %v", expr, err)
		}
		want := make([]float64, 0, len(universe))
		for _, n := range universe {
			for _, rg := range rngs {
				if n >= rg.Begin && n <= rg.End {
					want = append(want, n)
					break
				}
			}
		}
		got := numbersOf(chaptersOf(universe...).FilterRanges(rngs))
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("expr %q: FilterRanges = %v, want %v", expr, got, want)
		}
	}
}
