package main

// P24: -discover used to walk the input list strictly sequentially even though
// -workers was accepted, so a 340-domain batch at a 45s timeout needed hours
// before the first line was written. Discovery is I/O bound and each host is
// independent, so fan it out with the same worker count as -urls and stream
// every result as soon as it is known.
//
// The per-URL ladder (homepage, then the usual catalogue paths when the
// homepage links nowhere) is unchanged: a fetch that errors outright does not
// spend four more requests on fallbacks.

import (
	"sync"
	"time"
)

// discoverOne runs the whole ladder for a single domain.
func discoverOne(u string, timeout time.Duration, limit int) discoverResult {
	fallbacks := []string{"manga/", "comic/", "series/", "manhua/", "manga-list/"}
	cands, err := discover(u, timeout, limit)
	if err == nil && len(cands) == 0 {
		seen := map[string]struct{}{}
		root := u
		if root[len(root)-1] != '/' {
			root += "/"
		}
		for _, p := range fallbacks {
			more, e2 := discover(root+p, timeout, limit)
			if e2 != nil {
				continue
			}
			for _, m := range more {
				if _, ok := seen[m]; ok {
					continue
				}
				seen[m] = struct{}{}
				cands = append(cands, m)
			}
			if len(cands) >= limit {
				break
			}
		}
	}
	r := discoverResult{URL: u, Candidates: cands, Count: len(cands)}
	if err != nil {
		r.Error = err.Error()
	}
	return r
}

// discoverParallel fans discovery out over N goroutines and yields each
// result the moment its ladder finishes, so a long batch can be tailed (and
// interrupted) instead of materialising only at the end. The output order is
// therefore completion order, not input order; the ledger already carries the
// URL of every record.
func discoverParallel(urls []string, timeout time.Duration, limit, workers int) <-chan discoverResult {
	if workers < 1 {
		workers = 1
	}
	out := make(chan discoverResult)
	var wg sync.WaitGroup
	sem := make(chan struct{}, workers)
	for _, u := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out <- discoverOne(u, timeout, limit)
		}(u)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
