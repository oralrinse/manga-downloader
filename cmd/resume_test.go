// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/elboletaire/manga-downloader/packer"
)

// TestRunRootResumeSkipsArchivedChapters is the P15-D resume acceptance test:
// a second run over the same output directory must not fetch the chapters that
// are already archived and verified, must still exit 0, and must leave the same
// set of files behind.
func TestRunRootResumeSkipsArchivedChapters(t *testing.T) {
	var hits int64
	srv := countingOrigin(t, pagePNG(t, 400, 600), &hits)
	outDir := t.TempDir()

	f := newFake(srv, 2, 2, "/ok")
	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1-2"); code != exitOK {
		t.Fatalf("first run exit code = %d, want %d", code, exitOK)
	}
	first := cbzFiles(t, outDir)
	if len(first) != 2 {
		t.Fatalf("first run produced %d archives, want 2", len(first))
	}
	pagesAfterFirst := atomic.LoadInt64(&hits)

	resumeDownloads = true
	second := newFake(srv, 2, 2, "/ok")
	if code := runM1(t, second, outDir, false, srv.URL+"/manga", "1-2"); code != exitOK {
		t.Fatalf("resume run exit code = %d, want %d (already downloaded is not a failure)", code, exitOK)
	}

	if got := atomic.LoadInt64(&hits); got != pagesAfterFirst {
		t.Fatalf("resume run fetched %d more resources; it should have skipped both chapters", got-pagesAfterFirst)
	}
	if after := cbzFiles(t, outDir); len(after) != 2 {
		t.Fatalf("resume run left %d archives, want the original 2 (%v)", len(after), after)
	}
}

// TestRunRootResumeRedownloadsCorruptArchive: a truncated archive must not be
// mistaken for a finished chapter.
func TestRunRootResumeRedownloadsCorruptArchive(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	outDir := t.TempDir()

	f := newFake(srv, 1, 2, "/ok")
	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1-2"); code != exitOK {
		t.Fatalf("first run exit code = %d, want %d", code, exitOK)
	}
	files := cbzFiles(t, outDir)
	if len(files) != 1 {
		t.Fatalf("first run produced %d archives, want 1", len(files))
	}

	// Corrupt the archive in place: keep the first half of the bytes.
	path := files[0]
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if err := os.WriteFile(path, data[:len(data)/2], 0o644); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	resumeDownloads = true
	// The damaged file is still in the way: the run must report it and fail
	// loudly rather than claim success over a broken archive.
	var stderr strings.Builder
	testStderr = &stderr
	t.Cleanup(func() { testStderr = nil })

	code := runM1(t, newFake(srv, 1, 2, "/ok"), outDir, false, srv.URL+"/manga", "1-2")
	if code != exitOK {
		t.Fatalf("exit code = %d, want 0: the corrupt archive is quarantined and downloaded again", code)
	}
	if msg := stderr.String(); !strings.Contains(msg, "damaged") || !strings.Contains(msg, "corrupt") {
		t.Fatalf("stderr = %q, want it to report the damaged archive and the quarantine", msg)
	}
	// The damaged bytes must still be on disk (renamed, never deleted) and the
	// canonical name must be a valid archive again.
	quarantined, err := filepath.Glob(filepath.Join(outDir, "*.corrupt*"))
	if err != nil {
		t.Fatalf("globbing quarantined archives: %v", err)
	}
	if len(quarantined) != 1 {
		t.Fatalf("found %d quarantined archives, want 1", len(quarantined))
	}
	fixed := cbzFiles(t, outDir)
	if len(fixed) != 1 {
		t.Fatalf("found %d archives after resume, want 1 (%v)", len(fixed), fixed)
	}
	if err := packer.VerifyCBZ(fixed[0]); err != nil {
		t.Fatalf("re-downloaded archive does not verify: %v", err)
	}
}

// countingOrigin wraps origin and counts every request, so a test can prove a
// resumed run did not touch the network for finished chapters.
func countingOrigin(t *testing.T, pngBytes []byte, hits *int64) *httptest.Server {
	t.Helper()

	base := origin(t, pngBytes)
	t.Cleanup(base.Close)

	inner := base.Config.Handler
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(hits, 1)
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	return srv
}
