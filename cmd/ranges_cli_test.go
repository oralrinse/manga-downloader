// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import "testing"

// TestRunRootReversedRangeSelectsInBetween covers the CLI-level effect of
// "10-5": the user asked for chapters between the two bounds, not for the
// single chapter 10 (what the old parser produced).
func TestRunRootReversedRangeSelectsInBetween(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 5, 1, "/ok")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "4-2"); code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if files := cbzFiles(t, outDir); len(files) != 3 {
		t.Fatalf("downloaded %d chapters for range 4-2, want 3 (%v)", len(files), files)
	}
}

// TestRunRootDuplicateRangeDownloadsOnce ensures "2,2" does not download
// chapter 2 twice (which produced v1/v2 archives and double-counted progress).
func TestRunRootDuplicateRangeDownloadsOnce(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 5, 1, "/ok")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "2,2"); code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if files := cbzFiles(t, outDir); len(files) != 1 {
		t.Fatalf("downloaded %d archives for range 2,2, want 1 (%v)", len(files), files)
	}
}

// TestRunRootOverlappingRangesDownloadOnce is the classic "1-3,2-4" mistake.
func TestRunRootOverlappingRangesDownloadOnce(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 5, 1, "/ok")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1-3,2-4"); code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if files := cbzFiles(t, outDir); len(files) != 4 {
		t.Fatalf("downloaded %d archives for range 1-3,2-4, want 4 (%v)", len(files), files)
	}
}

// TestRunRootEmptyRangeFails: an empty range argument selects nothing and must
// say so, rather than blaming the site for missing chapters.
func TestRunRootEmptyRangeFails(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 3, 1, "/ok")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", ""); code != exitFailure {
		t.Fatalf("exit code = %d, want %d for an empty range", code, exitFailure)
	}
	if files := cbzFiles(t, outDir); len(files) != 0 {
		t.Fatalf("downloaded %d archives for an empty range, want 0", len(files))
	}
}

// TestRunRootMalformedRangeFails makes sure a typo is refused up front instead
// of being reinterpreted as some other chapter selection.
func TestRunRootMalformedRangeFails(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 3, 1, "/ok")

	for _, expr := range []string{"1-2-3", "-3", "5-", "one"} {
		outDir := t.TempDir()
		if code := runM1(t, f, outDir, false, srv.URL+"/manga", expr); code != exitFailure {
			t.Fatalf("exit code for %q = %d, want %d", expr, code, exitFailure)
		}
		if files := cbzFiles(t, outDir); len(files) != 0 {
			t.Fatalf("downloaded %d archives for malformed range %q, want 0", len(files), expr)
		}
	}
}

// TestRunRootRangeAboveLastChapterFails keeps the existing contract: a range
// that selects nothing reports failure rather than success with no output.
func TestRunRootRangeAboveLastChapterFails(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 3, 1, "/ok")
	outDir := t.TempDir()

	code := runM1(t, f, outDir, false, srv.URL+"/manga", "90-95")
	if code != exitFailure {
		t.Fatalf("exit code = %d, want %d for an out-of-range selection", code, exitFailure)
	}
	if files := cbzFiles(t, outDir); len(files) != 0 {
		t.Fatalf("downloaded %d archives, want 0", len(files))
	}
}
