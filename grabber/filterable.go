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

// FilterRanges returns the specified ranges of Filterables sorted by their Number
func (f Filterables) FilterRanges(rngs []ranges.Range) Filterables {
	chaps := Filterables{}
	for _, r := range rngs {
		chaps = append(chaps, f.Filter(func(c Filterable) bool {
			return c.GetNumber() >= float64(r.Begin) && c.GetNumber() <= float64(r.End)
		})...)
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
