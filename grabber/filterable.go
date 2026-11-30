// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"sort"

	"github.com/elboletaire/manga-downloader/ranges"
)

// Enumerable represents an object that can be enumerated
type Enumerable interface {
	GetNumber() float64
}

// Titleable represents an object that can be titled
type Titleable interface {
	GetTitle() string
}

// Filterable represents an filterable objects
type Filterable interface {
	Enumerable
	Titleable
}

// Filterables represents a slice of Filterable
type Filterables []Filterable

// Filter allows to filter Filterables by the given condition
func (f Filterables) Filter(cond func(Filterable) bool) Filterables {
	filtered := Filterables{}
	for _, chap := range f {
		if cond(chap) {
			filtered = append(filtered, chap)
		}
	}

	return filtered
}

// FilterRanges returns the Filterables whose number falls in any of the given
// ranges, keeping the order they appear in f and never returning the same
// chapter twice.
//
// The previous implementation appended one pass per range, so overlapping
// ranges ("1-3,2-4") downloaded the shared chapters twice and a range list out
// of order reshuffled the result. Iterating the source once fixes both, and
// keeps "10-12,1-2" in the order the site lists the chapters.
func (f Filterables) FilterRanges(rngs []ranges.Range) Filterables {
	if len(rngs) == 0 {
		return Filterables{}
	}

	chaps := make(Filterables, 0, len(f))
	for _, c := range f {
		n := c.GetNumber()
		for _, r := range rngs {
			if n >= float64(r.Begin) && n <= float64(r.End) {
				chaps = append(chaps, c)
				break
			}
		}
	}

	return chaps
}

// ordered is implemented by Filterables that carry a secondary sort key
// (Chapter.SortOrder) for breaking ties between chapters sharing a Number
type ordered interface {
	GetSortOrder() float64
}

// SortByNumber sorts Filterables by Number. The sort is stable so that
// chapters sharing a number (e.g. one entry per scanlation group, or per
// language) keep the order the grabber returned them in, which is what
// decides their bundle folder suffix and their filename version suffix.
// Same-numbered chapters that carry a SortOrder (a baozimh chapter split
// into several parts, "065 资格" / "065 资格（下）") are additionally
// tie-broken by it, since a split part's place in the site's own listing is
// its reading order.
func (f Filterables) SortByNumber() Filterables {
	sort.SliceStable(f, func(i, j int) bool {
		if f[i].GetNumber() != f[j].GetNumber() {
			return f[i].GetNumber() < f[j].GetNumber()
		}

		var oi, oj float64
		if x, ok := f[i].(ordered); ok {
			oi = x.GetSortOrder()
		}
		if x, ok := f[j].(ordered); ok {
			oj = x.GetSortOrder()
		}
		return oi < oj
	})

	return f
}
